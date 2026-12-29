import { money, test, expect } from '../fixtures.ts';
import { onboard, open, select, signUp, typeAmount } from './app.ts';

test('a meal voucher stays out of what is left and of the net worth', async ({ page }) => {
    await signUp(page);
    await onboard(page, { accountName: 'Conta do banco', openingBalance: '1000' });

    await open(page, 'account/list');
    await page.getByRole('button', { name: 'Nova conta', exact: true }).click();
    const form = page.getByRole('dialog');
    await form.getByRole('textbox', { name: 'Nome da conta' }).fill('Meu vale');
    await select(page, form, 'Categoria da Conta', 'Vale-refeição/alimentação');
    await expect(form.getByText('Esse saldo só compra comida')).toBeVisible();
    await typeAmount(form.getByRole('textbox', { name: 'Saldo da Conta' }), '600');
    await page.screenshot({ path: 'test-results/shots/desktop-form.png' });
    await form.getByRole('button', { name: 'Adicionar' }).click();
    await expect(form).toBeHidden();
    await expect(page.getByText(money('600,00')).first()).toBeVisible();
    await page.screenshot({ path: 'test-results/shots/desktop-accounts.png' });

    await open(page, '');
    await expect(page.locator('.overview-dashboard .safe-to-spend-widget')).toContainText(money('1.000,00'));
    await expect(page.locator('.overview-dashboard').getByText('VR/VA').first()).toBeVisible();
    await page.screenshot({ path: 'test-results/shots/desktop-home.png' });

    await open(page, 'finance/net-worth');
    await expect(page.getByText(money('1.000,00')).first()).toBeVisible();
    await expect(page.getByText(money('1.600,00'))).toHaveCount(0);
    await page.screenshot({ path: 'test-results/shots/desktop-networth.png' });
});
