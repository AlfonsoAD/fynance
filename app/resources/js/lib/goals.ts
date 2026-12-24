import { dayMonth } from '@/lib/dates';
import { compareMoney, formatMoney } from '@/lib/money';
import type { Goal, GoalOption } from '@/types';

export const goalStatus = (goal: Goal) =>
    /^0+\.0+$/.test(goal.missing) ? 'Completa' : `Faltan ${formatMoney(goal.missing)}`;

export function goalNote(goal: Goal, today: string): string {
    if (goal.closed) return 'Cerrada';
    if (/^0+\.0+$/.test(goal.missing)) return 'Ya juntaste lo que querías.';
    if (!goal.target_on) return 'Sin fecha';
    if (goal.target_on <= today) return `Era para el ${goalDate(goal.target_on, today)}`;
    if (!goal.pace) return `Para el ${goalDate(goal.target_on, today)}`;
    const every = goal.pace.every === 'month' ? 'al mes' : 'a la semana';
    return `Aparta ${formatMoney(goal.pace.amount)} ${every} para llegar al ${goalDate(goal.target_on, today)}`;
}

export const heldChoices = (goals: GoalOption[]) =>
    goals
        .filter((g) => compareMoney(g.held, '0.00') > 0)
        .map((g) => ({ value: g.id, label: `${g.name} (${formatMoney(g.held)})` }));

const goalDate = (day: string, today: string) =>
    dayMonth(day) + (day.slice(0, 4) === today.slice(0, 4) ? '' : ` de ${day.slice(0, 4)}`);
