// Fixing what was typed wrong on the phone: swipe or tap the row, then check the balance.
import type { Page } from '@playwright/test';
import { expect, money, test } from '../fixtures.ts';
import { addExpense, onboard, signUp, swipeLeft } from './app.ts';

const current = (page: Page) => page.locator('.page-current');

test.beforeEach(async ({ page }) => {
    await signUp(page);
    await onboard(page, 'Conta do banco', '1000');
});

async function goHome(page: Page): Promise<void> {
    await current(page).locator('.navbar a.back').click();
    await expect(current(page).getByText('Saldo das contas')).toBeVisible();
}

async function expectBalance(page: Page, value: string): Promise<void> {
    await expect(current(page).getByRole('link', { name: /Conta do banco/ })).toContainText(money(value));
}

// The expense row in the list, swiped open.
async function swipeExpense(page: Page) {
    await addExpense(page, '40', 'Mercado de teste');
    await page.getByRole('link', { name: 'Movimentações' }).click();
    await expect(current(page).locator('.navbar .title').first()).toContainText('Movimentações');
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
    const pad = page.locator('.sheet-modal.modal-in');

    // The pad opens with the old amount.
    for (let i = 0; i < 4; i++) {
        await pad.getByRole('link', { name: 'Excluir' }).click();
    }

    for (const key of '90') {
        await pad.getByRole('link', { name: key, exact: true }).click();
    }

    await pad.getByRole('link', { name: 'OK' }).click();
    await expect(pad).toBeHidden();
    await current(page).locator('.navbar a').filter({ hasText: 'checkmark_alt' }).click();
    await expect(page).not.toHaveURL(/transaction\/edit/);

    await expect(row).toContainText(money('90,00'));
    await goHome(page);
    await expectBalance(page, '910,00');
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
    await page.getByRole('link', { name: 'Planejar', exact: true }).click();
    await current(page).getByRole('link', { name: 'Parcelas' }).first().click();
    await expect(current(page).locator('.navbar .title').first()).toContainText('Parcelas');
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

test('a fixed bill is created, paid from an account and listed on the phone', async ({ page }) => {
    const main = page.locator('.page-current');
    await page.getByRole('link', { name: 'Planejar' }).click();
    await main.getByRole('link', { name: /Contas e faturas/ }).click();
    await expect(main).toContainText('Contas fixas');
    await page.getByRole('link', { name: 'Nova conta fixa' }).click();
    const form = page.locator('.popup.modal-in');
    await form.locator('input[type=text]').nth(0).fill('Internet');
    await form.locator('input[type=text]').nth(1).fill('100');
    await form.getByRole('link', { name: 'Salvar' }).click();
    await expect(form).toBeHidden();
    await expect(main).toContainText('Todas as contas fixas');

    await main.locator('.toggle').first().click();
    const payment = page.locator('.popup.modal-in');
    await payment.locator('select').nth(1).selectOption({ label: 'Internet' });
    await payment.getByRole('link', { name: 'Salvar' }).click();
    await expect(payment).toBeHidden();
    await expect(main.locator('.toggle input').first()).toBeChecked();
});
