import { amount, button, day, expect, fits, inGroup, link, missing, see, test } from './support';

test('follows a statement until it is covered', async ({ page, home }) => {
    await link(page, 'Plan').click();
    await page.getByRole('link', { name: /Tarjeta BBVA.*Debes/ }).click();
    await page.waitForURL('**/cards/*');
    const card = page.url();
    await fits(page);
    await page.getByLabel('¿Qué día del mes corta?').fill('40');
    await page.evaluate(() => document.querySelectorAll('form').forEach((form) => (form.noValidate = true)));
    await button(page, 'Guardar fechas').click();
    await see(page, 'está fuera de lo permitido');
    await page.getByLabel('¿Qué día del mes corta?').fill(String(Number(day(-1).slice(8))));
    await button(page, 'Guardar fechas').click();
    await see(page, 'Falta el monto de tu estado');
    await missing(page, 'No queda nada');
    await page.getByLabel('Pago para no generar intereses').fill('1,800');
    await button(page, 'Guardar monto').click();
    await see(page, 'Para no pagar intereses', '$1,800', 'en 19 días');
    await fits(page);

    await link(page, 'Pagar tarjeta').click();
    await expect(amount(page)).toHaveValue('1,800.00');
    await expect(inGroup(page, '¿A dónde va?', 'Tarjeta BBVA')).toBeChecked();
    await amount(page).fill('500');
    await button(page, 'Mover dinero').click();
    await page.waitForURL(home);
    await page.goto(`${home}/plan`);
    await see(page, 'Paga $1,300.00');

    await page.goto(card);
    await see(page, '$1,300', '$1,800.50');
    await link(page, 'Pagar tarjeta').click();
    await button(page, 'Mover dinero').click();
    await page.waitForURL(home);
    await page.goto(`${home}/plan`);
    await see(page, 'Nada por pagar de este corte');
    await page.goto(card);
    await see(page, 'No queda nada por pagar');
    await link(page, 'Ver todo').click();
    await page.waitForURL('**/history?account=*');
    await expect(page.locator('main li')).toHaveCount(3);
});
