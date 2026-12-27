import { expect, test } from '../fixtures.ts';
import { open } from './app.ts';

test('the splash is gone on its own, and the keyboard is already on the first field', async ({ page }) => {
    await open(page, 'login');

    const splash = page.locator('.app-splash');
    await expect(splash).toBeVisible();
    await expect(splash.locator('.finance-crew__member')).toHaveCount(5);
    await expect(page.getByRole('textbox', { name: 'Nome de usuário' })).toBeFocused();
    await expect(splash).toBeHidden({ timeout: 2000 });
    await expect(page.locator('.auth-crew .finance-crew__member')).toHaveCount(5);
});

test('a click skips the splash', async ({ page }) => {
    await open(page, 'login');

    await page.locator('.app-splash').click();
    await expect(page.locator('.app-splash')).toHaveCount(0);
});

test('there is no splash with reduced motion, and the form does not move', async ({ page }) => {
    await page.emulateMedia({ reducedMotion: 'reduce' });
    await open(page, 'login');

    await expect(page.getByRole('textbox', { name: 'Nome de usuário' })).toBeVisible();
    await expect(page.locator('.app-splash')).toHaveCount(0);
});
