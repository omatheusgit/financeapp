import { expect, test } from '../fixtures.ts';
import { onboard, openPlanned, signUp } from './app.ts';

test('phone: the Fiado screen holds its place while it loads', async ({ page }) => {
    const current = page.locator('.page-current');
    let release = () => {};
    const gate = new Promise<void>(resolve => release = resolve);
    await page.route('**/api/v1/finance/loans/summary.json*', async route => {
        await gate;
        await route.continue();
    });

    await signUp(page);
    await onboard(page, 'Banco de teste', '1000');
    await openPlanned(page, 'Fiado');

    await expect(current.locator('.fiado-skeleton')).toHaveCount(3);
    release();
    await expect(current.locator('.fiado-skeleton')).toHaveCount(0);
    await expect(current.locator('.fiado-total')).toContainText('Falta receber');
});
