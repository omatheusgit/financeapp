import { expect, test } from '../fixtures.ts';
import { onboard, openPlanned, signUp } from './app.ts';

test('phone: the subscriptions hold their place while they load', async ({ page }) => {
    const current = page.locator('.page-current');
    let release = () => {};
    const gate = new Promise<void>(resolve => release = resolve);
    await page.route('**/api/v1/finance/recurring/detect.json*', async route => {
        await gate;
        await route.continue();
    });

    await signUp(page);
    await onboard(page, 'Banco de teste', '1000');
    await openPlanned(page, 'Assinaturas');

    await expect(current.locator('.subscriptions-skeleton')).toHaveCount(3);
    release();
    await expect(current.locator('.subscriptions-skeleton')).toHaveCount(0);
    await expect(current.locator('.subscriptions-list')).toContainText('Nenhum gasto recorrente');
});
