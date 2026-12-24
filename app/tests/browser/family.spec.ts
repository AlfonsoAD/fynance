import { amount, button, expect, fits, link, loseFirstAnswer, openAs, option, see, test } from './support';

test.use({ family: true });

test('agrees, contributes, and keeps the origin private', async ({ page, home, person, browser }) => {
    await link(page, 'Familia').click();
    await page.waitForURL((url) => url.href !== home);
    const family = page.url();
    await page.goto(`${family}/contributions/create`);
    await see(page, 'todavía no tiene una cuenta');
    await page.goto(`${family}/accounts`);
    await page.getByLabel('Efectivo', { exact: true }).check();
    await page.getByLabel('Nombre corto').fill('Fondo');
    await page.getByLabel(/¿Cuánto/).fill('0');
    await button(page, 'Agregar cuenta').click();
    await see(page, 'Listo, se agregó');

    await page.goto(`${family}/contributions`);
    await link(page, 'Hacer un acuerdo').click();
    await button(page, 'Guardar acuerdo').click();
    await see(page, 'Revisa los montos');
    await page.getByLabel('Por partes de un total').check();
    await page.getByLabel('¿Cuánto juntan entre todos?').fill('2,400');
    await page.getByRole('textbox', { name: 'Demo' }).fill('2');
    await page.getByRole('textbox', { name: 'Mamá' }).fill('1');
    await fits(page);
    await button(page, 'Guardar acuerdo').click();
    await see(page, '$1,600', '$800.00');

    await link(page, 'Aportar al hogar').click();
    await expect(amount(page)).toHaveValue('1,600.00');
    await amount(page).fill('600');
    await fits(page);
    await loseFirstAnswer(page, '**/contributions');
    await button(page, 'Aportar').click();
    await see(page, 'No sabemos si se guardó');
    await button(page, 'Aportar').click();
    await see(page, 'Te falta aportar', '$1,000');

    await link(page, 'Registrar lo que alguien me dio').click();
    await amount(page).fill('800');
    await option(page, 'Mamá').check();
    await button(page, 'Registrar aportación').click();
    await see(page, 'Listo, se registró la aportación');
    await page.goto(family);
    await see(page, '$1,400', 'Faltan $1,000.00');
    await fits(page);
    await page.goto(home);
    await see(page, '$14,684', 'Aportación al hogar');

    const mother = await openAs(browser, person.mother, person.password);
    await mother.goto(`${family}/contributions`);
    await expect(mother.getByRole('heading', { name: 'Aportaciones' })).toBeVisible();
    expect(await mother.content()).not.toContain('"Nu"');
    await expect(mother.getByRole('button', { name: /^Anular/ })).toHaveCount(0);
    await expect(mother.getByText('Registrar lo que alguien')).toHaveCount(0);

    await page.goto(`${family}/contributions`);
    await page.getByRole('button', { name: /Anular aportación de Demo/ }).click();
    await button(page, 'Sí, anular').click();
    await see(page, 'Se anuló la aportación', '$1,600');
    await page.goto(home);
    await see(page, '$15,284');
});
