export const palette = {
    corn: { label: 'Maíz', value: '#f7ca3e' },
    sky: { label: 'Cielo', value: '#8ec5f2' },
    mint: { label: 'Menta', value: '#8ed9b3' },
    pink: { label: 'Rosa', value: '#f7abc6' },
    peach: { label: 'Durazno', value: '#ffb47f' },
    lilac: { label: 'Lila', value: '#c7b6f5' },
    lime: { label: 'Lima', value: '#cddf62' },
    silver: { label: 'Plata', value: '#cdd1d8' },
} as const;

export type ColorKey = keyof typeof palette;

export function colorValue(key: string | undefined, fallback: ColorKey): string {
    return palette[(key ?? fallback) as ColorKey]?.value ?? palette[fallback].value;
}
