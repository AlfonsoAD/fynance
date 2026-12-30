const parse = (day: string) => new Date(`${day}T12:00:00`);
const format = (day: string, options: Intl.DateTimeFormatOptions) => parse(day).toLocaleDateString('es-MX', options);

export function shortDate(day: string, today: string): string {
    if (day === today) return 'Hoy';
    const sameYear = day.slice(0, 4) === today.slice(0, 4);
    return format(day, { day: 'numeric', month: 'short', ...(sameYear ? {} : { year: 'numeric' }) });
}

export function longDate(day: string, today: string): string {
    const sameYear = day.slice(0, 4) === today.slice(0, 4);
    const text = format(day, {
        weekday: 'long',
        day: 'numeric',
        month: 'long',
        ...(sameYear ? {} : { year: 'numeric' }),
    });
    const days = Math.round((parse(today).getTime() - parse(day).getTime()) / 86_400_000);
    if (days === 0) return `Hoy, ${text}`;
    if (days === 1) return `Ayer, ${text}`;
    return text.charAt(0).toUpperCase() + text.slice(1);
}

export function monthLabel(month: string): string {
    const text = format(`${month}-01`, { month: 'long', year: 'numeric' });
    return text.charAt(0).toUpperCase() + text.slice(1);
}

export const dayMonth = (day: string) => format(day, { day: 'numeric', month: 'long' });
export const daysBetween = (from: string, to: string) =>
    Math.round((parse(to).getTime() - parse(from).getTime()) / 86_400_000);
export const weekdayName = (day: string) => format(day, { weekday: 'short' }).replace('.', '');
export const dayNumber = (day: string) => Number(day.slice(8));

export function addDays(day: string, days: number): string {
    const date = new Date(`${day}T00:00:00Z`);
    date.setUTCDate(date.getUTCDate() + days);
    return date.toISOString().slice(0, 10);
}
