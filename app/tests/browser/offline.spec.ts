import { button, expect, link, missing, see, test } from './support';

test('caches only static files and never shows money offline', async ({ page, home, context, request }) => {
    for (const path of ['/manifest.json', '/sw.js', '/offline.html', '/icons/192.png']) {
        expect((await request.get(path)).status(), path).toBe(200);
    }
    expect((await request.get('/login')).headers()['cache-control']).toBe('no-store');
    await page.evaluate(() => navigator.serviceWorker.ready.then(() => undefined));
    await page.reload();
    await expect.poll(() => page.evaluate(() => !!navigator.serviceWorker.controller)).toBe(true);
    await page.goto(`${home}/history`);
    await page.goto(`${home}/more`);
    const cached = () =>
        page.evaluate(async () => {
            const paths: string[] = [];
            for (const name of await caches.keys())
                for (const entry of await (await caches.open(name)).keys()) paths.push(new URL(entry.url).pathname);
            return paths;
        });
    await expect.poll(async () => (await cached()).length).toBeGreaterThan(3);
    expect((await cached()).filter((path) => path !== '/offline.html' && !path.startsWith('/build/assets/'))).toEqual(
        [],
    );

    await context.setOffline(true);
    await see(page, 'Sin conexión. Lo que ves');
    await page.goto(home).catch(() => undefined);
    await see(page, 'Sin conexión');
    await missing(page, '$');
    await context.setOffline(false);
    await link(page, 'Volver a intentar').click();
    await see(page, 'Dinero disponible');

    await page.goto(`${home}/more`);
    await button(page, 'Salir').click();
    await page.waitForURL('**/login');
    await page.goBack();
    await missing(page, '$15');
});
