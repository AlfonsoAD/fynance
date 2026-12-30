import { amount, button, expect, fits, inGroup, link, loseFirstAnswer, option, see, spend, test } from './support';

test('keeps what was typed and never records twice', async ({ page, home }) => {
    await link(page, 'Registrar gasto').click();
    await expect(amount(page)).toBeFocused();
    await button(page, 'Guardar en Personal').click();
    await see(page, 'Escribe cuánto fue.');
    await amount(page).fill('1,250.50');
    await button(page, 'Guardar en Personal').click();
    await see(page, 'Elige en qué fue');
    await expect(amount(page)).toHaveValue('1,250.50');
    await option(page, 'Despensa').check();
    await button(page, 'Añadir una nota').click();
    await page.getByLabel('Nota').fill('Súper de la semana');
    await fits(page);

    await loseFirstAnswer(page, '**/movements');
    await button(page, 'Guardar en Personal').click();
    await see(page, 'No sabemos si se guardó');
    await expect(page.getByLabel('Nota')).toHaveValue('Súper de la semana');
    await button(page, 'Guardar en Personal').click();
    await page.waitForURL(home);
    await expect(page.getByText('Súper de la semana')).toHaveCount(1);
    await see(page, '$14,033', 'salió $1,250.50');
});

test('records income and card payments with their own meaning', async ({ page, home }) => {
    await link(page, 'Registrar ingreso').click();
    await amount(page).fill('8000');
    await option(page, 'Sueldo').check();
    await button(page, 'Guardar en Personal').click();
    await see(page, 'Este mes entró $8,000.00');

    await page.goto(home);
    await link(page, 'Mover dinero o pagar tarjeta').click();
    await amount(page).fill('300.50');
    await inGroup(page, '¿A dónde va?', 'Tarjeta BBVA').check();
    await fits(page);
    await button(page, 'Mover dinero').click();
    await see(page, 'Pago de Tarjeta BBVA', 'salió $0.00');
    await fits(page);
    await page.goto(`${home}/plan`);
    await see(page, 'Debes $2,000.00');
});

test('finds, corrects, and cancels a movement', async ({ page, home }) => {
    await spend(page, home, '1,250.50', 'Despensa');
    await page.goto(`${home}/history`);
    const row = page.locator('main li', { hasText: 'Despensa' }).locator('.amount');
    await expect(row).toHaveCSS('color', 'rgb(179, 38, 30)');
    await fits(page);
    await page.getByLabel('Buscar').fill('dESPensa');
    await page.waitForURL('**q=dESPensa');
    await expect(page.locator('main li')).toHaveCount(1);
    await page.locator('main li a').click();
    await expect(link(page, 'Volver')).toHaveAttribute('href', /q=dESPensa/);

    await link(page, 'Corregir').click();
    await expect(amount(page)).toHaveValue('1,250.50');
    await expect(option(page, 'Despensa')).toBeChecked();
    await amount(page).fill('1200');
    await button(page, 'Guardar corrección').click();
    await see(page, 'Listo, se corrigió.', 'Ver cómo estaba antes');

    await button(page, 'Anular').click();
    await page.getByLabel('Motivo (si quieres)').fill('Prueba');
    await button(page, 'Sí, anular').click();
    await see(page, 'Anulado. Ya no cuenta', 'Motivo de anulación');
    await expect(button(page, 'Anular')).toHaveCount(0);
    await fits(page);
    await page.goto(home);
    await see(page, '$15,284', 'salió $0.00');
});

test('records an expense from any section and says where it goes', async ({ page, home }) => {
    await expect(link(page, 'Registrar gasto')).toHaveText('Registrar gasto');
    for (const section of ['Historial', 'Plan', 'Más']) {
        await link(page, section).click();
        await expect(page.getByRole('heading', { level: 1, name: section })).toBeVisible();
        await expect(link(page, 'Registrar gasto')).toBeVisible();
        await fits(page);
    }
    await link(page, 'Registrar gasto').click();
    await expect(amount(page)).toBeFocused();
    await expect(button(page, 'Guardar en Personal')).toBeVisible();
    await expect(link(page, 'Registrar gasto')).toHaveCount(0);
    await amount(page).fill('100');
    await option(page, 'Despensa').check();
    await button(page, 'Guardar en Personal').click();
    await page.waitForURL(home);
    await see(page, '$15,184');
});

test.describe('without accounts', () => {
    test.use({ accounts: false });

    test('asks for an account before recording', async ({ page, home }) => {
        await page.goto(`${home}/history`);
        await link(page, 'Registrar gasto').click();
        await see(page, 'Primero agrega dónde está el dinero.');
        await link(page, 'Agregar una cuenta').click();
        await page.waitForURL('**/accounts');
    });
});
