import { expect, test } from '../fixtures.ts';
import { onboard, signUp } from './app.ts';

test('phone: the screen comes in once, the bar slides it and the theme changes without reloading', async ({ page }) => {
    const current = page.locator('.page-current');
    const bar = (name: string) => current.locator('.main-tabbar').getByRole('link', { name, exact: true }).tap();

    await signUp(page);
    await onboard(page, 'Banco de teste', '1000');

    await bar('Menu');
    await expect(current).toHaveAttribute('data-ebk-slide', 'forward');
    await expect(current).toHaveAttribute('data-ebk-entered', '');
    await expect(current).not.toHaveAttribute('data-ebk-slide');

    await current.locator('a[href="/settings/app"]').tap();
    await current.locator('.menu-list .item-title').filter({ hasText: /^Tema/ }).tap();
    await page.evaluate(() => document.body.setAttribute('data-same-document', ''));
    await page.getByText('Escuro', { exact: true }).last().tap();
    await expect(page.locator('html')).toHaveClass(/(^| )dark( |$)/);
    await expect(page.locator('body')).toHaveAttribute('data-same-document', '');
});
