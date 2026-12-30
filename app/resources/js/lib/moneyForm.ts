import type { InertiaForm } from '@inertiajs/vue3';
import { ref, watch } from 'vue';
import { formatMoney, parseMoney } from '@/lib/money';

export const editableAmount = (amount?: string | null) => (amount ? formatMoney(amount).slice(1) : '');

// Sends an amount without ever claiming it was saved when the answer never arrived.
export function useMoneyForm<T extends { amount: string }>(form: InertiaForm<T>, initial = '') {
    const amount = ref(initial);
    const failure = ref('');
    watch(amount, () => (form.clearErrors as (field: string) => void)('amount'));

    function send(method: 'post' | 'put', url: string, options: { preserveState?: 'errors' } = {}): boolean {
        if (form.processing) return true;
        form.clearErrors();
        failure.value = '';
        const value = parseMoney(amount.value);
        if (value === null) {
            const message = amount.value.trim()
                ? 'Revisa el monto. Por ejemplo: 250 o 1,250.50'
                : 'Escribe cuánto fue.';
            (form.setError as (field: string, message: string) => void)('amount', message);
            return false;
        }
        if (!navigator.onLine) {
            failure.value = 'Sin conexión. No se registró todavía. Tus datos siguen aquí.';
            return true;
        }
        (form as { amount: string }).amount = value;
        const unknown = () => {
            failure.value = 'No sabemos si se guardó. Vuelve a intentarlo: no se registrará dos veces.';
            return false;
        };
        form.submit(method, url, { ...options, onNetworkError: unknown, onHttpException: unknown });
        return true;
    }

    return { amount, failure, send };
}
