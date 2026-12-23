// Fixing what was typed wrong: balances must follow edits, deletions and transfers.
import { expect, money, test } from '../fixtures.ts';
import { addMovement, onboard, open, selectAccount, signUp, typeAmount } from './app.ts';
import type { Page } from '@playwright/test';

test.beforeEach(async ({ page }) => {
    await signUp(page);
    await onboard(page, { accountName: 'Conta do banco', openingBalance: '1000' });
});

const bank = (page: Page) => page.getByRole('link', { name: /Conta do banco/ });

async function openMovement(page: Page, description: string): Promise<void> {
    await open(page, 'transaction/list?pageType=0&dateType=7');
    await page.getByRole('row').filter({ hasText: description }).click();
    await expect(page.getByRole('dialog').getByText('Detalhes da Movimentação')).toBeVisible();
}

test('editing the amount of an expense corrects the balance', async ({ page }) => {
    await addMovement(page, { type: 'Saída', amount: '40', description: 'Mercado de teste' });
    await openMovement(page, 'Mercado de teste');
    const form = page.getByRole('dialog');
    await form.getByRole('button', { name: 'Editar' }).click();
    await typeAmount(form.getByRole('textbox', { name: 'Valor da Saída' }), '90');
    await form.getByRole('button', { name: 'Salvar', exact: true }).click();
    await expect(form).toBeHidden();

    await expect(page.getByRole('row').filter({ hasText: 'Mercado de teste' })).toContainText(money('90,00'));
    await open(page, '');
    await expect(bank(page)).toContainText(money('910,00'));
});

test('deleting an expense gives the money back', async ({ page }) => {
    await addMovement(page, { type: 'Saída', amount: '40', description: 'Mercado de teste' });
    await openMovement(page, 'Mercado de teste');
    await page.getByRole('dialog').getByRole('button', { name: 'Excluir' }).click();
    await page.getByRole('dialog').last().getByRole('button', { name: /^(OK|Excluir|Confirmar)$/ }).click();

    await expect(page.getByRole('row').filter({ hasText: 'Mercado de teste' })).toHaveCount(0);
    await open(page, '');
    await expect(bank(page)).toContainText(money('1.000,00'));
});

test('a transfer moves money between accounts without counting as spending', async ({ page }) => {
    await open(page, 'account/list');
    await page.getByRole('button', { name: 'Nova conta', exact: true }).click();
    const account = page.getByRole('dialog');
    await account.getByRole('textbox', { name: 'Nome da Conta' }).fill('Carteira');
    await account.getByRole('button', { name: 'Adicionar' }).click();
    await expect(account).toBeHidden();

    await open(page, '');
    await page.getByRole('button', { name: 'Adicionar gasto' }).click();
    const form = page.getByRole('dialog');
    await form.getByRole('tab', { name: 'Transferência' }).click();
    await typeAmount(form.getByRole('textbox', { name: 'Valor da Transferência de Saída' }), '150');
    await selectAccount(page, form, 'Carteira', 'Conta de Destino');
    await form.getByRole('button', { name: 'Adicionar', exact: true }).click();
    await expect(form).toBeHidden();

    await expect(bank(page)).toContainText(money('850,00'));
    await expect(page.getByRole('link', { name: /Carteira/ })).toContainText(money('150,00'));
    await open(page, 'finance/reports');
    await expect(page.getByRole('row', { name: /^Saídas/ })).toContainText(money('0,00'));
});
