import { expect, test } from '../fixtures.ts';
import { onboard, open, signUp } from './app.ts';

test('another page of the settings menu arrives like a screen', async ({ page }) => {
    await signUp(page);
    await onboard(page, { accountName: 'Conta do banco', openingBalance: '1000' });
    await open(page, 'settings/user/basic');
    await expect(page.locator('html[data-ebk-nav="settled"]')).toBeAttached();

    await page.getByRole('link', { name: 'Categorias de Movimentação' }).click();
    await expect(page.locator('html[data-ebk-nav="enter"]')).toBeAttached();
});
