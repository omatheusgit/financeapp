import { type Page } from '@playwright/test';
import { expect, test } from '../fixtures.ts';
import { onboard, open, signUp } from './app.ts';

// Name and delay of the animation of each card of the screen, in order.
function cards(page: Page): Promise<string[]> {
    return page.locator('.v-main .v-card--variant-elevated').evaluateAll(elements => elements.map(element => {
        const style = getComputedStyle(element);
        return `${style.animationName} ${style.animationDelay}`;
    }));
}

test('the accounts and net worth screens put net worth first and rise in order', async ({ page }) => {
    await signUp(page);
    await onboard(page, { accountName: 'Conta do banco', openingBalance: '1000' });
    const main = page.getByRole('main');

    await page.getByRole('navigation', { name: 'Menu principal' }).getByRole('link', { name: 'Bancos e cartões', exact: true }).click();
    await expect.poll(() => cards(page)).toEqual(['ebk-rise 0s', 'ebk-rise 0.08s', 'ebk-rise 0.16s', 'ebk-rise 0.16s']);
    await expect(main.locator('.account-summary-amount')).toHaveCount(3);
    await expect(main).toContainText(/Patrimônio[\s\S]*O que você tem[\s\S]*O que você deve/);

    await open(page, 'finance/net-worth');
    await expect(main.locator('.networth-amount')).toHaveCount(3);
    await expect(main.locator('.networth-bar').first()).toBeAttached();
    await expect(main.locator('.v-card--variant-elevated')).toHaveCount(5);
});
