import { expect, fits, option, see, test } from './support';

test('follows the system until someone chooses a theme', async ({ page, home }) => {
    const root = page.locator('html');
    const background = page.locator('body');
    await expect(root).toHaveAttribute('data-theme', 'light');
    await page.emulateMedia({ colorScheme: 'dark' });
    await expect(root).toHaveAttribute('data-theme', 'dark');
    await expect(background).toHaveCSS('background-color', 'rgb(18, 18, 20)');

    await page.goto('/profile');
    await expect(option(page, 'Automático')).toBeChecked();
    await option(page, 'Claro').check();
    await expect(root).toHaveAttribute('data-theme', 'light');
    await page.goto(home);
    await expect(root).toHaveAttribute('data-theme', 'light');
    await expect(background).toHaveCSS('background-color', 'rgb(255, 255, 255)');

    await page.emulateMedia({ colorScheme: 'light' });
    await page.goto('/profile');
    await expect(option(page, 'Claro')).toBeChecked();
    await option(page, 'Oscuro').check();
    await page.reload();
    await expect(root).toHaveAttribute('data-theme', 'dark');
    await see(page, 'Apariencia');
    await fits(page);
    await option(page, 'Automático').check();
    await expect(root).toHaveAttribute('data-theme', 'light');
});
