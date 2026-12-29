import { expect, money, test } from '../fixtures.ts';
import { onboard, openPlanned, signUp } from './app.ts';

test('phone: inform only the statement total of a card', async ({ page }) => {
    const current = page.locator('.page-current');

    await test.step('first use and a card', async () => {
        await signUp(page);
        await onboard(page, 'Banco de teste', '5000');
        await openPlanned(page, 'Bancos e cartões');
        await page.getByRole('link', { name: 'Adicionar', exact: true }).click();
        await current.getByText('Categoria da Conta').click();
        await page.locator('.sheet-modal.modal-in').getByText('Cartão de Crédito', { exact: true }).click();
        await current.getByPlaceholder('Nome da sua conta').fill('Cartão de teste');
        // only the closing day: the days are completed later, in the bills
        await current.locator('li').filter({ hasText: 'Dia do fechamento' }).locator('input').fill('25');
        await current.locator('.navbar a').filter({ hasText: 'checkmark_alt' }).click();
        await expect(page).not.toHaveURL(/account\/add/);
    });

    await test.step('set the card days where the bills are, then inform the total', async () => {
        await page.goto('/mobile');
        await openPlanned(page, 'Contas a pagar');
        await current.locator('li').filter({ hasText: 'Definir vencimento' }).locator('a.item-link').click();
        const days = page.locator('.popup.modal-in');
        await expect(days.locator('input').nth(0)).toHaveValue('25');
        await days.locator('input').nth(1).fill('5');
        await days.getByRole('link', { name: 'Salvar' }).click();
        await expect(days).toBeHidden();

        await current.locator('.bills-rows li').filter({ hasText: 'Cartão de teste' }).locator('a.item-link').click();
        await page.locator('.actions-modal.modal-in').getByText('Informar total').click();
        const form = page.locator('.popup.modal-in');
        await form.locator('input').fill('987,65');
        await page.screenshot({ path: 'test-results/card-total-phone-form.png' });
        await form.getByText('Salvar').click();
        await expect(form).toBeHidden();
        await expect(current.getByText(money('987,65')).first()).toBeVisible();
        await page.screenshot({ path: 'test-results/card-total-phone.png' });
    });

    await test.step('the same total in the screen of every card', async () => {
        await current.getByText('Total de todos os cartões').click();
        const form = page.locator('.popup.modal-in');
        await expect(form.locator('input')).toHaveValue('987,65');
        await form.locator('input').fill('1000,00');
        await page.waitForTimeout(600); // the popup finishes opening
        await page.screenshot({ path: 'test-results/card-totals-phone.png' });
        await form.getByText('Salvar').click();
        await expect(form).toBeHidden();
        await expect(current.getByText(money('1.000,00')).first()).toBeVisible();
    });

    await test.step('a new installment purchase starts on the card due day', async () => {
        await page.goto('/mobile');
        await openPlanned(page, 'Parcelas');
        await current.locator('.navbar a').filter({ hasText: 'plus' }).click();
        const form = page.locator('.popup.modal-in');
        await form.locator('li').filter({ hasText: 'Cartão ou conta' }).locator('select').selectOption({ label: 'Cartão de teste' });
        await expect(form.locator('li').filter({ hasText: 'Dia do vencimento' }).locator('input')).toHaveValue('5');
    });
});
