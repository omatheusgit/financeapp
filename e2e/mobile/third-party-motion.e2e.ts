import { expect, test } from '../fixtures.ts';
import { onboard, openPlanned, signUp } from './app.ts';

test('phone: what others owe holds its place while it loads', async ({ page }) => {
    const current = page.locator('.page-current');
    let release = () => {};
    const gate = new Promise<void>(resolve => release = resolve);
    await page.route('**/api/v1/finance/thirdparty/pending.json*', async route => {
        await gate;
        await route.continue();
    });

    await signUp(page);
    await onboard(page, 'Banco de teste', '1000');
    await openPlanned(page, 'Me devem');

    await expect(current.locator('.third-party-skeleton')).toHaveCount(3);
    release();
    await expect(current.locator('.third-party-skeleton')).toHaveCount(0);
    await expect(current.locator('.third-party-list')).toContainText('De terceiros');
});
