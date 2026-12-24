// "How much is in the account today": the opening balance follows, the entries stay.
import { expect, money, test } from '../fixtures.ts';
import { addExpense, onboard, openPlanned, signUp } from './app.ts';

test('informs the balance of today from the accounts screen', async ({ page }) => {
    await signUp(page);
    await onboard(page, 'Conta do banco', '1000');
    await addExpense(page, '40', 'Mercado de teste');

    await openPlanned(page, 'Bancos e cartões');
    await page.getByRole('link', { name: 'Informar saldo de hoje' }).click();
    const screen = page.locator('.page-current');
    await expect(screen).toContainText(money('960,00'));
    await screen.locator('input[inputmode=decimal]').fill('1.500,00');
    await screen.getByRole('link', { name: 'Salvar' }).or(screen.getByRole('button', { name: 'Salvar' })).click();

    await expect(page.locator('.page-current .account-list')).toContainText(money('1.500,00'));
});
