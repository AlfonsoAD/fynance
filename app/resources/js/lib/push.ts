import { router } from '@inertiajs/vue3';

export type PushState = 'checking' | 'unsupported' | 'install' | 'denied' | 'off' | 'on';

const url = '/profile/devices';
const isApple = () => /iPhone|iPad|iPod/.test(navigator.userAgent);
const supported = () =>
    import.meta.env.PROD && 'serviceWorker' in navigator && 'PushManager' in window && 'Notification' in window;

async function current(): Promise<PushSubscription | null> {
    if (!supported()) return null;
    const registration = await navigator.serviceWorker.getRegistration();
    return (await registration?.pushManager.getSubscription()) ?? null;
}

export async function pushState(): Promise<PushState> {
    // An iPhone only offers notifications to installed apps.
    if (!supported()) return isApple() ? 'install' : 'unsupported';
    if (Notification.permission === 'denied') return 'denied';
    return Notification.permission === 'granted' && (await current()) ? 'on' : 'off';
}

function describe(subscription: PushSubscription) {
    const { endpoint, keys } = subscription.toJSON();
    return { endpoint: endpoint ?? '', p256dh: keys?.p256dh ?? '', auth: keys?.auth ?? '' };
}

function keyBytes(key: string) {
    const text = atob(key.replaceAll('-', '+').replaceAll('_', '/'));
    return Uint8Array.from(text, (char) => char.charCodeAt(0));
}

export async function turnOn(publicKey: string): Promise<PushState> {
    if ((await Notification.requestPermission()) !== 'granted') return pushState();
    const registration = await navigator.serviceWorker.ready;
    // A subscription made with older keys would never receive anything.
    await (await registration.pushManager.getSubscription())?.unsubscribe();
    const subscription = await registration.pushManager.subscribe({
        userVisibleOnly: true,
        applicationServerKey: keyBytes(publicKey),
    });
    const saved = await new Promise<boolean>((resolve) => {
        router.post(url, describe(subscription), {
            preserveScroll: true,
            preserveState: true,
            onSuccess: () => resolve(true),
            onError: () => resolve(false),
            onFinish: () => resolve(false),
        });
    });
    if (!saved) {
        await subscription.unsubscribe();
        throw new Error('The server did not save this device');
    }
    return 'on';
}

export async function turnOff(): Promise<PushState> {
    const subscription = await current();
    if (subscription) {
        const { endpoint } = subscription;
        await subscription.unsubscribe();
        router.delete(url, { data: { endpoint }, preserveScroll: true, preserveState: true });
    }
    return pushState();
}

// Once per visit, so the server knows who uses this browser now and recovers devices it forgot.
export async function syncDevice(user: number) {
    const key = `push-synced-${user}`;
    if (sessionStorage.getItem(key)) return;
    const subscription = await current();
    if (!subscription) return;
    sessionStorage.setItem(key, '1');
    await fetch(url, {
        method: 'POST',
        redirect: 'manual',
        headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
        body: JSON.stringify(describe(subscription)),
    });
}

export async function signOut() {
    const subscription = await current().catch(() => null);
    router.post('/logout', subscription ? { endpoint: subscription.endpoint } : {});
    await subscription?.unsubscribe().catch(() => false);
}
