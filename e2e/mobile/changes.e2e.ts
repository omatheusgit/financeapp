// Fixing what was typed wrong on the phone: swipe or tap the row, then check the balance.
import type { Page } from '@playwright/test';
import { expect, money, test } from '../fixtures.ts';
import { addExpense, onboard, openPlanned, saveMovement, signUp, swipeLeft, typeOnPad } from './app.ts';

const current = (page: Page) => page.locator('.page-current');

test.beforeEach(async ({ page }) => {
    await signUp(page);
    await onboard(page, 'Conta do banco', '1000');
});

async function goHome(page: Page): Promise<void> {
    await current(page).getByRole('link', { name: 'Início', exact: true }).click();
    await expect(current(page).getByText('Saldo das contas')).toBeVisible();
}

async function expectBalance(page: Page, value: string): Promise<void> {
    await expect(current(page).locator('.home-account-row').filter({ hasText: 'Conta do banco' })).toContainText(money(value));
}

// The expense row in the list, swiped open.
async function swipeExpense(page: Page) {
    await addExpense(page, '40', 'Mercado de teste');
    await page.locator('.page-current').getByRole('link', { name: 'Movimentações' }).click();
    await expect(current(page).locator('.navbar .destination-title')).toContainText('Movimentações');
    const row = current(page).locator('li.swipeout').filter({ hasText: 'Mercado de teste' });
    await swipeLeft(page, row);
    // Framework7 ignores a tap that lands while the row is still sliding.
    await page.waitForTimeout(600);
    return row;
}

test('swiping an expense and editing its amount corrects the balance', async ({ page }) => {
    const row = await swipeExpense(page);
    await row.locator('.swipeout-actions-right a').filter({ hasText: 'Editar' }).tap();
    await expect(page).toHaveURL(/transaction\/edit/);
    await current(page).getByRole('link', { name: /Valor da Saída/ }).click();
    const pad = current(page).locator('.amount-pad');

    // The pad starts on the old amount.
    for (let i = 0; i < 2; i++) {
        await pad.getByRole('button', { name: 'Excluir' }).click();
    }

    await typeOnPad(page, '90');
    await saveMovement(page);

    await expect(row).toContainText(money('90,00'));
    await goHome(page);
    await expectBalance(page, '910,00');
});

test('an expense opened by tapping it can be edited', async ({ page }) => {
    await addExpense(page, '40', 'Mercado de teste');
    await current(page).getByRole('link', { name: 'Movimentações' }).click();
    await expect(current(page).locator('.navbar .destination-title')).toContainText('Movimentações');
    await current(page).locator('li.swipeout').filter({ hasText: 'Mercado de teste' }).locator('a.item-link').click();
    await expect(current(page).getByText('Detalhes da Movimentação')).toBeVisible();
    await current(page).locator('.navbar').getByRole('link', { name: 'Editar' }).click();
    await expect(page).toHaveURL(/transaction\/edit/);
});

test('swiping an expense away gives the money back', async ({ page }) => {
    const row = await swipeExpense(page);
    await row.locator('.swipeout-actions-right a.color-red').tap();
    await page.locator('.actions-modal.modal-in').getByText('Excluir', { exact: true }).click();
    await expect(row).toHaveCount(0);
    await goHome(page);
    await expectBalance(page, '1.000,00');
});

test('an installment purchase can be corrected and deleted', async ({ page }) => {
    await openPlanned(page, 'Parcelas');
    await expect(current(page).locator('.navbar .title').first()).toContainText('Contas a pagar');
    await current(page).getByRole('link', { name: 'Nova compra parcelada' }).click();

    const form = page.locator('.popup.modal-in');
    await form.getByRole('textbox', { name: /O que você comprou|Geladeira/ }).fill('Geladeira de teste');
    const total = form.locator('input[inputmode=decimal]');
    await total.fill('1200');
    await form.locator('select').first().selectOption({ label: 'Conta do banco' });
    await form.locator('a').filter({ hasText: 'Categoria' }).click();
    const picker = page.locator('.sheet-modal.modal-in');
    await picker.getByText('Moradia', { exact: true }).click();
    await picker.getByText('Manutenção', { exact: true }).click();
    await expect(picker).toBeHidden();
    await form.locator('.navbar a').filter({ hasText: 'Salvar' }).click();
    await expect(form).toBeHidden();
    await expect(current(page)).toContainText(/Falta:\s*R\$\s1\.200,00/);

    const plan = current(page).locator('li.finance-progress-item').filter({ hasText: 'Geladeira de teste' });
    const actions = page.locator('.actions-modal.modal-in');
    await plan.locator('a.item-link').click();
    await actions.getByText('Editar', { exact: true }).click();
    await total.fill('600');
    await form.locator('.navbar a').filter({ hasText: 'Salvar' }).click();
    await expect(form).toBeHidden();
    await expect(current(page)).toContainText(/Falta:\s*R\$\s600,00/);

    await plan.locator('a.item-link').click();
    await actions.getByText('Excluir', { exact: true }).click();
    await page.locator('.dialog.modal-in').getByText(/^(OK|Excluir|Confirmar)$/).click();
    await expect(current(page)).toContainText('Nenhuma compra parcelada ainda');
});

test('an ongoing installment purchase is registered by the value of one installment', async ({ page }) => {
    await openPlanned(page, 'Parcelas');
    await current(page).getByRole('link', { name: 'Nova compra parcelada' }).click();

    const form = page.locator('.popup.modal-in');
    await form.getByRole('textbox', { name: /O que você comprou|Geladeira/ }).fill('Sofá de teste');
    await form.getByText('Sei a parcela', { exact: true }).click();
    await form.locator('input[inputmode=decimal]').fill('200');
    await form.locator('input[min="1"][max="12"]').fill('6');
    await form.locator('select').first().selectOption({ label: 'Conta do banco' });
    await form.locator('a').filter({ hasText: 'Categoria' }).click();
    const picker = page.locator('.sheet-modal.modal-in');
    await picker.getByText('Moradia', { exact: true }).click();
    await picker.getByText('Manutenção', { exact: true }).click();
    await expect(picker).toBeHidden();
    await expect(form).toContainText(/Faltam 7 de 12 parcelas de R\$\s200,00/);
    await form.locator('.navbar a').filter({ hasText: 'Salvar' }).click();
    await expect(form).toBeHidden();

    await expect(current(page)).toContainText(/Próxima parcela:\s*6\/12 · R\$\s200,00/);
    await expect(current(page)).toContainText(/Falta:\s*R\$\s1\.400,00/);
});

test('a fixed bill is created, paid from an account and listed on the phone', async ({ page }) => {
    const main = page.locator('.page-current');
    await openPlanned(page, 'Contas a pagar');
    await expect(main).toContainText('Nenhuma conta fixa neste mês');
    await page.getByRole('link', { name: 'Nova conta fixa' }).click();
    const form = page.locator('.popup.modal-in');
    await form.locator('input[type=text]').nth(0).fill('Internet');
    await form.locator('input[type=text]').nth(1).fill('100');
    await form.getByRole('link', { name: 'Salvar' }).click();
    await expect(form).toBeHidden();
    await expect(main).toContainText('Todas as contas fixas');

    await main.getByRole('button', { name: 'Pagar Internet' }).click();
    const payment = page.locator('.popup.modal-in');
    await payment.locator('select').nth(1).selectOption({ label: 'Internet' });
    await payment.getByRole('link', { name: 'Salvar' }).click();
    await expect(payment).toBeHidden();
    await expect(main).toContainText('Pagas');
    await expect(main.getByRole('button', { name: 'Pagar Internet' })).toHaveCount(0);
});
