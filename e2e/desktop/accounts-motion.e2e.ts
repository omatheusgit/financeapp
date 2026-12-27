import { expect, test } from '../fixtures.ts';
import { onboard, open, signUp } from './app.ts';

test('the accounts and net worth screens put net worth first', async ({ page }) => {
    await signUp(page);
    await onboard(page, { accountName: 'Conta do banco', openingBalance: '1000' });
    const main = page.getByRole('main');

    await page.getByRole('navigation', { name: 'Menu principal' }).getByRole('link', { name: 'Bancos e cartões', exact: true }).click();
    await expect(main.locator('.account-summary-amount')).toHaveCount(3);
    await expect(main).toContainText(/Patrimônio[\s\S]*O que você tem[\s\S]*O que você deve/);

    await open(page, 'finance/net-worth');
    await expect(main.locator('.networth-amount')).toHaveCount(3);
    await expect(main.locator('.networth-bar').first()).toBeAttached();
    await expect(main.locator('.v-card--variant-elevated')).toHaveCount(5);
});
