// "How much is in the account today": the opening balance follows, the entries stay.
import { expect, money, test } from '../fixtures.ts';
import { addMovement, onboard, open, signUp } from './app.ts';

test('informs the balance of today on the accounts page', async ({ page }) => {
    await signUp(page);
    await onboard(page, { accountName: 'Conta do banco', openingBalance: '1000' });
    await addMovement(page, { type: 'Saída', amount: '40', description: 'Mercado de teste' });

    await open(page, 'account/list');
    await page.getByRole('button', { name: 'Informar saldo de hoje' }).click();
    const dialog = page.getByRole('dialog');
    await expect(dialog).toContainText(money('960,00'));
    await dialog.getByRole('textbox', { name: 'Hoje você tem' }).fill('1.500,00');
    await dialog.getByRole('button', { name: 'Salvar' }).click();
    await expect(dialog).toBeHidden();

    await expect(page.locator('main')).toContainText(money('1.500,00'));
    await open(page, 'transaction/list');
    await expect(page.locator('main')).toContainText('Mercado de teste');
});
