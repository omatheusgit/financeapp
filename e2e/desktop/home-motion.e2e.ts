import { type Page } from '@playwright/test';
import { expect, test } from '../fixtures.ts';
import { addMovement, onboard, open, signUp } from './app.ts';

// Animations that started on the home since the page loaded: they are too short to be caught by polling.
function started(page: Page): Promise<string[]> {
    return page.evaluate(() => (window as unknown as { started: string[] }).started.splice(0));
}

test('the home builds itself once and then flashes what is new', async ({ page }) => {
    await page.addInitScript(() => {
        const names: string[] = [];
        (window as unknown as { started: string[] }).started = names;
        document.addEventListener('animationstart', event => {
            if ((event.target as Element).matches('.home-strip, .overview-dashboard .v-card')) {
                names.push(event.animationName);
            }
        });
    });
    await signUp(page);
    await onboard(page, { accountName: 'Conta do banco', openingBalance: '1000' });
    // Load the app on another screen, so that the next visit to the home is the first one.
    await open(page, 'finance/bills');
    await page.reload();
    const menu = page.getByRole('navigation', { name: 'Menu principal' });
    await menu.getByRole('link', { name: 'Início', exact: true }).click();
    await expect.poll(async () => (await started(page)).includes('ebk-rise')).toBe(true);

    await menu.getByRole('link', { name: 'Contas a pagar', exact: true }).click();
    await expect(page).toHaveURL(/finance\/bills/);
    await started(page);
    await menu.getByRole('link', { name: 'Início', exact: true }).click();
    await expect(page.locator('.home-strip')).toHaveClass(/home-seen/);
    await expect(page.locator('html')).toHaveAttribute('data-ebk-nav', 'settled');
    expect(await started(page)).toEqual([]);

    await addMovement(page, { type: 'Saída', amount: '10', description: 'primeiro', newCategory: 'Mercado' });
    await addMovement(page, { type: 'Saída', amount: '20', description: 'segundo' });
    const row = page.locator('.recent-transactions-widget__new');
    await expect(row).toHaveCount(1);
    await expect(row).toContainText('segundo');
});
