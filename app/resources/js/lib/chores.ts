import { dayMonth, daysBetween } from '@/lib/dates';
import type { Chore, ChoreTurn } from '@/types';

export const efforts = [
    { value: '1', label: 'Ligero' },
    { value: '2', label: 'Medio' },
    { value: '3', label: 'Pesado' },
];

export const frequencies = [
    { value: 'daily', label: 'Todos los días' },
    { value: 'weekdays', label: 'Ciertos días' },
    { value: 'weekly', label: 'Cada semana' },
    { value: 'biweekly', label: 'Cada 2 semanas' },
    { value: 'monthly', label: 'Cada mes' },
];

export const weekdays = [
    { value: 1, label: 'Lunes' },
    { value: 2, label: 'Martes' },
    { value: 3, label: 'Miércoles' },
    { value: 4, label: 'Jueves' },
    { value: 5, label: 'Viernes' },
    { value: 6, label: 'Sábado' },
    { value: 0, label: 'Domingo' },
];

export const effortLabel = (effort: number) => efforts[effort - 1]?.label ?? '';

export function choreNote(chore: Chore): string {
    const days = weekdays.filter((d) => chore.days.includes(d.value)).map((d) => d.label.toLowerCase());
    const when = days.length
        ? days.join(', ').replace(/^./, (c) => c.toUpperCase())
        : (frequencies.find((f) => f.value === chore.frequency)?.label ?? '');
    const names = chore.members.map((m) => m.name);
    const who = !names.length ? 'Quien pueda' : names.length > 1 ? `Se turnan ${names.join(', ')}` : names[0];
    return `${when} · ${who}`;
}

export function dueText(turn: ChoreTurn, today: string): string {
    const days = daysBetween(today, turn.due_on);
    if (days === 0) return 'Hoy';
    if (days === 1) return 'Mañana';
    return days < 0 ? `Era para el ${dayMonth(turn.due_on)}` : `El ${dayMonth(turn.due_on)}`;
}

export function turnNote(turn: ChoreTurn, today: string, me: string): string {
    const who = !turn.member_id ? 'Quien pueda' : turn.member_id === me ? 'Te toca' : `Le toca a ${turn.member}`;
    const request = turn.asked ? `Falta que ${turn.asked} acepte` : turn.declined ? `${turn.declined} no puede` : '';
    return [dueText(turn, today), who, request].filter(Boolean).join(' · ');
}
