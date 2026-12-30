// Amounts stay as decimal strings; they never become JavaScript numbers.
export function formatMoney(amount: string): string {
    const negative = amount.startsWith('-');
    const [whole = '0', cents = ''] = amount.replace('-', '').split('.');
    return `${negative ? '−' : ''}$${whole.replace(/\B(?=(\d{3})+$)/g, ',')}.${cents.padEnd(2, '0')}`;
}

// "1,250" groups thousands; "250,50" uses a decimal comma.
export function parseMoney(text: string): string | null {
    let value = text.trim().replace(/[$\s]/g, '');
    if (/^-?\d{1,3}(,\d{3})+(\.\d{1,2})?$/.test(value)) value = value.replaceAll(',', '');
    const match = /^(-?\d{1,9})(?:[.,](\d{1,2}))?$/.exec(value);
    return match ? `${match[1]}.${(match[2] ?? '').padEnd(2, '0')}` : null;
}

const cents = (amount: string) => {
    const [whole = '0', part = ''] = amount.replace('-', '').split('.');
    const value = BigInt(whole + part.padEnd(2, '0').slice(0, 2));
    return amount.startsWith('-') ? -value : value;
};

export const compareMoney = (a: string, b: string) => Number(cents(a) > cents(b)) - Number(cents(a) < cents(b));

export const subtractMoney = (a: string, b: string) => fromCents(cents(a) - cents(b));

export const sumMoney = (amounts: string[]) => fromCents(amounts.reduce((total, a) => total + cents(a), 0n));

export const plainMoney = (amount: string) => formatMoney(amount).replace('$', '').replace('−', '-');

// Digits fill in from the cents: 1, 12 and 1250 read 0.01, 0.12 and 12.50. More digits than an amount holds give null.
export function typedMoney(text: string): string | null {
    if (text === '' || text === '-') return text;
    const digits = text.replace(/\D/g, '').replace(/^0+/, '');
    if (digits.length > 11) return null;
    return `${text.startsWith('-') ? '-' : ''}${plainMoney(fromCents(BigInt(digits || '0')))}`;
}

export const addZeros = (text: string) => (text ? (typedMoney(`${text}00`) ?? text) : text);

function fromCents(value: bigint): string {
    const digits = String(value < 0n ? -value : value).padStart(3, '0');
    return `${value < 0n ? '-' : ''}${digits.slice(0, -2)}.${digits.slice(-2)}`;
}
