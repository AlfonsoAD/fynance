import { cadenceLabel, inCurrency } from '@/lib/bills';
import { dayMonth } from '@/lib/dates';
import { compareMoney } from '@/lib/money';
import type { Debt } from '@/types';

export const isPaid = (debt: Debt) => compareMoney(debt.balance, '0.00') <= 0;

export const debtStatus = (debt: Debt) =>
    isPaid(debt)
        ? 'Pagada'
        : `${debt.direction === 'owed' ? 'Debes' : 'Te deben'} ${inCurrency(debt.balance, debt.currency)}`;

export function debtNote(debt: Debt): string {
    if (debt.pending)
        return debt.pending === 1 ? 'Un pago sin separar intereses' : `${debt.pending} pagos sin separar intereses`;
    const s = debt.installment;
    if (!s) return '';
    return [
        `${inCurrency(s.amount, s.currency)} ${cadenceLabel(s).toLowerCase()}`,
        debt.next_due && `sigue el ${dayMonth(debt.next_due)}`,
    ]
        .filter(Boolean)
        .join(', ');
}
