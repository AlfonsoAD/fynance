import '../css/app.css';
import { createInertiaApp } from '@inertiajs/vue3';
import { startDevice } from '@/lib/device';

startDevice();
void createInertiaApp({ serverHead: true, progress: { color: 'var(--color-ink)' } });
