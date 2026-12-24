import type { Page } from '@playwright/test';
import { amount, button, day, expect, fits, option, see, spend, test } from './support';

async function schedule(
    page: Page,
    home: string,
    name: string,
    cost: string,
    every: string,
    on: string,
    dollars = false,
) {
    await page.goto(`${home}/bills/create`);
    await amount(page).fill(cost);
    await page.getByLabel('¿Qué es?').fill(name);
    await option(page, every).check();
    await page.locator('input[type=date]').fill(on);
    await option(page, 'Servicios').check();
    if (dollars) await option(page, 'Dólares').check();
    await button(page, 'Guardar pago').click();
    await see(page, 'Listo, se guardó el pago');
}

async function open(page: Page, home: string, name: string) {
    await page.goto(`${home}/bills`);
    await page
        .getByRole('link', { name: new RegExp(`^${name}`) })
        .first()
        .click();
    await page.waitForURL('**/due/*');
}

test('pays and links what is due without counting it twice', async ({ page, home }) => {
    await schedule(page, home, 'Luz', '850', 'Cada 2 meses', day(3));
    await schedule(page, home, 'Camioneta', '350', 'Cada mes', day(12), true);
    await schedule(page, home, 'Internet', '480', 'Cada mes', day(-4));
    await see(page, '$1,810', 'Y $350.00 USD aparte', 'Venció el');
    await fits(page);
    await page.goto(home);
    await see(page, 'Pago vencido: Internet', '$15,284');

    await open(page, home, 'Luz');
    await expect(amount(page)).toHaveValue('850.00');
    await amount(page).fill('790');
    await see(page, '¿Quedó pagado?');
    await fits(page);
    await button(page, 'Registrar pago').click();
    await see(page, 'Listo, se registró el pago', 'Pagados hace poco');

    await spend(page, home, '480', 'Servicios');
    await open(page, home, 'Internet');
    await option(page, 'Sí, está en mis gastos').check();
    await button(page, 'Usar este gasto').click();
    await see(page, 'Elige uno de los gastos');
    await page.getByRole('radio', { name: /480/ }).check();
    await fits(page);
    await button(page, 'Usar este gasto').click();
    await see(page, 'ese gasto ya cuenta como este pago');
    await page.goto(home);
    await see(page, '$14,014');

    await open(page, home, 'Camioneta');
    await expect(amount(page)).toHaveValue('');
    await amount(page).fill('6,300');
    await button(page, 'Registrar pago').click();
    await see(page, 'Listo, se registró el pago');
    await open(page, home, 'Camioneta');
    await see(page, '$6,300.00', 'Cubrió $350.00 USD');
    await button(page, 'Desvincular $6,300.00').click();
    await see(page, 'ya no cuenta como este pago', 'Y $350.00 USD aparte');
});
