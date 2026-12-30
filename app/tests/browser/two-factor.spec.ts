import { createHmac } from 'node:crypto';
import { button, expect, fits, link, see, test } from './support';

// What an authenticator app does with the key.
function phoneCode(key: string, steps = 0): string {
    const bits = key
        .replaceAll(' ', '')
        .split('')
        .map((char) => 'ABCDEFGHIJKLMNOPQRSTUVWXYZ234567'.indexOf(char).toString(2).padStart(5, '0'))
        .join('');
    const counter = Buffer.alloc(8);
    counter.writeBigInt64BE(BigInt(Math.floor(Date.now() / 30_000) + steps));
    const sum = createHmac('sha1', Buffer.from(bits.match(/.{8}/g)!.map((byte) => parseInt(byte, 2))))
        .update(counter)
        .digest();
    const number = sum.readUInt32BE(sum[sum.length - 1] & 15) & 0x7fffffff;
    return String(number % 1_000_000).padStart(6, '0');
}

test('protects the account with a phone and recovery codes', async ({ page, home, person, browser }) => {
    await page.goto(home);
    await page.goto('/profile');
    await link(page, 'Activar').click();
    await fits(page);
    await button(page, 'Empezar').click();
    await expect(page.getByRole('img', { name: 'Código QR' })).toBeVisible();
    await page.getByText('Escribir la clave a mano').click();
    const key = await page.getByTestId('key').innerText();
    await fits(page);
    await page.getByLabel('Código de 6 dígitos').fill(phoneCode(key));
    await page.getByLabel('Contraseña actual').fill(person.password);
    await button(page, 'Activar').click();
    await see(page, 'Guarda tus códigos de respaldo');
    const [recovery] = await page.getByRole('main').getByRole('listitem').allInnerTexts();
    await fits(page);
    await page.reload();
    await see(page, 'Te quedan 8 códigos de respaldo');

    const enter = async () => {
        const guest = await (await browser.newContext()).newPage();
        await guest.goto('/login');
        await guest.getByLabel('Correo').fill(person.email);
        await guest.getByLabel('Contraseña').fill(person.password);
        await button(guest, 'Entrar').click();
        await guest.waitForURL('**/two-factor');
        return guest;
    };
    const guest = await enter();
    await fits(guest);
    await guest.getByLabel('Código de 6 dígitos').fill('000000');
    await button(guest, 'Entrar').click();
    await see(guest, 'Ese código no es correcto');
    await guest.getByLabel('Código de 6 dígitos').fill(phoneCode(key, 1));
    await button(guest, 'Entrar').click();
    await guest.waitForURL('**/w/**');

    const withoutPhone = await enter();
    await button(withoutPhone, 'No tengo mi teléfono').click();
    await fits(withoutPhone);
    await withoutPhone.getByLabel('Código de respaldo').fill(recovery);
    await button(withoutPhone, 'Entrar').click();
    await withoutPhone.waitForURL('**/w/**');
    await see(withoutPhone, 'Ese código de respaldo ya no sirve');

    await page.reload();
    await see(page, 'Te quedan 7 códigos de respaldo');
    await page.getByLabel('Contraseña actual').fill(person.password);
    await button(page, 'Desactivar verificación').click();
    await button(page, 'Desactivar').click();
    await see(page, 'Se desactivó la verificación en dos pasos');
});
