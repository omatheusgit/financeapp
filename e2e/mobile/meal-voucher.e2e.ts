import { money, test, expect } from '../fixtures.ts';
import { onboard, openPlanned, signUp } from './app.ts';

test('a meal voucher is added on the phone and stays out of what is left', async ({ page }) => {
    await signUp(page);
    await onboard(page, 'Conta do banco', '1000');

    await openPlanned(page, 'Bancos e cartões');
    await page.locator('.page-current a[href="/account/add"]').first().click();
    const form = page.locator('.page-current');
    await form.getByText('Categoria da Conta').first().click();
    await page.locator('.popup.modal-in, .sheet-modal.modal-in').getByText('Vale-refeição/alimentação').click();
    await expect(form.getByText('Esse saldo só compra comida')).toBeVisible();
    await form.getByPlaceholder('Nome da sua conta').fill('Meu vale');
    await page.screenshot({ path: 'test-results/shots/mobile-form.png' });
    await form.locator('.navbar a').filter({ hasText: 'checkmark_alt' }).click();

    await expect(page.locator('.page-current').getByText('Meu vale')).toBeVisible();
    await page.screenshot({ path: 'test-results/shots/mobile-accounts.png' });

    await page.locator('.page-current .navbar a.back').click();
    await page.locator('.page-current .main-tabbar').getByRole('link', { name: 'Início', exact: true }).click();
    await expect(page.locator('.page-current')).toContainText(money('1.000,00'));
    await page.screenshot({ path: 'test-results/shots/mobile-home.png', fullPage: true });
});
