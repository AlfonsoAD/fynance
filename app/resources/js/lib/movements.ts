import type { Concept, Movement } from '@/types';

export type Flow = 'in' | 'out' | 'neutral';

export function describe(m: Movement): { title: string; detail: string; flow: Flow; sign: string } {
    switch (m.kind) {
        case 'expense':
        case 'interest_paid':
        case 'payment':
            return { title: m.debit_name, detail: m.credit_name, flow: 'out', sign: '−' };
        case 'interest_earned':
        case 'income':
            return { title: m.credit_name, detail: m.debit_name, flow: 'in', sign: '+' };
        case 'contribution':
            return m.debit_name === 'Aportación al hogar'
                ? { title: 'Aportación al hogar', detail: m.credit_name, flow: 'out', sign: '−' }
                : { title: `Aportación de ${m.contributor}`, detail: m.debit_name, flow: 'in', sign: '+' };
        case 'refund':
            return { title: `Devolución de ${m.credit_name}`, detail: m.debit_name, flow: 'in', sign: '+' };
        case 'card_payment':
            return { title: `Pago de ${m.debit_name}`, detail: `Desde ${m.credit_name}`, flow: 'neutral', sign: '' };
        case 'debt_payment':
            return { title: `Pago de deuda: ${m.debit_name}`, detail: m.credit_name, flow: 'out', sign: '−' };
        case 'debt_collection':
            return { title: `Te pagó: ${m.credit_name}`, detail: m.debit_name, flow: 'in', sign: '+' };
        case 'loan_received':
            return { title: `Préstamo recibido: ${m.credit_name}`, detail: m.debit_name, flow: 'in', sign: '+' };
        case 'loan_given':
            return { title: `Prestaste a: ${m.debit_name}`, detail: m.credit_name, flow: 'out', sign: '−' };
        case 'opening':
            return {
                title: 'Saldo inicial',
                detail: m.credit_name === 'Saldo inicial' ? m.debit_name : m.credit_name,
                flow: 'neutral',
                sign: '',
            };
        case 'adjustment': {
            const isGain = m.credit_name === 'Ajustes';
            return {
                title: 'Ajuste de saldo',
                detail: isGain ? m.debit_name : m.credit_name,
                flow: 'neutral',
                sign: isGain ? '+' : '−',
            };
        }
        default:
            return { title: 'Traspaso', detail: `${m.credit_name} a ${m.debit_name}`, flow: 'neutral', sign: '' };
    }
}

const key = (workspace: string) => `history:${workspace}`;

export const rememberHistory = (workspace: string) => sessionStorage.setItem(key(workspace), window.location.search);
export const historyUrl = (workspace: string) =>
    `/w/${workspace}/history${sessionStorage.getItem(key(workspace)) ?? ''}`;

// A corrected movement keeps offering its own detail, even after it left the budget.
export function conceptChoices(concepts: Concept[], category: string, original?: Movement | null) {
    const list = concepts.filter((c) => c.category_id === category).map((c) => ({ value: c.id, label: c.name }));
    const own = original?.concept_id;
    if (own && [original.debit_id, original.credit_id].includes(category) && !list.some((c) => c.value === own))
        list.push({ value: own, label: original.concept });
    return list.length ? [...list, { value: '', label: 'Sin detalle' }] : [];
}
