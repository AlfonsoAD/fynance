import { dayMonth, daysBetween } from '@/lib/dates';
import { formatMoney } from '@/lib/money';
import type { ContributionStatus } from '@/types';

const isZero = (amount: string) => /^0+(\.0+)?$/.test(amount);

export const owes = (s: ContributionStatus) => !isZero(s.owed);
export const hasCredit = (s: ContributionStatus) => !isZero(s.credit);

export function statusNote(s: ContributionStatus, today: string): string {
    if (owes(s)) return s.owed_since === today ? 'Toca hoy' : `Pendiente desde el ${dayMonth(s.owed_since!)}`;
    if (hasCredit(s)) return `${formatMoney(s.credit)} a favor`;
    if (!s.next_on) return 'Sin cuota';
    const days = daysBetween(today, s.next_on);
    return `Al corriente. Sigue el ${dayMonth(s.next_on)}${days === 1 ? ', mañana' : ''}`;
}

export const frequencies = [
    { value: 'weekly', label: 'Cada semana' },
    { value: 'semimonthly', label: 'Cada quincena' },
    { value: 'monthly', label: 'Cada mes' },
];
