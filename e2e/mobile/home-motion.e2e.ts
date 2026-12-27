import { type Page } from '@playwright/test';
import { expect, test } from '../fixtures.ts';
import { addExpense, onboard, signUp } from './app.ts';

// Animations that started since the last call: they are too short to be caught by polling.
function started(page: Page): Promise<string[]> {
    return page.evaluate(() => (window as unknown as { started: string[] }).started.splice(0));
}

test('phone: the home builds itself once and then flashes what is new', async ({ page }) => {
    await page.addInitScript(() => {
        const names: string[] = [];
        (window as unknown as { started: string[] }).started = names;
        document.addEventListener('animationstart', event => {
            if ((event.target as Element).matches('.home-strip, .home-block')) {
                names.push(event.animationName);
            }
        });
    });
    const current = page.locator('.page-current');
    const bar = (name: string) => current.locator('.main-tabbar').getByRole('link', { name, exact: true }).tap();

    await signUp(page);
    await onboard(page, 'Banco de teste', '1000');
    // Load the app again, so that the next home is the first one of this load.
    await page.reload();
    await expect.poll(async () => (await started(page)).includes('ebk-rise')).toBe(true);

    await bar('Menu');
    await expect(current).toHaveAttribute('data-ebk-entered', '');
    await started(page);
    await bar('Início');
    await expect(current.locator('.home-block').first()).toBeVisible();
    await expect(current).toHaveAttribute('data-ebk-left', '');
    expect(await started(page)).not.toContain('ebk-rise');

    // More entries than the block shows: a full list was never read again after a new entry.
    for (const [amount, description] of [['10', 'primeiro'], ['20', 'segundo'], ['30', 'terceiro'], ['40', 'quarto']]) {
        await addExpense(page, amount!, description!);
        await expect(current.locator('.home-block').getByText(description!)).toBeVisible();
    }

    const row = current.locator('.home-row-new');
    await expect(row).toHaveCount(1);
    await expect(row).toContainText('quarto');
});
