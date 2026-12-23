// One person's month, start to finish. Each stage builds on the one before and is checked on the
// other screens, so a break anywhere in the chain stops the routine at that step.
import type { Page } from '@playwright/test';
import { expect, money, test } from '../fixtures.ts';
import { addAccount, addMovement, addTransfer, onboard, open, openStatement, select, selectCategory, setCardDays, signUp, typeAmount } from './app.ts';

const BANK = 'Conta do banco';
const CARD = 'Cartão de teste';
const BOX = 'Reserva de teste';

const main = (page: Page) => page.locator('main');
const bankOnHome = (page: Page) => page.getByRole('link', { name: new RegExp(BANK) });

async function expectBankBalance(page: Page, value: string): Promise<void> {
    await open(page, '');
    await expect(bankOnHome(page)).toContainText(money(value));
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
        await addAccount(page, CARD, 'Cartão de Crédito');
        await setCardDays(page, '28', '10');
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
        await addAccount(page, BOX);

        await open(page, 'finance/savings');
        await page.getByRole('button', { name: 'Nova caixinha' }).click();
        const form = page.getByRole('dialog');
        await select(page, form, 'Conta', BOX);
        await form.getByRole('button', { name: 'Salvar' }).click();
        await expect(form).toBeHidden();

        await addTransfer(page, { amount: '500', from: BANK, fromKind: 'Conta Corrente', to: BOX, toKind: 'Conta Corrente' });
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
