import type { Page } from '@playwright/test';
import {
    amount,
    button,
    expect,
    fits,
    inGroup,
    link,
    loseFirstAnswer,
    missing,
    openAs,
    option,
    see,
    spend,
    test,
} from './support';

async function createGoal(page: Page, space: string, name: string, target: string, on = '') {
    await page.goto(`${space}/goals/create`);
    await amount(page).fill(target);
    await page.getByLabel('¿Para qué?').fill(name);
    await page.getByLabel('¿Para cuándo?').fill(on);
    await button(page, 'Guardar meta').click();
    await see(page, 'Meta guardada.');
    return page.url();
}

async function reserve(page: Page, goal: string, cost: string) {
    await page.goto(`${goal}/reservations/create`);
    await amount(page).fill(cost);
    await button(page, 'Apartar').click();
    await see(page, 'Dinero apartado.');
}

function inSixMonths() {
    const now = new Date();
    return new Date(Date.UTC(now.getFullYear(), now.getMonth() + 6, Math.min(now.getDate(), 28)))
        .toISOString()
        .slice(0, 10);
}

test('sets money aside without spending it', async ({ page, home }) => {
    await page.goto(`${home}/goals`);
    await fits(page);
    const goal = await createGoal(page, home, 'Vacaciones', '20,000', inSixMonths());
    await see(page, 'Aparta $3,333.34 al mes');
    await link(page, 'Apartar dinero').click();
    await expect(amount(page)).toHaveValue('3,333.34');
    await amount(page).fill('999,999');
    await button(page, 'Apartar').click();
    await see(page, 'no hay tanto dinero libre');
    await amount(page).fill('3,000');
    await missing(page, 'no hay tanto dinero libre');
    await fits(page);
    await loseFirstAnswer(page, '**/reservations');
    await button(page, 'Apartar').click();
    await see(page, 'No sabemos si se guardó');
    await button(page, 'Apartar').click();
    await see(page, 'Dinero apartado.', 'Faltan $17,000.00');
    await page.goto(home);
    await see(page, '$15,284', '$3,000.00 para metas', 'Libres: $12,284.00', 'salió $0.00');
    await fits(page);

    await page.goto(goal);
    await link(page, 'Usarlo en un gasto').click();
    await expect(inGroup(page, '¿Usas dinero de una meta?', /Vacaciones/)).toBeChecked();
    await amount(page).fill('1,200');
    await option(page, 'Despensa').check();
    await fits(page);
    await button(page, 'Guardar en Personal').click();
    await page.waitForURL(home);
    await page.goto(goal);
    await see(page, 'Ya se usaron $1,200.00 y quedan apartados $1,800.00', 'Faltan $17,000.00');
    await fits(page);

    await link(page, 'Sacar dinero').click();
    await amount(page).fill('500');
    await button(page, 'Sacar').click();
    await see(page, 'vuelve a estar libre', 'Faltan $17,500.00');
});

test('keeps money for the card until it is paid', async ({ page, home }) => {
    const goal = await createGoal(page, home, 'Compu', '5,000');
    await reserve(page, goal, '1,000');
    await page.goto(home);
    await link(page, 'Mover dinero o pagar tarjeta').click();
    await amount(page).fill('2,300.50');
    await inGroup(page, '¿A dónde va?', 'Tarjeta BBVA').check();
    await missing(page, '¿Es dinero de una meta?');
    await button(page, 'Mover dinero').click();
    await see(page, 'Libres: $11,983.50');

    await page.goto(goal);
    await link(page, 'Usarlo en un gasto').click();
    await amount(page).fill('1,000');
    await option(page, 'Otros').check();
    await option(page, 'Tarjeta BBVA').check();
    await button(page, 'Guardar en Personal').click();
    await page.waitForURL(home);
    await see(page, '$1,000.00 para pagar tarjetas', 'Libres: $11,983.50');
    await page.goto(`${home}/goals`);
    await see(page, 'Apartado para pagar tarjetas', 'Tarjeta BBVA');
    await fits(page);

    await page.goto(home);
    await link(page, 'Mover dinero o pagar tarjeta').click();
    await amount(page).fill('1,000');
    await inGroup(page, '¿A dónde va?', 'Tarjeta BBVA').check();
    await button(page, 'Mover dinero').click();
    await page.waitForURL(home);
    await see(page, '$11,983');
    await missing(page, 'para pagar tarjetas');
});

test('returns a refund to its goal', async ({ page, home }) => {
    const goal = await createGoal(page, home, 'Compu', '5,000');
    await reserve(page, goal, '1,000');
    await link(page, 'Usarlo en un gasto').click();
    await amount(page).fill('800');
    await option(page, 'Otros').check();
    await button(page, 'Guardar en Personal').click();
    await page.waitForURL(home);
    await page.locator('main li a', { hasText: 'Otros' }).first().click();
    await page.waitForURL('**/movements/*');
    const purchase = page.url();
    await link(page, 'Me devolvieron dinero').click();
    await expect(inGroup(page, '¿Regresa a una meta?', 'Compu')).toBeChecked();
    await amount(page).fill('300');
    await fits(page);
    await button(page, 'Guardar en Personal').click();
    await page.waitForURL(home);
    await page.goto(goal);
    await see(page, 'Ya se usaron $500.00 y quedan apartados $500.00', 'Devuelto');

    await page.goto(purchase);
    await button(page, 'Anular').click();
    await button(page, 'Sí, anular').click();
    await see(page, 'Anula primero la devolución');
});

test('asks whether moved money belongs to a goal', async ({ page, home }) => {
    const goal = await createGoal(page, home, 'Compu', '5,000');
    await reserve(page, goal, '1,000');
    await page.goto(`${home}/movements/create?type=transfer`);
    await missing(page, '¿Es dinero de una meta?');
    await amount(page).fill('600');
    await inGroup(page, '¿De dónde sale?', 'Nu').check();
    await inGroup(page, '¿A dónde va?', 'Ahorro').check();
    await inGroup(page, '¿Es dinero de una meta?', /Compu/).check();
    await fits(page);
    await inGroup(page, '¿De dónde sale?', 'Cartera').check();
    await missing(page, '¿Es dinero de una meta?');
    await inGroup(page, '¿De dónde sale?', 'Nu').check();
    await expect(inGroup(page, '¿Es dinero de una meta?', 'No')).toBeChecked();
    await inGroup(page, '¿Es dinero de una meta?', /Compu/).check();
    await button(page, 'Mover dinero').click();
    await page.waitForURL(home);
    await see(page, '$14,684', '$400.00 para metas', 'Libres: $14,284.00');
    await page.goto(goal);
    await see(page, 'Movido a otra cuenta', 'Faltan $4,000.00');
});

test('pays something due with a goal and warns when money runs short', async ({ page, home }) => {
    const goal = await createGoal(page, home, 'Seguro', '14,000');
    await reserve(page, goal, '14,000');
    await page.goto(`${home}/bills/create`);
    await amount(page).fill('2,000');
    await page.getByLabel('¿Qué es?').fill('Póliza');
    await option(page, 'Otros').check();
    await button(page, 'Guardar pago').click();
    await page
        .getByRole('link', { name: /^Póliza/ })
        .first()
        .click();
    await inGroup(page, '¿Usas dinero de una meta?', /Seguro/).check();
    await fits(page);
    await button(page, 'Registrar pago').click();
    await see(page, 'Listo, se registró el pago');
    await page.goto(goal);
    await see(page, 'Ya se usaron $2,000.00 y quedan apartados $12,000.00');

    await page.goto(`${home}/goals`);
    await missing(page, 'Apartaste más de lo que hay');
    await spend(page, home, '1,000', 'Comida', 'Nu');
    await page.goto(`${home}/goals`);
    await see(page, 'Apartaste más de lo que hay', 'Tiene $11,365.00 y apartaste $12,000.00');
    await fits(page);
});

test.describe('with a family', () => {
    test.use({ family: true });

    test('shows who saved, never from which account', async ({ page, home, person, browser }) => {
        await link(page, 'Familia').click();
        await page.waitForURL((url) => url.href !== home);
        const goal = await createGoal(page, page.url(), 'Viaje familiar', '9,000');
        await reserve(page, goal, '1,500');
        await see(page, 'Quién ha puesto', 'Demo');
        await fits(page);
        await page.goto(`${home}/goals`);
        await see(page, 'Apartado para la familia', 'Viaje familiar');

        const mother = await openAs(browser, person.mother, person.password);
        await mother.goto(goal);
        await see(mother, '$1,500');
        expect(await mother.content()).not.toContain('"Nu"');
        await missing(mother, 'Editar meta');

        await page.goto(`${goal}/edit`);
        await button(page, 'Cerrar esta meta').click();
        await button(page, 'Sí, cerrar').click();
        await see(page, 'Meta cerrada');
        await page.goto(`${home}/goals`);
        await missing(page, 'Viaje familiar');
    });
});
