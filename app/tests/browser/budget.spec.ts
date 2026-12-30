import { amount, button, expect, fits, link, missing, option, see, spend, test } from './support';

test('compares limits with net spending', async ({ page, home }) => {
    await link(page, 'Plan').click();
    await see(page, 'Cuánto quieres gastar al mes');
    await fits(page);
    await spend(page, home, '250', 'Despensa');
    await page.goto(`${home}/budget`);
    await fits(page);
    await button(page, 'Hacer presupuesto').click();
    const limit = (name: string) => page.getByRole('textbox', { name, exact: true });
    await limit('Despensa').fill('1,000');
    await limit('Comida').fill('-50');
    await button(page, 'Guardar presupuesto').click();
    await see(page, 'Revisa el monto');
    await limit('Comida').fill('200');
    await fits(page);
    await button(page, 'Guardar presupuesto').click();
    await see(page, 'Quedan $750.00', '$950');

    await button(page, 'Cambiar presupuesto').click();
    await limit('Despensa').press('End');
    await page.keyboard.type('5');
    await expect(limit('Despensa')).toHaveValue('10,000.05');
    await button(page, 'Cancelar').click();

    await page.goto(`${home}/plan`);
    await see(page, 'Quedan $950.00');
    await page.goto(home);
    // $250 of $1,200 stretches the logo to 73 of its 40 to 200.
    await expect(page.getByRole('img', { name: 'fynance' })).toHaveAttribute('viewBox', /^0 -32 427\.3/);
    await page.locator('main li a', { hasText: 'Despensa' }).first().click();
    await link(page, 'Me devolvieron dinero').click();
    await expect(amount(page)).toHaveValue('250.00');
    await expect(option(page, 'Despensa')).toBeChecked();
    await expect(option(page, 'Nu')).toBeChecked();
    await amount(page).fill('50');
    await button(page, 'Guardar en Personal').click();
    await see(page, 'Devolución de Despensa');
    await page.goto(`${home}/budget`);
    await see(page, 'Quedan $800.00');

    await spend(page, home, '300', 'Comida');
    await spend(page, home, '80', 'Salud');
    await page.goto(`${home}/budget`);
    await see(page, 'Superado por $100.00', 'Sin presupuesto');
    await fits(page);
    await page.locator('nav[aria-label=Mes] a').last().click();
    await page.getByRole('button', { name: /^Empezar con el de/ }).click();
    await expect(limit('Despensa')).toHaveValue('1,000.00');
});

test('splits a category into details', async ({ page, home }) => {
    await page.goto(`${home}/bills/create`);
    await amount(page).fill('200');
    await page.getByLabel('¿Qué es?').fill('Claude');
    await option(page, 'Suscripciones').check();
    await button(page, 'Guardar pago').click();
    await page.waitForURL('**/bills');

    await page.goto(`${home}/budget`);
    await button(page, 'Hacer presupuesto').click();
    const add = button(page, 'Añadir detalle a Suscripciones');
    const names = page.getByLabel('Detalle de Suscripciones', { exact: true });
    await add.click();
    await names.fill('ChatGPT');
    await page.getByLabel('Monto de ChatGPT').fill('400');
    await page.getByRole('button', { name: /^Añadir Claude/ }).click();
    await expect(page.getByLabel('Monto de Claude')).toHaveValue('200.00');
    await see(page, '$600.00');
    await add.click();
    await names.last().fill('chatgpt');
    await page.getByLabel('Monto de chatgpt', { exact: true }).last().fill('5');
    await button(page, 'Guardar presupuesto').click();
    await see(page, 'Ese nombre está repetido.');
    await fits(page);
    await page.getByRole('button', { name: 'Quitar chatgpt' }).last().click();
    await button(page, 'Guardar presupuesto').click();
    await see(page, 'de $600.00');

    await page.goto(`${home}/movements/create`);
    await missing(page, '¿Cuál?');
    await amount(page).fill('450');
    await button(page, 'Ver todas').click();
    await option(page, 'Suscripciones').check();
    await option(page, 'ChatGPT').check();
    await button(page, 'Guardar en Personal').click();
    await page.waitForURL(home);
    await see(page, 'ChatGPT');
    await spend(page, home, '30', 'Suscripciones');

    await page.goto(`${home}/budget`);
    await page.getByText('Ver detalle').click();
    await see(page, 'Superado por $50.00', 'Sin detalle', '$30.00', 'Quedan $200.00');
    await fits(page);
    await page.goto(home);
    await page.locator('main li a', { hasText: 'ChatGPT' }).first().click();
    await link(page, 'Corregir').click();
    await expect(option(page, 'ChatGPT')).toBeChecked();
});
