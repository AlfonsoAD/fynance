import { defineConfig } from '@playwright/test';

export default defineConfig({
    testDir: 'tests/browser',
    globalSetup: './tests/browser/setup.ts',
    outputDir: 'storage/framework/browser-results',
    fullyParallel: true,
    forbidOnly: !!process.env.CI,
    workers: process.env.CI ? 2 : 4,
    timeout: 45_000,
    expect: { timeout: 8_000 },
    use: {
        channel: 'chrome',
        baseURL: `http://127.0.0.1:${process.env.BROWSER_PORT ?? '8020'}`,
        viewport: { width: 390, height: 844 },
        locale: 'es-MX',
        timezoneId: 'America/Matamoros',
        actionTimeout: 8_000,
        screenshot: 'only-on-failure',
        trace: 'retain-on-failure',
    },
});
