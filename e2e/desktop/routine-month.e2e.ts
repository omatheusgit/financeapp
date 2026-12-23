// One person's month, start to finish. Each stage builds on the one before and is checked on the
// other screens, so a break anywhere in the chain stops the routine at that step.
import type { Page } from '@playwright/test';
import { expect, money, test } from '../fixtures.ts';
import { addMovement, onboard, open, select, selectAccount, selectCategory, signUp, typeAmount } from './app.ts';

const BANK = 'Conta do banco';
const CARD = 'Cartão de teste';
const BOX = 'Reserva de teste';

const main = (page: Page) => page.locator('main');
const bankOnHome = (page: Page) => page.getByRole('link', { name: new RegExp(BANK) });

async function expectBankBalance(page: Page, value: string): Promise<void> {
    await open(page, '');
    await expect(bankOnHome(page)).toContainText(money(value));
}

async function transfer(page: Page, amount: string, to: string, kind: string): Promise<void> {
    await open(page, '');
    await page.getByRole('button', { name: 'Adicionar gasto' }).click();
    const form = page.getByRole('dialog');
    await form.getByRole('tab', { name: 'Transferência' }).click();
    await typeAmount(form.getByRole('textbox', { name: 'Valor da Transferência de Saída' }), amount);
    // The form starts on the last account used, so the origin has to be chosen too.
    await selectAccount(page, form, BANK, 'Conta de Origem', 'Conta Corrente');
    await selectAccount(page, form, to, 'Conta de Destino', kind);
    await form.getByRole('button', { name: 'Adicionar', exact: true }).click();
    await expect(form).toBeHidden();
}

// Opens the bills screen on the month that holds the card statement with this total.
async function openStatement(page: Page, total: string): Promise<void> {
    await open(page, 'finance/bills');
    await expect(main(page).getByText('Faturas dos cartões', { exact: true })).toBeVisible();

    await expect(async () => {
        if (!(await main(page).getByText(money(total)).count())) {
            await main(page).getByRole('button', { name: 'Próximo mês' }).click();
        }

        await expect(main(page).getByText(money(total)).first()).toBeVisible({ timeout: 2000 });
    }).toPass({ timeout: 20_000 });
}

test('a month of use: salary, spending, card, bills, savings and goal', async ({ page }) => {
    test.setTimeout(240_000);

    await test.step('signs up and does the first run', async () => {
        await signUp(page);
        await onboard(page, {
            accountName: BANK,
            openingBalance: '1000',
            limit: { category: 'Alimentação', amount: '600' },
            goal: { name: 'Viagem de teste', amount: '2000' }
        });
        await expectBankBalance(page, '1.000,00');
    });

    await test.step('receives the salary', async () => {
        await addMovement(page, { type: 'Entrada', amount: '3000', description: 'Salário de teste' });
        await expectBankBalance(page, '4.000,00');
    });

    await test.step('buys groceries, and the limit follows', async () => {
        await addMovement(page, { type: 'Saída', amount: '200', description: 'Mercado de teste' });
        await expectBankBalance(page, '3.800,00');
        await open(page, 'finance/limits');
        await expect(main(page)).toContainText(money('400,00'));
    });

    await test.step('adds a credit card and its statement days', async () => {
        await open(page, 'account/list');
        await page.getByRole('button', { name: 'Nova conta', exact: true }).click();
        const form = page.getByRole('dialog');
        await form.getByRole('textbox', { name: 'Nome da Conta' }).fill(CARD);
        await select(page, form, 'Categoria da Conta', 'Cartão de Crédito');
        await form.getByRole('button', { name: 'Adicionar' }).click();
        await expect(form).toBeHidden();

        await open(page, 'finance/bills');
        await page.getByRole('button', { name: 'Definir dias' }).click();
        const days = page.getByRole('dialog');
        await days.getByRole('spinbutton', { name: 'Dia do fechamento' }).fill('28');
        await days.getByRole('spinbutton', { name: 'Dia do vencimento' }).fill('10');
        await days.getByRole('button', { name: 'Salvar' }).click();
        await expect(days).toBeHidden();
    });

    await test.step('buys on the card: the limit counts it, the bank does not', async () => {
        await addMovement(page, { type: 'Saída', amount: '300', description: 'Jantar de teste', account: CARD });
        await expectBankBalance(page, '3.800,00');
        await open(page, 'finance/limits');
        await expect(main(page)).toContainText(money('100,00'));
        await openStatement(page, '300,00');
    });

    await test.step('buys a fridge in installments', async () => {
        await open(page, 'finance/installments');
        await page.getByRole('button', { name: 'Nova compra parcelada' }).click();
        const form = page.getByRole('dialog');
        await form.getByRole('textbox', { name: 'O que você comprou?' }).fill('Geladeira de teste');
        await typeAmount(form.getByRole('textbox', { name: 'Valor total' }), '1200');
        await select(page, form, 'Cartão ou conta', CARD);
        await selectCategory(page, form, 'Categoria', 'Moradia', 'Manutenção');
        await form.getByRole('button', { name: 'Salvar' }).click();
        await expect(form).toBeHidden();
        await expect(main(page)).toContainText(/Ainda faltam R\$\s1\.200,00/);
    });

    await test.step('pays the card statement from the bills screen', async () => {
        await openStatement(page, '300,00');
        await main(page).getByRole('checkbox', { name: /Pago/ }).first().click();
        const form = page.getByRole('dialog');
        await select(page, form, 'Pagar com a conta', BANK);
        await form.getByRole('button', { name: 'Marcar como paga' }).click();
        await expect(form).toBeHidden();
        await expect(main(page).getByRole('checkbox', { name: /Pago/ }).first()).toBeChecked();
        // The payment also writes the transfer, so the bank balance drops by itself.
        await expectBankBalance(page, '3.500,00');
    });

    await test.step('registers the rent as a fixed bill and pays it', async () => {
        // The statement check left the screen on next month; coming from home shows this month.
        // The statement check left the screen on next month; coming from home shows this month.
        await open(page, '');
        await expect(bankOnHome(page)).toBeVisible();
        await open(page, 'finance/bills');
        await page.getByRole('button', { name: 'Nova conta fixa' }).click();
        const form = page.getByRole('dialog');
        await form.getByRole('textbox', { name: 'Nome' }).fill('Aluguel de teste');
        await typeAmount(form.getByRole('textbox', { name: 'Valor previsto' }), '900');
        await form.getByRole('spinbutton', { name: 'Dia do vencimento' }).fill('28');
        await form.getByRole('button', { name: 'Salvar' }).click();
        await expect(form).toBeHidden();
        await expect(main(page)).toContainText('Aluguel de teste');

        await open(page, '');
        await expect(main(page)).toContainText(/Contas até o fim do mês\s*R\$\s900,00/);
        await open(page, 'finance/bills');
        const paid = main(page).getByRole('checkbox', { name: /Pago/ }).last();
        await paid.click();
        const payment = page.getByRole('dialog');
        await selectCategory(page, payment, 'Categoria', 'Moradia', 'Aluguel');
        await payment.getByRole('button', { name: 'Marcar como paga' }).click();
        await expect(payment).toBeHidden();
        await expect(paid).toBeChecked();
        await open(page, '');
        await expect(main(page)).toContainText(/Contas até o fim do mês\s*R\$\s0,00/);
        // Paying also adds the expense, so the bank balance drops.
        await expectBankBalance(page, '2.600,00');
    });

    await test.step('creates a savings box and moves money into it', async () => {
        await open(page, 'account/list');
        await page.getByRole('button', { name: 'Nova conta', exact: true }).click();
        const account = page.getByRole('dialog');
        await account.getByRole('textbox', { name: 'Nome da Conta' }).fill(BOX);
        await account.getByRole('button', { name: 'Adicionar' }).click();
        await expect(account).toBeHidden();

        await open(page, 'finance/savings');
        await page.getByRole('button', { name: 'Nova caixinha' }).click();
        const form = page.getByRole('dialog');
        await select(page, form, 'Conta', BOX);
        await form.getByRole('button', { name: 'Salvar' }).click();
        await expect(form).toBeHidden();

        await transfer(page, '500', BOX, 'Conta Corrente');
        await expectBankBalance(page, '2.100,00');
        await open(page, 'finance/savings');
        await expect(main(page)).toContainText(/Guardado\s*R\$\s500,00/);
    });

    await test.step('puts money aside for the goal', async () => {
        await open(page, 'finance/goals');
        await page.getByRole('button', { name: 'Guardar dinheiro' }).click();
        const form = page.getByRole('dialog');
        await typeAmount(form.getByRole('textbox', { name: 'Valor' }), '400');
        await select(page, form, 'Onde está o dinheiro?', BANK);
        await form.getByRole('button', { name: 'Salvar' }).click();
        await expect(form).toBeHidden();
        await expect(main(page)).toContainText(/Falta\s*R\$\s1\.600,00/);
    });

    await test.step('the month adds up in the reports and the net worth', async () => {
        await open(page, 'finance/reports');
        // 200 + 300 + 900 of rent; transfers, the goal and installments not yet due are not spending.
        await expect(page.getByRole('row', { name: /^Saídas/ })).toContainText(money('1.400,00'));
        await expect(page.getByRole('row', { name: /^Entradas/ })).toContainText(money('3.000,00'));
        await open(page, 'finance/net-worth');
        // 1000 + 3000 - 1400, whatever account the money sits in.
        await expect(main(page)).toContainText(/Patrimônio\s*R\$\s2\.600,00/);
        await open(page, 'statistics/transaction');
        await expect(main(page)).toContainText(/Saída Total\s*R\$\s1\.400,00/);
    });
});
