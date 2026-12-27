import { expect, test } from '../fixtures.ts';
import { onboard, openPlanned, signUp } from './app.ts';

test('phone: the projection holds its place while it loads', async ({ page }) => {
    const current = page.locator('.page-current');
    let release = () => {};
    const gate = new Promise<void>(resolve => release = resolve);
    await page.route('**/api/v1/finance/forecast/projection.json*', async route => {
        await gate;
        await route.continue();
    });

    await signUp(page);
    await onboard(page, 'Banco de teste', '1000');
    await openPlanned(page, 'Projeção');

    await expect(current.locator('.projection-skeleton')).toHaveCount(4);
    release();
    await expect(current.locator('.projection-skeleton')).toHaveCount(0);
    await expect(current.locator('.projection-list')).toContainText('Entradas');
});
