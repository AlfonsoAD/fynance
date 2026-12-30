import { amount, button, day, expect, fits, link, option, see, spend, test } from './support';

test('fills amounts in from the cents and adds several', async ({ page, home }) => {
    await page.goto(`${home}/movements/create`);
    const type = (keys: string) => page.keyboard.type(keys);
    await expect(amount(page)).toBeFocused();
    await type('1');
    await expect(amount(page)).toHaveValue('0.01');
    await type('250');
    await expect(amount(page)).toHaveValue('12.50');
    await button(page, 'Agregar dos ceros').click();
    await expect(amount(page)).toHaveValue('1,250.00');
    await page.keyboard.press('Backspace');
    await expect(amount(page)).toHaveValue('125.00');
    await type('99999999999');
    await expect(amount(page)).toHaveValue('125,009,999.99');
    await page.keyboard.press('ControlOrMeta+a');
    await type('5');
    await expect(amount(page)).toHaveValue('0.05');
    await page.keyboard.press('Backspace');
    await expect(amount(page)).toHaveValue('');

    await type('12000+4500');
    await see(page, '$120.00 + $45.00 = $165.00');
    await button(page, '+ Sumar otro').click();
    await type('3000');
    await see(page, '$120.00 + $45.00 + $30.00 = $195.00');
    await fits(page);
    await amount(page).blur();
    await expect(amount(page)).toHaveValue('195.00');
    await option(page, 'Despensa').check();
    await button(page, 'Guardar en Personal').click();
    await page.waitForURL(home);
    await see(page, 'salió $195.00');
});

test('saves the whole sum with Enter', async ({ page, home }) => {
    await page.goto(`${home}/movements/create`);
    await option(page, 'Despensa').check();
    await amount(page).focus();
    await page.keyboard.type('10000+5000');
    await page.keyboard.press('Enter');
    await page.waitForURL(home);
    await see(page, 'salió $150.00');
});

test('records several receipts in a row and repeats one', async ({ page, home }) => {
    await page.goto(`${home}/movements/create`);
    for (const cost of ['100', '200']) {
        await amount(page).fill(cost);
        await option(page, 'Despensa').check();
        await option(page, 'Ayer').check();
        await button(page, 'Guardar y agregar otro').click();
        await see(page, 'Listo, se registró.');
        await expect(amount(page)).toHaveValue('');
        await expect(option(page, 'Despensa')).not.toBeChecked();
        await expect(option(page, 'Ayer')).toBeChecked();
        if (cost === '100') await page.reload();
    }
    await fits(page);
    await page.goto(`${home}/history`);
    await expect(page.locator('main li')).toHaveCount(
        2 + (await page.locator('main li', { hasText: 'inicial' }).count()),
    );

    await page.locator('main li a', { hasText: '$200.00' }).click();
    await link(page, 'Repetir').click();
    await expect(amount(page)).toHaveValue('200.00');
    await expect(option(page, 'Despensa')).toBeChecked();
    await expect(option(page, 'Hoy')).toBeChecked();
    await button(page, 'Guardar en Personal').click();
    await page.waitForURL(home);
    await see(page, 'Listo, se registró.', '$14,784');
});

test('offers the usual expense and earlier notes', async ({ page, home }) => {
    await spend(page, home, '50', 'Despensa', 'Nu');
    await expect(page.getByText('Lo de siempre')).toHaveCount(0);
    await page.goto(`${home}/movements/create`);
    await amount(page).fill('60');
    await option(page, 'Despensa').check();
    await button(page, 'Añadir una nota').click();
    await page.getByLabel('Nota', { exact: true }).fill('Tortillería');
    await button(page, 'Guardar en Personal').click();
    await page.waitForURL(home);

    await page.goto(`${home}/movements/create`);
    await button(page, 'Despensa · Nu').click();
    await expect(option(page, 'Despensa')).toBeChecked();
    await expect(option(page, 'Nu')).toBeChecked();
    await expect(button(page, 'Despensa · Nu')).toHaveAttribute('aria-pressed', 'true');
    await expect(amount(page)).toBeFocused();
    await page.keyboard.type('7000');
    await button(page, 'Añadir una nota').click();
    await page.getByLabel('Nota', { exact: true }).fill('tortilleria');
    await expect(button(page, 'Tortillería')).toHaveCount(0);
    await page.getByLabel('Nota', { exact: true }).fill('torti');
    await button(page, 'Tortillería').click();
    await expect(page.getByLabel('Nota', { exact: true })).toHaveValue('Tortillería');
    await fits(page);
    await option(page, 'Otro día').check();
    await page.getByLabel('Fecha').fill(day(-3));
    await amount(page).fill('');
    await page.keyboard.type('4000+3000');
    await button(page, 'Despensa · Nu').click();
    await expect(option(page, 'Despensa')).toBeChecked();
    await see(page, '$40.00 + $30.00 = $70.00');
    await button(page, 'Guardar en Personal').click();
    await page.waitForURL(home);
    await see(page, '$15,104');
});
