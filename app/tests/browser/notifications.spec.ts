import { button, expect, fits, link, see, test } from './support';

test.use({ permissions: ['notifications'] });

test('turns notifications on, chooses topics, and turns them off', async ({ page, home }) => {
    // Chrome can't reach its push service from a test, so the browser's half is simulated.
    await page.addInitScript(() => {
        const key = 'fake-push';
        const bytes = (length: number, first: number) =>
            btoa(String.fromCharCode(first, ...Array.from({ length: length - 1 }, () => 7)));
        const urlSafe = (text: string) => text.replaceAll('+', '-').replaceAll('/', '_').replaceAll('=', '');
        const subscription = () => {
            const saved = localStorage.getItem(key);
            if (!saved) return null;
            const { endpoint, p256dh } = JSON.parse(saved) as { endpoint: string; p256dh: string };
            return {
                endpoint,
                toJSON: () => ({ endpoint, keys: { p256dh, auth: urlSafe(bytes(16, 1)) } }),
                unsubscribe: () => Promise.resolve(localStorage.removeItem(key)),
            } as unknown as PushSubscription;
        };
        PushManager.prototype.getSubscription = () => Promise.resolve(subscription());
        PushManager.prototype.subscribe = async () => {
            const pair = await crypto.subtle.generateKey({ name: 'ECDH', namedCurve: 'P-256' }, true, ['deriveBits']);
            const raw = new Uint8Array(await crypto.subtle.exportKey('raw', pair.publicKey));
            const p256dh = urlSafe(btoa(String.fromCharCode(...raw)));
            const endpoint = `https://fcm.googleapis.com/fcm/send/${crypto.randomUUID()}`;
            localStorage.setItem(key, JSON.stringify({ endpoint, p256dh }));
            return subscription()!;
        };
    });
    await page.goto(`${home}/more`);
    await link(page, 'Avisos Lo que vence y lo que te toca, sin abrir la app').click();
    await button(page, 'Activar avisos').click();
    await see(page, 'Están activados');
    await fits(page);

    const saved = page.waitForResponse((r) => r.request().method() === 'PUT');
    await page.getByRole('checkbox', { name: /Lo que me toca en casa/ }).uncheck();
    await saved;
    await page.reload();
    await see(page, 'Están activados');
    await expect(page.getByRole('checkbox', { name: /Lo que me toca en casa/ })).not.toBeChecked();
    await expect(page.getByRole('checkbox', { name: /Pagos por vencer/ })).toBeChecked();

    await button(page, 'Desactivar en este equipo').click();
    await see(page, 'Están desactivados');
});

test('shows a notification that arrives with the app closed', async ({ page, home, context }) => {
    await page.goto(home);
    const origin = new URL(home).origin;
    const cdp = await context.newCDPSession(page);
    const registered = new Promise<string>((resolve) => {
        cdp.on('ServiceWorker.workerRegistrationUpdated', ({ registrations }) => {
            const ours = registrations.find((r) => r.scopeURL.startsWith(origin));
            if (ours) resolve(ours.registrationId);
        });
    });
    await cdp.send('ServiceWorker.enable');
    const registrationId = await registered;
    // A message sent while the worker is still activating can get lost. Real devices subscribe after that.
    const workerState = () => page.evaluate(async () => (await navigator.serviceWorker.ready).active?.state);
    await expect.poll(workerState).toBe('activated');
    // Chrome on Linux can drop a notification if getNotifications runs while it is still being shown.
    const worker = context.serviceWorkers()[0];
    await worker.evaluate(() => {
        const { registration } = self as unknown as { registration: ServiceWorkerRegistration };
        const show = registration.showNotification.bind(registration);
        const shown = new Promise<void>((resolve, reject) => {
            registration.showNotification = (...args) => {
                const showing = show(...args);
                showing.then(resolve, reject);
                return showing;
            };
        });
        Object.assign(self, { shown });
    });
    await cdp.send('ServiceWorker.deliverPushMessage', {
        origin,
        registrationId,
        data: JSON.stringify({ title: 'Mañana vence: Luz', body: 'Hoy te toca: Trastes', url: '/', tag: 'daily' }),
    });
    await worker.evaluate(() => (self as unknown as { shown: Promise<void> }).shown);
    const notifications = await page.evaluate(async () => {
        const registration = await navigator.serviceWorker.ready;
        return (await registration.getNotifications()).map((n) => `${n.title} | ${n.body}`);
    });
    expect(notifications).toEqual(['Mañana vence: Luz | Hoy te toca: Trastes']);
});
