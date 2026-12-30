import { adviceText } from '@/lib/advice';
import { dueNote, inCurrency } from '@/lib/bills';
import { cardStatus, dueText } from '@/lib/cards';
import { owes, statusNote } from '@/lib/contributions';
import { daysBetween } from '@/lib/dates';
import { formatMoney } from '@/lib/money';
import type { Advice, Card, ContributionStatus, Occurrence } from '@/types';

export interface AttentionItem {
    title: string;
    detail: string;
    amount?: string;
    path: string;
    urgent: boolean;
}

interface Situation {
    advice: Advice[];
    cards: Card[];
    contribution?: ContributionStatus | null;
    due: Occurrence[];
    today: string;
}

const LIMIT = 3;
const SOON_DAYS = 7;

export function attentionItems({ advice, cards, contribution, due, today }: Situation): AttentionItem[] {
    const isSoon = (day: string) => daysBetween(today, day) <= SOON_DAYS;
    const payments: AttentionItem[] = [
        ...due
            .filter((o) => isSoon(o.due_on))
            .map((o) => ({
                title: `${o.due_on < today ? 'Pago vencido' : 'Próximo pago'}: ${o.name}`,
                detail: dueNote(o, today),
                amount: inCurrency(o.remaining, o.currency),
                path: 'bills',
                urgent: o.due_on < today,
            })),
        ...cards
            .filter((c) => ['due', 'late'].includes(cardStatus(c, today)) && isSoon(c.cycle!.due_on))
            .map((c) => ({
                title: `Paga ${c.name}`,
                detail: dueText(c, today),
                amount: formatMoney(c.cycle!.remaining!),
                path: `cards/${c.id}`,
                urgent: cardStatus(c, today) === 'late',
            })),
    ];
    const owed: AttentionItem[] =
        contribution && owes(contribution)
            ? [
                  {
                      title: 'Tu aportación',
                      detail: statusNote(contribution, today),
                      amount: `Faltan ${formatMoney(contribution.owed)}`,
                      path: 'contributions',
                      urgent: false,
                  },
              ]
            : [];
    // The total of the next payments repeats what a payment listed by name already says.
    const tips = advice.filter((a) => a.kind !== 'committed' || !payments.length).map(adviceText);
    const items = [...payments, ...owed, ...tips];
    return [...items.filter((i) => i.urgent), ...items.filter((i) => !i.urgent)].slice(0, LIMIT);
}
