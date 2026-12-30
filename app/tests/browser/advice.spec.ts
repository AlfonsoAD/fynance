import { amount, button, day, expect, fits, link, missing, option, see, spend, test } from './support';

test('warns about limits without blocking the expense', async ({ page, home }) => {
    await missing(page, 'Necesita tu atención');
    await page.goto(`${home}/budget`);
    await button(page, 'Hacer presupuesto').click();
    await page.getByRole('textbox', { name: 'Despensa', exact: true }).fill('300');
    await button(page, 'Guardar presupuesto').click();
    await see(page, 'Quedan $300.00');

    await page.goto(`${home}/movements/create`);
    const all = button(page, 'Ver todas');
    if (await all.count()) await all.click();
    await option(page, 'Despensa').check();
    await amount(page).fill('300');
    await missing(page, 'supera su presupuesto');
    await amount(page).fill('350');
    await see(page, 'Con este gasto, Despensa supera su presupuesto por $50.00.');
    await fits(page);
    await option(page, 'Otro día').check();
    await page.getByLabel('Fecha').fill(day(-40));
    await missing(page, 'supera su presupuesto');
    await option(page, 'Hoy').check();
    await button(page, 'Guardar en Personal').click();
    await page.waitForURL(home);
    await see(page, 'Necesita tu atención', 'Despensa superó su presupuesto por $50.00');
    await fits(page);

    await page.locator('main li a', { hasText: 'Despensa' }).last().click();
    await link(page, 'Corregir').click();
    await see(page, 'supera su presupuesto por $50.00');
    await amount(page).fill('300');
    await missing(page, 'supera su presupuesto');
});

test('warns when due payments cost more than the free money', async ({ page, home }) => {
    await spend(page, home, '10', 'Despensa');
    await page.goto(`${home}/bills/create`);
    await amount(page).fill('900,000');
    await page.getByLabel('¿Qué es?').fill('Renta');
    await option(page, 'Servicios').check();
    await button(page, 'Guardar pago').click();
    await page.waitForURL('**/bills');
    await page.goto(home);
    await see(page, 'para los próximos pagos', '$900,000.00 por pagar en 15 días');
    await fits(page);
    await page.getByRole('link', { name: /para los próximos pagos/ }).click();
    await expect(page).toHaveURL(/\/bills$/);
});

test('names a payment once instead of repeating it as a total', async ({ page, home }) => {
    for (const [name, on] of [
        ['Renta', day(12)],
        ['Luz', day(3)],
        ['Agua', day(-1)],
    ] as const) {
        await page.goto(`${home}/bills/create`);
        await amount(page).fill('9,000');
        await page.getByLabel('¿Qué es?').fill(name);
        await page.locator('input[type=date]').fill(on);
        await option(page, 'Servicios').check();
        await button(page, 'Guardar pago').click();
        await page.waitForURL('**/bills');
        await page.goto(home);
        if (name === 'Renta') {
            await see(page, '$9,000.00 ya son para pagos');
            await missing(page, 'Próximo pago');
        }
    }
    await see(page, 'Pago vencido: Agua', 'Próximo pago: Luz', 'para los próximos pagos');
    await missing(page, 'ya son para pagos');
    await fits(page);
});
