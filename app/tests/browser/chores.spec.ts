import { button, expect, fits, inGroup, link, missing, openAs, option, see, test } from './support';

test.use({ family: true });

test('shares the housework and hands over a turn', async ({ page, home, person, browser }) => {
    await link(page, 'Familia').click();
    await page.waitForURL((url) => url.href !== home);
    const family = page.url();
    await see(page, 'Repartir los quehaceres');
    await link(page, 'Quehaceres').click();
    await link(page, 'Agregar la primera tarea').click();
    await page.getByLabel('¿Qué hay que hacer?').fill('Trastes');
    await option(page, 'Ciertos días').check();
    await button(page, 'Guardar tarea').click();
    await see(page, 'Elige al menos un día.');
    await option(page, 'Todos los días').check();
    await see(page, 'Orden: Demo, Mamá.');
    await page.getByRole('checkbox', { name: 'Mamá' }).uncheck();
    await button(page, 'Guardar tarea').click();
    await see(page, 'Para turnarse se necesitan al menos dos personas.');
    await page.getByRole('checkbox', { name: 'Mamá' }).check();
    await option(page, 'Pesado').check();
    await fits(page);
    await button(page, 'Guardar tarea').click();
    await see(page, 'Te toca 1 tarea hoy.', 'Todos los días · Se turnan Demo, Mamá');
    await missing(page, 'Mañana · Le toca a Mamá');
    await button(page, 'Ver lo de todos').click();
    await see(page, 'Mañana · Le toca a Mamá');
    await fits(page);

    await page.goto(family);
    await see(page, 'Quehaceres de hoy');
    await button(page, 'Ya hice Trastes').click();
    await see(page, 'Listo, quedó hecha.', 'Hoy no te toca nada.');
    expect(page.url()).toBe(family);
    await link(page, 'Quehaceres').click();
    await page.getByRole('link', { name: /^Trastes Tú/ }).click();
    await button(page, 'Dejarla pendiente otra vez').click();
    await see(page, 'Te toca 1 tarea hoy.');
    await page.goto(family);
    await fits(page);
    await page.getByRole('link', { name: /^Trastes Hoy/ }).click();
    await inGroup(page, '¿No puedes? Pídeselo a alguien', 'Mamá').check();
    await fits(page);
    await button(page, 'Pedir el favor').click();
    await see(page, 'Falta que Mamá acepte');

    const mother = await openAs(browser, person.mother, person.password);
    await mother.goto(family);
    await see(mother, 'Te piden un favor');
    await mother.goto(`${family}/chores`);
    await fits(mother);
    await expect(mother.getByText('Agregar una tarea')).toHaveCount(0);
    await button(mother, 'Aceptar Trastes').click();
    await see(mother, 'Listo, ahora te toca a ti.', 'Te toca 1 tarea hoy.');
    await button(mother, 'Ya hice Trastes').click();
    await see(mother, 'Listo, quedó hecha.', 'Hoy no te toca nada.', '3 puntos', 'Tú · Hoy');

    await page.goto(`${family}/chores`);
    await see(page, 'Hoy no te toca nada.', 'Hechas hace poco', '3 puntos', 'Mamá · Hoy');
    await page.getByRole('link', { name: /^Trastes Mamá/ }).click();
    await button(page, 'Dejarla pendiente otra vez').click();
    await see(page, 'Les toca a los demás', 'Le toca a Mamá');

    await page.getByRole('link', { name: /Se turnan/ }).click();
    await expect(option(page, 'Pesado')).toBeChecked();
    await fits(page);
    await button(page, 'Quitar esta tarea').click();
    await button(page, 'Sí, quitar').click();
    await see(page, 'Listo, se quitó.', 'Agregar la primera tarea');
});
