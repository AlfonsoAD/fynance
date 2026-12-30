// Loaded before the page paints, so the wrong theme never flashes. The CSP doesn't allow inline scripts.
(() => {
    const system = window.matchMedia('(prefers-color-scheme: dark)');
    window.applyTheme = () => {
        let chosen = null;
        try {
            chosen = localStorage.getItem('theme');
        } catch {
            // Storage can be blocked; the system's theme still works.
        }
        const dark = chosen ? chosen === 'dark' : system.matches;
        document.documentElement.dataset.theme = dark ? 'dark' : 'light';
        document.querySelector('meta[name=theme-color]').content = dark ? '#121214' : '#ffffff';
    };
    window.applyTheme();
    system.addEventListener('change', window.applyTheme);
    window.addEventListener('storage', window.applyTheme);
})();
