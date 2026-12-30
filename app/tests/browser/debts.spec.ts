import {
    amount,
    button,
    day,
    expect,
    fits,
    inGroup,
    link,
    loseFirstAnswer,
    missing,
    option,
    see,
    test,
} from './support';

test('pays a dollar debt and only the interest counts as spending', async ({ page, home }) => {
    await page.goto(`${home}/debts`);
    await see(page, 'Aún no hay deudas anotadas');
    await fits(page);
    await link(page, 'Agregar una deuda').click();
    await amount(page).fill('10,000');
    await page.getByLabel('¿De qué o con quién es?').fill('Camioneta');
    await option(page, 'Dólares').check();
    await inGroup(page, '¿Te recordamos la cuota?', 'Sí').check();
    await button(page, 'Guardar').click();
    await see(page, 'Revisa el monto de la cuota');
    await page.getByLabel(/¿De cuánto es la cuota/).fill('350');
    await page.getByLabel('¿Cuándo vence la siguiente?').fill(day(5));
    await fits(page);
    await button(page, 'Guardar').click();
    await see(page, 'Listo, se guardó.', '$10,000.00 USD', 'Cuota de $350.00 USD, cada mes');
    const debt = page.url();

    await page.goto(home);
    await see(page, 'Próximo pago: Camioneta', '$15,284');
    await fits(page);
    await page.goto(`${home}/plan`);
    await see(page, 'Camioneta: Debes $10,000.00 USD');
    await fits(page);
    await page.goto(home);
    await page.getByRole('link', { name: /Próximo pago/ }).click();
    await page.waitForURL('**/bills');
    await page
        .getByRole('link', { name: /^Camioneta/ })
        .first()
        .click();
    await page.waitForURL('**/payments/create?due=*');
    await amount(page).fill('6,300');
    await expect(page.getByLabel('¿Cuántos dólares cubrió?')).toHaveValue('350.00');
    await button(page, 'Registrar pago').click();
    await see(page, 'Elige una opción');
    await option(page, 'Sé cuánto').check();
    await page.getByLabel(/^Intereses y comisiones/).fill('70');
    await see(page, 'Tu deuda baja a $9,720.00 USD.');
    await fits(page);
    await loseFirstAnswer(page, '**/payments');
    await button(page, 'Registrar pago').click();
    await see(page, 'No sabemos si se guardó');
    await button(page, 'Registrar pago').click();
    await see(page, '$9,720', '$280.00 USD a la deuda y $70.00 USD de intereses', 'Dólar a $18.00', '−$6,300.00');
    await expect(page.getByRole('button', { name: /^Anular pago/ })).toHaveCount(1);
    await fits(page);

    await page.goto(home);
    await see(
        page,
        '$8,984',
        'salió $1,260.00. Además pagaste $5,040.00 de deudas',
        'Pago de deuda: Camioneta',
        'Intereses',
    );
    await missing(page, 'Próximo pago');
    await page.locator('main li a', { hasText: 'Pago de deuda' }).first().click();
    await expect(button(page, 'Anular')).toHaveCount(0);
    await link(page, 'Ver la deuda o el préstamo').click();
    await page.waitForURL(debt);
    await page.getByRole('button', { name: /^Anular pago/ }).click();
    await button(page, 'Sí, anular').click();
    await see(page, 'Se anuló el pago.', '$10,000.00 USD', 'Aún no hay pagos');
    await page.goto(home);
    await see(page, '$15,284', 'Próximo pago: Camioneta');
});

test('waits for the interest instead of guessing', async ({ page, home }) => {
    await page.goto(`${home}/debts/create`);
    await amount(page).fill('7,000');
    await page.getByLabel('¿De qué o con quién es?').fill('Préstamo del banco');
    await button(page, 'Guardar').click();
    await link(page, 'Registrar un pago').click();
    await amount(page).fill('550');
    await option(page, 'Todavía no sé').check();
    await see(page, 'El saldo seguirá en $7,000.00');
    await button(page, 'Registrar pago').click();
    await see(page, '$7,000', 'Hay un pago sin separar intereses', 'Falta separar los intereses');
    await fits(page);
    await link(page, 'Separar intereses').click();
    await amount(page).fill('600');
    await button(page, 'Guardar intereses').click();
    await see(page, 'no pueden ser más que el pago');
    await amount(page).fill('50');
    await see(page, '$500.00');
    await fits(page);
    await button(page, 'Guardar intereses').click();
    await see(page, 'se separaron los intereses', '$6,500', 'Has pagado $50.00 de intereses');

    await link(page, 'Editar').click();
    await fits(page);
    await button(page, 'Anular esta deuda').click();
    await button(page, 'Sí, anular').click();
    await see(page, 'Anula primero sus pagos');
});

test('lends money and gets it back without counting it as income', async ({ page, home }) => {
    await page.goto(`${home}/debts`);
    await link(page, 'Anotar algo que presté').click();
    await amount(page).fill('1,000');
    await page.getByLabel('¿A quién?').fill('Beto');
    await inGroup(page, '¿El dinero sale de una de tus cuentas?', 'Sí').check();
    await fits(page);
    await button(page, 'Guardar').click();
    await see(page, 'Te deben', '$1,000');
    const loan = page.url();
    await page.goto(home);
    await see(page, '$14,284', 'entró $0.00 y salió $0.00', 'Prestaste a: Beto');
    await page.goto(`${home}/plan`);
    await see(page, 'Beto: Te deben $1,000.00');
    await page.goto(loan);
    await link(page, 'Registrar lo que me pagaron').click();
    await amount(page).fill('1,000');
    await option(page, 'Nada').check();
    await button(page, 'Registrar pago').click();
    await see(page, '¡Terminada!');
    await page.goto(`${home}/debts`);
    await see(page, 'Terminadas', 'Beto');
    await fits(page);
    await page.goto(home);
    await see(page, '$15,284', 'entró $0.00', 'Te pagó: Beto');
});
