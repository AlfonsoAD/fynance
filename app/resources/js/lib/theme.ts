declare global {
    interface Window {
        applyTheme?: () => void; // public/theme.js
    }
}

export const themes = [
    { value: 'auto', label: 'Automático' },
    { value: 'light', label: 'Claro' },
    { value: 'dark', label: 'Oscuro' },
];

export function savedTheme(): string {
    try {
        return localStorage.getItem('theme') ?? 'auto';
    } catch {
        return 'auto';
    }
}

export function saveTheme(theme: string) {
    try {
        if (theme === 'auto') localStorage.removeItem('theme');
        else localStorage.setItem('theme', theme);
    } catch {
        return;
    }
    window.applyTheme?.();
}
