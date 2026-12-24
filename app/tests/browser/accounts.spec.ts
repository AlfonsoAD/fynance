import { button, expect, fits, link, see, test } from './support';

test.describe('starting from zero', () => {
    test.use({ accounts: false });

    test('adds the first accounts and shows only liquid money', async ({ page, home }) => {
        await fits(page);
        await link(page, 'Agregar la primera cuenta').click();
        for (const [kind, name, balance] of [
            ['Banco', 'Nu', '14,365'],
            ['Efectivo', 'Cartera', '919'],
            ['Ahorro', 'Ahorro', '5000'],
            ['Tarjeta de crédito', 'Tarjeta BBVA', '2,300.50'],
        ] as const) {
            await page.getByLabel(kind, { exact: true }).check();
            await page.getByLabel('Nombre corto').fill(name);
            await page.getByLabel(/¿Cuánto/).fill(balance);
            await button(page, 'Agregar cuenta').click();
            await expect(button(page, `Editar ${name}`)).toBeVisible();
        }
        await see(page, 'Listo, se agregó la cuenta.');
        await fits(page);
        await page.goto(home);
        await see(page, '$15,284');
        await fits(page);
    });
});

test('rejects bad amounts, repeated names, and archiving with money', async ({ page, home }) => {
    await page.goto(`${home}/accounts`);
    await page.getByLabel('Nombre corto').fill('nu');
    await page.getByLabel(/¿Cuánto/).fill('abc');
    await button(page, 'Agregar cuenta').click();
    await see(page, 'Escribe cuánto hay.');
    await page.getByLabel(/¿Cuánto/).fill('1');
    await button(page, 'Agregar cuenta').click();
    await see(page, 'Ya tienes otra con ese nombre.');
    await button(page, 'Editar Nu').click();
    await button(page, 'Archivar').click();
    await button(page, 'Sí, archivar').click();
    await see(page, 'Todavía tiene saldo');
});

test('adds a category from the menu', async ({ page, home }) => {
    await page.goto(`${home}/more`);
    await fits(page);
    await page.getByRole('link', { name: /^Categorías/ }).click();
    await page.getByLabel('Nombre').fill('Mascotas');
    await button(page, 'Agregar categoría').click();
    await expect(button(page, 'Editar Mascotas')).toBeVisible();
    await fits(page);
});
