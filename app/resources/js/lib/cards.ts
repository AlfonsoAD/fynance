import { dayMonth, daysBetween } from '@/lib/dates';
import { formatMoney } from '@/lib/money';
import type { Card } from '@/types';

const isZero = (amount: string) => /^-?0+(\.0+)?$/.test(amount);

export type CardStatus = 'unset' | 'unknown' | 'covered' | 'due' | 'late';

export function cardStatus(card: Card, today: string): CardStatus {
    if (!card.cycle) return 'unset';
    if (card.cycle.remaining === null) return 'unknown';
    if (isZero(card.cycle.remaining)) return 'covered';
    return card.cycle.due_on < today ? 'late' : 'due';
}

export function dueText(card: Card, today: string): string {
    if (!card.cycle) return '';
    const days = daysBetween(today, card.cycle.due_on);
    const day = dayMonth(card.cycle.due_on);
    if (days < 0) return `Venció el ${day}.`;
    if (days === 0) return `Vence hoy, ${day}.`;
    if (days === 1) return `Vence mañana, ${day}.`;
    return `Vence el ${day}, en ${days} días.`;
}

export function cardNote(card: Card, today: string): string {
    switch (cardStatus(card, today)) {
        case 'unset':
            return 'Agrega su fecha de corte';
        case 'unknown':
            return `Falta tu estado de cuenta. ${dueText(card, today)}`;
        case 'covered':
            return 'Nada por pagar de este corte';
        default:
            return `Paga ${formatMoney(card.cycle!.remaining!)}. ${dueText(card, today)}`;
    }
}
