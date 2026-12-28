// A month on the phone: salary, spending, a monthly limit, a goal fed from the bank, an installment
// purchase, a purchase on a credit card, then the reports and the net worth. Each stage is checked on the screens it affects.
import type { Page } from '@playwright/test';
import { expect, money, test } from '../fixtures.ts';
import { addMovement, onboard, openPlanned, saveMovement, signUp, typeOnPad } from './app.ts';

const BANK = 'Conta do banco';
const CARD = 'Cartão de teste';

const current = (page: Page) => page.locator('.page-current');
const popup = (page: Page) => page.locator('.popup.modal-in');
// A labelled row of a popup form, whatever kind of control it holds.
const field = (page: Page, label: string) => popup(page).locator('li').filter({ hasText: label }).locator('input, select').first();

async function arrive(page: Page, title: string): Promise<void> {
    await expect(current(page).locator('.navbar .title, .navbar .destination-title').first()).toContainText(title);
}

// Screens of a tab show the title of their section.
const TITLES: Record<string, string> = {
    'Parcelas': 'Contas a pagar',
    'Metas e caixinhas': 'Guardar',
    'Patrimônio': 'Bancos e cartões'
};

async function goHome(page: Page): Promise<void> {
    await page.goto('/mobile');
    await expect(current(page)).toContainText('Saldo das contas');
}

async function plan(page: Page, name: string): Promise<void> {
    await goHome(page);
    await openPlanned(page, name);
    await arrive(page, TITLES[name] ?? name);
}

async function expectBankBalance(page: Page, value: string): Promise<void> {
    await goHome(page);
    await expect(current(page).locator('.home-account-row').filter({ hasText: BANK })).toContainText(money(value));
}

async function save(page: Page): Promise<void> {
    await popup(page).getByRole('link', { name: 'Salvar' }).click();
    await expect(popup(page)).toHaveCount(0);
}

test('a month on the phone: salary, spending, limit, goal, installments, card and reports', async ({ page }) => {
    test.setTimeout(240_000);

    await test.step('signs up and does the first run', async () => {
        await signUp(page);
        await onboard(page, BANK, '1000');
    });

    await test.step('receives the salary and buys groceries', async () => {
        await addMovement(page, 'Entrada', '3000', 'Salário de teste');
        await addMovement(page, 'Saída', '200', 'Mercado de teste');
        await expectBankBalance(page, '3.800,00');
    });

    await test.step('sets a limit that already counts the groceries', async () => {
        await plan(page, 'Limites');
        await page.getByRole('link', { name: 'Novo limite' }).click();
        await field(page, 'Categoria').selectOption({ label: 'Alimentação' });
        await field(page, 'Limite por mês').fill('600');
        await save(page);
        await expect(current(page)).toContainText(money('400,00'));
    });

    await test.step('creates a goal and puts money in it', async () => {
        await plan(page, 'Metas e caixinhas');
        await current(page).getByRole('button', { name: 'Novo' }).click();
        await page.locator('.actions-modal.modal-in').getByText('Nova meta').click();
        await field(page, 'Nome da meta').fill('Viagem de teste');
        await field(page, 'Valor da meta').fill('2000');
        await page.locator('.popup.modal-in').getByText('Decidir depois').click();
        await save(page);

        await current(page).getByRole('button', { name: 'Primeiro depósito' }).click();
        await field(page, 'Valor').fill('400');
        await field(page, 'Onde o dinheiro fica?').selectOption({ label: BANK });
        await save(page);
        await expect(current(page).locator('.save-card').filter({ hasText: 'Viagem de teste' })).toContainText(money('400,00'));
    });

    await test.step('buys a fridge in installments', async () => {
        await plan(page, 'Parcelas');
        await page.getByRole('link', { name: 'Nova compra parcelada' }).click();
        await field(page, 'O que você comprou?').fill('Geladeira de teste');
        await field(page, 'Valor total').fill('1200');
        await field(page, 'Cartão ou conta').selectOption({ label: BANK });
        await popup(page).locator('li').filter({ hasText: 'Categoria' }).getByText('Nenhum').click();
        const picker = page.locator('.sheet-modal.modal-in, .popover.modal-in').last();
        await picker.getByText('Moradia', { exact: true }).click();
        await picker.getByText('Manutenção', { exact: true }).click();
        await expect(picker).toBeHidden();
        await save(page);
        await expect(current(page)).toContainText('Geladeira de teste');
        await expect(current(page)).toContainText(money('1.200,00'));
    });

    await test.step('adds a credit card', async () => {
        await goHome(page);
        await openPlanned(page, 'Bancos e cartões');
        await page.getByRole('link', { name: 'Adicionar', exact: true }).click();
        await current(page).getByText('Categoria da Conta').click();
        await page.locator('.sheet-modal.modal-in').getByText('Cartão de Crédito', { exact: true }).click();
        await current(page).getByPlaceholder('Nome da sua conta').fill(CARD);
        await current(page).locator('.navbar a').filter({ hasText: 'checkmark_alt' }).click();
        await expect(page).not.toHaveURL(/account\/add/);
    });

    await test.step('sets the closing and due days of the card', async () => {
        await goHome(page);
        await plan(page, 'Contas a pagar');
        await current(page).locator('li').filter({ hasText: 'Definir vencimento' }).locator('a.item-link').click();
        await popup(page).locator('input').nth(0).fill('28');
        await popup(page).locator('input').nth(1).fill('10');
        await popup(page).getByRole('link', { name: 'Salvar' }).click();
        await expect(popup(page)).toBeHidden();
        await expect(current(page)).not.toContainText('Definir vencimento');
    });

    await test.step('buys on the card: the limit counts it, the bank does not', async () => {
        await goHome(page);
        await page.locator('.page-current').getByRole('link', { name: 'Nova movimentação' }).click();
        const form = page.locator('.page-current');
        await typeOnPad(page, '300');
        await form.locator('.quick-entry-category').filter({ hasText: 'Mercado' }).first().click();
        // The limit of the month is shown before saving.
        await expect(form.locator('.quick-entry-effect')).toContainText(/Sobram R\$\s100,00 em Alimentação/);
        // The account is a labeled field, and every account is one tap away.
        const account = form.locator('.quick-entry-field');
        await expect(account).toContainText(`Saiu de${BANK}`);
        await account.click();
        const picker = page.locator('.account-picker.modal-in');
        await picker.locator('li').filter({ hasText: CARD }).click();
        await expect(picker).toBeHidden();
        // A card expense does not leave the bank, so the field stops saying so.
        await expect(account).toContainText(`No cartão${CARD}`);
        await form.getByRole('textbox', { name: /descrição/i }).fill('Jantar de teste');
        await saveMovement(page);
        await expectBankBalance(page, '3.800,00');

        await plan(page, 'Limites');
        await expect(current(page)).toContainText(money('100,00'));
    });

    await test.step('the month adds up in the reports and the net worth', async () => {
        await plan(page, 'Relatórios');
        await expect(current(page)).toContainText(money('500,00'));
        await plan(page, 'Patrimônio');
        await expect(current(page)).toContainText(money('3.500,00'));
    });
});
