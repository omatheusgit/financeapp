import { expect, money, test } from '../fixtures.ts';
import { onboard, saveMovement, signUp, typeOnPad } from './app.ts';

test('phone: the entry screen rises as a sheet, takes typing at once and fades what a new type changes', async ({ page }) => {
    const current = page.locator('.page-current');
    const view = page.locator('#main-view');

    await signUp(page);
    await onboard(page, 'Banco de teste', '1000');

    await current.getByRole('link', { name: 'Nova movimentação' }).tap();
    await expect(view).toHaveClass(/router-transition-ebk-sheet-forward/);
    await expect(current.locator('.quick-entry')).toBeVisible();
    await expect(view).not.toHaveClass(/router-transition-ebk-sheet/);
    await expect(current.locator('.quick-entry-swapped')).toHaveCount(0);

    await current.locator('.quick-entry-type').getByText('Entrada', { exact: true }).tap();
    await expect(current.locator('.quick-entry-categories')).toHaveClass(/quick-entry-swapped/);

    await typeOnPad(page, '25');
    await current.locator('.quick-entry-category').filter({ hasText: 'Salário' }).first().tap();
    await saveMovement(page);
    await expect(view).not.toHaveClass(/router-transition-ebk-sheet/);
    await expect(current).toContainText(money('1.025,00'));
});
