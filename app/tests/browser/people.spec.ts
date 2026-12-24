import { randomUUID } from 'node:crypto';
import { readFileSync } from 'node:fs';
import { button, expect, fits, link, see, test } from './support';

test('invites someone who joins without managing the household', async ({ page, home, browser }) => {
    await page.goto(home);
    await link(page, 'Familia').click();
    await page.getByLabel('¿Cómo se llama?').fill('Casa');
    await fits(page);
    await button(page, 'Crear espacio familiar').click();
    await page.waitForURL('**/w/**');
    await page.goto(`${page.url()}/members`);
    await page.getByLabel('Su correo').fill(`${randomUUID()}@example.test`);
    await button(page, 'Crear enlace').click();
    const invitation = await page.getByLabel('Enlace de invitación').inputValue();
    await fits(page);

    const guest = await (await browser.newContext()).newPage();
    await guest.goto(invitation);
    await fits(guest);
    await guest.getByLabel('¿Cómo te llamas?').fill('Mamá');
    await guest.getByLabel('Crea una contraseña').fill('synthetic-pass-2');
    await button(guest, 'Unirme').click();
    await guest.waitForURL('**/w/**');
    await see(guest, 'Quien administra');
});

test('keeps the chosen colors', async ({ page, home }) => {
    await page.goto(home);
    await page.goto('/profile');
    const saved = page.waitForResponse((r) => r.url().endsWith('/profile/colors'));
    await page.locator('[name=personal][value=pink]').check({ force: true });
    await saved;
    await page.reload();
    await expect(page.locator('[name=personal][value=pink]')).toBeChecked();
    await expect(page.locator('[name=family][value=pink]')).toBeDisabled();
    await fits(page);
});

test('changes the password and stays signed in', async ({ page, home, person }) => {
    await page.goto(home);
    await page.goto('/profile');
    await page.getByLabel('Contraseña actual').fill('wrong');
    await page.getByLabel('Contraseña nueva').fill('synthetic-new-1');
    await button(page, 'Cambiar contraseña').click();
    await see(page, 'Esa no es tu contraseña actual');
    await page.getByLabel('Contraseña actual').fill(person.password);
    await button(page, 'Cambiar contraseña').click();
    await see(page, 'Listo, cambió tu contraseña');
});

test('recovers a forgotten password by email', async ({ page, person }) => {
    await page.goto('/login');
    await fits(page);
    await link(page, 'Olvidé mi contraseña').click();
    await page.waitForURL('**/forgot-password');
    await page.getByLabel('Correo').fill(person.email);
    await button(page, 'Enviar enlace').click();
    await see(page, 'Si ese correo tiene cuenta');

    const address = encodeURIComponent(person.email);
    const reset = () =>
        readFileSync(process.env.BROWSER_LOG!, 'utf8')
            .replaceAll('&amp;', '&')
            .match(/\/reset-password\/[^\s"'<>)\\]+/g)
            ?.find((url) => url.includes(address) || url.includes(person.email));
    await expect.poll(reset).toBeTruthy();
    await page.goto(reset()!);
    await page.getByLabel('Contraseña nueva').fill('synthetic-new-2');
    await button(page, 'Guardar contraseña').click();
    await see(page, 'Entra con tu contraseña nueva');
});
