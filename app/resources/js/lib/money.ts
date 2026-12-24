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

function fromCents(value: bigint): string {
    const digits = String(value < 0n ? -value : value).padStart(3, '0');
    return `${value < 0n ? '-' : ''}${digits.slice(0, -2)}.${digits.slice(-2)}`;
}
