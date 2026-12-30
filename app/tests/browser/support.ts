import { execFile } from 'node:child_process';
import { randomUUID } from 'node:crypto';
import { promisify } from 'node:util';
import { type Browser, expect, type Page, test as base } from '@playwright/test';

export { expect };

const password = 'synthetic-pass-1';
const widths = [1366, 820, 390, 320];

export interface Person {
    email: string;
    mother: string;
    password: string;
}

interface Options {
    accounts: boolean;
    family: boolean;
}

interface Fixtures {
    person: Person;
    home: string;
}

// Every test signs in as someone new, so tests can run at the same time on one database.
export const test = base.extend<Options & Fixtures>({
    accounts: [true, { option: true }],
    family: [false, { option: true }],
    person: async ({ accounts, family }, use) => {
        const email = `${randomUUID()}@example.test`;
        await promisify(execFile)(process.env.BROWSER_SERVER!, ['browser:people'], {
            cwd: process.env.APP_BASE_PATH,
            env: {
                ...process.env,
                BROWSER_EMAIL: email,
                BROWSER_PASSWORD: password,
                BROWSER_ACCOUNTS: accounts ? '1' : '0',
                BROWSER_FAMILY: family ? '1' : '0',
            },
        });
        await use({ email, mother: `mama-${email}`, password });
    },
    home: async ({ page, person }, use) => {
        const errors: string[] = [];
        page.on('pageerror', (error) => errors.push(error.message));
        page.on('console', (message) => {
            const network = message.text().startsWith('Failed to load resource');
            if (['error', 'warning'].includes(message.type()) && !network) errors.push(message.text());
        });
        await signIn(page, person.email, person.password);
        await use(page.url());
        expect(errors).toEqual([]);
    },
});

export async function signIn(page: Page, email: string, secret: string) {
    await page.goto('/login');
    await page.getByLabel('Correo').fill(email);
    await page.getByLabel('Contraseña').fill(secret);
    await button(page, 'Entrar').click();
    await page.waitForURL('**/w/**');
}

export async function openAs(browser: Browser, email: string, secret: string) {
    const page = await (await browser.newContext()).newPage();
    await signIn(page, email, secret);
    return page;
}

export const link = (page: Page, name: string) => page.getByRole('link', { name, exact: true }).first();
export const button = (page: Page, name: string) => page.getByRole('button', { name, exact: true });
export const amount = (page: Page) => page.locator('#amount');
export const option = (page: Page, name: string) => page.getByRole('radio', { name, exact: true });
export const inGroup = (page: Page, group: string, name: string | RegExp) =>
    page.getByRole('group', { name: group }).getByRole('radio', { name, exact: typeof name === 'string' });
export const see = (page: Page, ...texts: string[]) => {
    const body = page.locator('body');
    return Promise.all(texts.map((text) => expect(body).toContainText(text, { useInnerText: true })));
};
export const missing = (page: Page, text: string) =>
    expect(page.locator('body')).not.toContainText(text, { useInnerText: true });

export async function fits(page: Page) {
    const original = page.viewportSize()!;
    for (const width of widths) {
        await page.setViewportSize({ width, height: 844 });
        await expect
            .poll(() => page.evaluate(() => document.documentElement.scrollWidth - innerWidth), {
                message: `horizontal scroll at ${width}px`,
            })
            .toBeLessThanOrEqual(0);
    }
    await page.setViewportSize(original);
}

export async function spend(page: Page, home: string, cost: string, category: string, account?: string) {
    await page.goto(`${home}/movements/create`);
    await amount(page).fill(cost);
    const all = button(page, 'Ver todas');
    if (await all.count()) await all.click();
    await option(page, category).check();
    if (account) await option(page, account).check();
    await button(page, 'Guardar en Personal').click();
    await page.waitForURL(home);
}

// The server saves the first attempt, but its answer never arrives.
export async function loseFirstAnswer(page: Page, url: string) {
    let lost = false;
    await page.route(url, async (route) => {
        if (lost || route.request().method() !== 'POST') return route.continue();
        lost = true;
        await route.fetch({ maxRedirects: 0 });
        await route.abort();
    });
}

export function day(offset: number): string {
    const date = new Date(Date.now() + offset * 86_400_000);
    return date.toLocaleDateString('en-CA', { timeZone: 'America/Matamoros' });
}
