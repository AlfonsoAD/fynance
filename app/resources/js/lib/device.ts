import { onMounted, onUnmounted, ref } from 'vue';

interface InstallPrompt extends Event {
    prompt: () => Promise<void>;
}

const installPrompt = ref<InstallPrompt | null>(null);

export function startDevice() {
    if (typeof window === 'undefined') return;
    window.addEventListener('beforeinstallprompt', (event) => {
        event.preventDefault();
        installPrompt.value = event as InstallPrompt;
    });
    window.addEventListener('appinstalled', () => (installPrompt.value = null));
    if (import.meta.env.PROD && 'serviceWorker' in navigator) {
        window.addEventListener('load', () => void navigator.serviceWorker.register('/sw.js').catch(() => undefined));
    }
}

export const isInstalled = () =>
    window.matchMedia('(display-mode: standalone)').matches ||
    ('standalone' in navigator && navigator.standalone === true);

export async function install() {
    await installPrompt.value?.prompt();
    installPrompt.value = null;
}

export { installPrompt };

export function useOnline() {
    const online = ref(true);
    const update = () => (online.value = navigator.onLine);
    onMounted(() => {
        update();
        window.addEventListener('online', update);
        window.addEventListener('offline', update);
    });
    onUnmounted(() => {
        window.removeEventListener('online', update);
        window.removeEventListener('offline', update);
    });
    return online;
}
