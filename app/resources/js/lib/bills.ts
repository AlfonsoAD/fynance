import { dayMonth, daysBetween } from '@/lib/dates';
import { formatMoney } from '@/lib/money';
import type { Occurrence, Schedule } from '@/types';

export const inCurrency = (amount: string, currency: string) =>
    currency === 'MXN' ? formatMoney(amount) : `${formatMoney(amount)} ${currency}`;

export function dueNote(o: Occurrence, today: string): string {
    const days = daysBetween(today, o.due_on);
    const when =
        days < 0
            ? `Venció el ${dayMonth(o.due_on)}`
            : days === 0
              ? 'Vence hoy'
              : days === 1
                ? 'Vence mañana'
                : `Vence el ${dayMonth(o.due_on)}`;
    return /^0+\.0+$/.test(o.paid) ? when : `${when} · Pagaste ${inCurrency(o.paid, o.currency)}`;
}

export const cadences = [
    { value: 'monthly:1', label: 'Cada mes' },
    { value: 'monthly:2', label: 'Cada 2 meses' },
    { value: 'monthly:3', label: 'Cada 3 meses' },
    { value: 'monthly:6', label: 'Cada 6 meses' },
    { value: 'annual:1', label: 'Cada año' },
    { value: 'weekly:1', label: 'Cada semana' },
    { value: 'semimonthly:1', label: 'Cada quincena' },
    { value: 'once:1', label: 'Solo una vez' },
];

export const cadenceOf = (s: Schedule) => `${s.frequency}:${s.interval}`;
export const cadenceLabel = (s: Schedule) => cadences.find((c) => c.value === cadenceOf(s))?.label ?? '';
