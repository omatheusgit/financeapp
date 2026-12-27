import { type Page } from '@playwright/test';
import { expect, money, test } from '../fixtures.ts';
import { onboard, signUp } from './app.ts';

// The screen is in place in under half a second, so note each block as its animation starts.
function watchRises(page: Page): Promise<void> {
    return page.evaluate(() => {
        const rises: Record<string, string> = {};
        Object.assign(window, { rises });
        document.addEventListener('animationstart', event => {
            const element = event.target as HTMLElement;

            if (event.animationName === 'ebk-rise' && element.closest('.accounts-page')) {
                const name = element.classList.contains('account-list') ? 'group' : element.classList[element.classList.length - 1]!;
                rises[name] = getComputedStyle(element).animationDelay;
            }
        });
    });
}

test('phone: banks and cards rise in order and the net worth tab puts the total first', async ({ page }) => {
    const current = page.locator('.page-current');

    await signUp(page);
    await onboard(page, 'Banco de teste', '1000');

    await current.getByRole('link', { name: 'Menu', exact: true }).click();
    await watchRises(page);
    await current.locator('a[href="/account/list"]').click();
    await expect(current.locator('.account-today')).toBeVisible();
    await expect.poll(() => page.evaluate(() => (window as unknown as { rises: Record<string, string> }).rises))
        .toMatchObject({ 'account-net-worth': '0s', group: '0.06s' });

    await current.locator('.section-tabs').getByRole('link', { name: 'Patrimônio', exact: true }).click();
    await expect(current.locator('.networth-summary')).toContainText(money('1.000,00'));
    await expect(current.locator('.networth-bar').first()).toBeAttached();
});
