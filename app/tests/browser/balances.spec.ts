import { readFileSync } from 'node:fs';
import { amount, button, expect, fits, link, see, test } from './support';

test('checks a balance and exports the adjustment', async ({ page, home }) => {
    await page.goto(`${home}/accounts`);
    await link(page, 'Revisar saldo de Nu').click();
    await amount(page).fill('14,365');
    await see(page, 'Coincide.');
    await button(page, 'Guardar revisión').click();
    await see(page, 'Listo, quedó revisado', 'Coincidió');
    await expect(amount(page)).toHaveValue('');
    await amount(page).fill('14,329.50');
    await see(page, 'Hay menos de lo registrado', '$35.50');
    await page.getByLabel('¿Por qué no coincide?').fill('Comisión que no vi');
    await fits(page);
    await button(page, 'Guardar ajuste').click();
    await see(page, 'Ajuste de −$35.50');
    await page.goto(home);
    await see(page, 'salió $0.00', 'Ajuste de saldo');

    await page.goto(`${home}/export`);
    await fits(page);
    const download = page.waitForEvent('download');
    await link(page, 'Descargar').click();
    const file = readFileSync(await (await download).path(), 'utf8');
    expect(file.charCodeAt(0)).toBe(0xfeff);
    expect(file).toContain('Comisión que no vi');
});
