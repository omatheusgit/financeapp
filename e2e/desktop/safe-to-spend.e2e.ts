import { money, test, expect } from '../fixtures.ts';
import { onboard, open, signUp, typeAmount } from './app.ts';

test('the amount to save every month is taken from what is left', async ({ page }) => {
    await signUp(page);
    await onboard(page, { accountName: 'Conta do banco', openingBalance: '1000' });
    await open(page, '');

    const block = page.locator('.overview-dashboard .safe-to-spend-widget');
    await expect(block.getByRole('link', { name: 'Cadastrar salário' })).toBeVisible();
    await block.getByRole('button', { name: 'Mudar quanto guardar por mês' }).click();

    const dialog = page.getByRole('dialog');
    await typeAmount(dialog.getByRole('textbox', { name: 'Guardar por mês' }), '200');
    await dialog.getByRole('button', { name: 'Salvar' }).click();

    await expect(dialog).toBeHidden();
    await expect(block).toContainText(money('800,00'));
    await page.reload();
    await expect(block).toContainText(money('800,00'));
});
