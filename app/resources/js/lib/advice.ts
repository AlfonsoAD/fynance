import { formatMoney } from '@/lib/money';
import type { Advice } from '@/types';

interface AdviceText {
    title: string;
    detail: string;
    path: string;
    urgent: boolean;
}

const positive = (amount: string) => formatMoney(amount.replace('-', ''));

export function adviceText(a: Advice): AdviceText {
    const dollars = a.dollars ? ' Faltan de contar los pagos en dólares.' : '';
    switch (a.kind) {
        case 'short':
            return {
                title: `Faltan ${positive(a.left)} para los próximos pagos`,
                detail: `Hay ${formatMoney(a.base)} libres y ${formatMoney(a.amount)} por pagar en ${a.days} días. Evita gastos que puedan esperar.${dollars}`,
                path: 'bills',
                urgent: true,
            };
        case 'committed':
            return {
                title: `${formatMoney(a.amount)} ya son para pagos`,
                detail: `De ${formatMoney(a.base)} libres, quedan ${formatMoney(a.left)} para los próximos ${a.days} días.${dollars}`,
                path: 'bills',
                urgent: false,
            };
        case 'over':
            return {
                title: `${a.category} superó su presupuesto por ${positive(a.left)}`,
                detail: 'Si puedes, no gastes más en esto hasta el próximo mes.',
                path: 'budget',
                urgent: true,
            };
        case 'unpaid':
            return {
                title: `A ${a.category} no le alcanza para sus pagos`,
                detail: `Quedan ${formatMoney(a.left)} del presupuesto y faltan ${formatMoney(a.amount)} por pagar este mes.`,
                path: 'budget',
                urgent: false,
            };
        case 'pace':
            return { title: `Baja el ritmo en ${a.category}`, detail: paceDetail(a), path: 'budget', urgent: false };
        case 'unusual':
            return {
                title: `${a.category} va ${formatMoney(a.amount)} arriba de lo normal`,
                detail: `Van ${formatMoney(a.left)} este mes. El promedio de los últimos tres es ${formatMoney(a.base)}.`,
                path: `history?q=${encodeURIComponent(a.category)}`,
                urgent: false,
            };
    }
}

function paceDetail(a: Advice): string {
    if (/^0+(\.0+)?$/.test(a.left)) return 'Ya no queda presupuesto para el resto del mes.';
    const used = a.percent > a.elapsed ? `Va ${a.elapsed}% del mes y ya se usó ${a.percent}%. ` : '';
    const daily = a.days > 1 && a.per_day ? `, unos ${formatMoney(a.per_day)} al día` : '';
    return `${used}Quedan ${formatMoney(a.left)}${daily}.`;
}
