// The whole routine of one person, on every area at once: three kinds of account, a card, a limit,
// a goal, a savings box and a trip, money going in, out and between accounts, and a dashboard
// arranged their own way. At the end every screen has to tell the same numbers.
import type { Page } from '@playwright/test';
import { expect, money, test } from '../fixtures.ts';
import { addAccount, addMovement, addTransfer, onboard, open, openStatement, select, selectAccount, selectCategory, setCardDays, signUp, typeAmount } from './app.ts';

const BANK = 'Conta do banco';
const SAVINGS = 'Poupança de teste';
const CARD = 'Cartão de teste';
const BOX = 'Reserva de teste';
const GOAL = 'Notebook de teste';
const TRIP = 'Praia de teste';
const BILL = 'Internet de teste';

const CHECKING_KIND = 'Conta Corrente';
const SAVINGS_KIND = 'Conta Poupança';

const main = (page: Page) => page.locator('main');
const trip = (page: Page) => main(page).locator('.trip-card').filter({ hasText: TRIP });
const widget = (page: Page, name: string) => page.locator(`.overview-dashboard .${name}-widget`);
const layoutBlocks = (page: Page) => page.locator('.layout-editor-block');

// The day number and both amounts of today have to fit inside the calendar cell.
async function expectWholeCalendarDay(page: Page): Promise<void> {
    const day = page.locator('.overview-dashboard .transaction-calendar-daily-amounts').filter({ hasText: '750,00' });
    await expect(day).toBeVisible();
    const cut = await day.evaluate(amounts => {
        const cell = amounts.closest('.dp--calendar-item')!.getBoundingClientRect();
        return [...amounts.children].filter(line => {
            const box = line.getBoundingClientRect();
            return box.top < cell.top - 1 || box.bottom > cell.bottom + 1;
        }).map(line => line.textContent);
    });
    expect(cut).toEqual([]);
}

async function expectDashboard(page: Page): Promise<void> {
    await open(page, '');
    // Money to spend is the checking account only: savings and the box are put aside.
    await expect(widget(page, 'safe-to-spend')).toContainText(money('2.550,00'));
    await expect(widget(page, 'month')).toContainText(/R\$\s750,00\s*saiu/);
    await expect(widget(page, 'month')).toContainText(/Entrou\s*R\$\s3\.000,00/);
    await expect(widget(page, 'month')).toContainText(/Entrou menos saiu\s*R\$\s2\.250,00/);
    await expect(widget(page, 'category-limits')).toContainText(/sobra R\$\s100,00/);
    await expect(page.getByRole('link', { name: new RegExp(BANK) })).toContainText(money('2.550,00'));
}

test('the full routine: accounts, card, limit, goal, box, trip, dashboard and reports', async ({ page }) => {
    test.setTimeout(240_000);

    await test.step('signs up with a checking account and a limit', async () => {
        await signUp(page);
        await onboard(page, { accountName: BANK, openingBalance: '1000', limit: { category: 'Alimentação', amount: '600' } });
    });

    await test.step('adds the savings account, the card and the account of the box', async () => {
        await addAccount(page, SAVINGS, SAVINGS_KIND);
        await addAccount(page, CARD, 'Cartão de Crédito');
        await setCardDays(page, '28', '10');
        await addAccount(page, BOX);
    });

    await test.step('creates the goal, the box and the trip', async () => {
        await open(page, 'finance/goals');
        await page.getByRole('button', { name: 'Nova meta' }).click();
        const goal = page.getByRole('dialog');
        await goal.getByRole('textbox', { name: 'Nome da meta' }).fill(GOAL);
        await typeAmount(goal.getByRole('textbox', { name: 'Valor da meta' }), '2000');
        await goal.getByRole('button', { name: 'Salvar' }).click();
        await expect(goal).toBeHidden();

        await open(page, 'finance/savings');
        await page.getByRole('button', { name: 'Nova caixinha' }).click();
        const box = page.getByRole('dialog');
        await select(page, box, 'Conta', BOX);
        await box.getByRole('button', { name: 'Salvar' }).click();
        await expect(box).toBeHidden();

        await open(page, 'finance/trips');
        await page.getByRole('button', { name: 'Nova viagem' }).click();
        const form = page.getByRole('dialog');
        await form.getByRole('textbox', { name: 'Nome da viagem' }).fill(TRIP);
        await typeAmount(form.getByRole('textbox', { name: 'Limite da viagem' }), '500');
        await form.getByRole('button', { name: 'Salvar' }).click();
        await expect(form).toBeHidden();
    });

    await test.step('money comes in and goes out: salary, groceries, card and trip', async () => {
        await addMovement(page, { type: 'Entrada', amount: '3000', description: 'Salário de teste' });
        await addMovement(page, { type: 'Saída', amount: '200', description: 'Mercado de teste', account: BANK });
        await addMovement(page, { type: 'Saída', amount: '300', description: 'Jantar de teste', account: CARD });

        await open(page, 'finance/trips');
        await trip(page).getByRole('button', { name: 'Lançar gasto' }).click();
        const form = page.getByRole('dialog');
        await typeAmount(form.getByRole('textbox', { name: 'Valor da Saída' }), '150');
        // The form starts on the card, the last account used.
        await selectAccount(page, form, BANK, 'Conta', CHECKING_KIND);
        await form.getByRole('textbox', { name: 'Descrição' }).fill('Hotel de teste');
        await form.getByRole('button', { name: 'Adicionar', exact: true }).click();
        await expect(form).toBeHidden();
        await expect(trip(page)).toContainText(money('150,00'));
    });

    await test.step('pays the card statement', async () => {
        await openStatement(page, '300,00');
        await main(page).getByRole('checkbox', { name: /Pago/ }).first().click();
        const form = page.getByRole('dialog');
        await select(page, form, 'Pagar com a conta', BANK);
        await form.getByRole('button', { name: 'Marcar como paga' }).click();
        await expect(form).toBeHidden();
        await expect(main(page).getByRole('checkbox', { name: /Pago/ }).first()).toBeChecked();
    });

    await test.step('sees a bill due today on the dashboard and pays it', async () => {
        // The card step left the bills page in a later month, and a new bill starts in the month on
        // screen. Wait for the home, so that the bills page opens again in the current one.
        await open(page, '');
        await expect(widget(page, 'upcoming')).toBeVisible();
        await open(page, 'finance/bills');
        await page.getByRole('button', { name: 'Nova conta fixa' }).click();
        const bill = page.getByRole('dialog');
        await bill.getByRole('textbox', { name: 'Nome' }).fill(BILL);
        await typeAmount(bill.getByRole('textbox', { name: 'Valor previsto' }), '100');
        await bill.getByRole('spinbutton', { name: 'Dia do vencimento' }).fill(String(new Date().getDate()));
        await bill.getByRole('button', { name: 'Salvar' }).click();
        await expect(bill).toBeHidden();

        await open(page, '');
        await expect(widget(page, 'upcoming')).toContainText(BILL);

        await open(page, 'finance/bills');
        await page.getByRole('row', { name: new RegExp(BILL) }).getByRole('checkbox', { name: /Pago/ }).click();
        const payment = page.getByRole('dialog');
        await selectCategory(page, payment, 'Categoria', 'Contas da casa', 'Internet');
        await select(page, payment, 'Pagar com a conta', BANK);
        await payment.getByRole('button', { name: 'Marcar como paga' }).click();
        await expect(payment).toBeHidden();
    });

    await test.step('moves money to the savings and back, into the box and to the goal', async () => {
        await addTransfer(page, { amount: '500', from: BANK, fromKind: CHECKING_KIND, to: SAVINGS, toKind: SAVINGS_KIND });
        await addTransfer(page, { amount: '100', from: SAVINGS, fromKind: SAVINGS_KIND, to: BANK, toKind: CHECKING_KIND });
        await addTransfer(page, { amount: '300', from: BANK, fromKind: CHECKING_KIND, to: BOX, toKind: CHECKING_KIND });

        await open(page, 'finance/goals');
        await page.getByRole('button', { name: 'Guardar dinheiro' }).click();
        const form = page.getByRole('dialog');
        await typeAmount(form.getByRole('textbox', { name: 'Valor' }), '400');
        await select(page, form, 'Onde está o dinheiro?', SAVINGS);
        await form.getByRole('button', { name: 'Salvar' }).click();
        await expect(form).toBeHidden();
    });

    await test.step('the dashboard sums it all up', async () => {
        await expectDashboard(page);
    });

    await test.step('arranges the dashboard and the numbers stay', async () => {
        await page.locator('.customize-home-button').click();
        await expect(layoutBlocks(page).first()).toBeVisible();
        const count = await layoutBlocks(page).count();
        await layoutBlocks(page).and(page.locator('[data-type="recent-transactions"]'))
            .getByRole('button', { name: /^Remover / }).click();
        await expect(layoutBlocks(page)).toHaveCount(count - 1);
        const palette = page.locator('.layout-editor-palette .v-list-item[data-type="transaction-calendar"]');
        await palette.click();
        await expect(layoutBlocks(page)).toHaveCount(count);
        await page.getByRole('button', { name: 'Salvar' }).click();
        await expect(page.locator('.overview-dashboard')).toBeVisible();

        await page.reload();
        await expectWholeCalendarDay(page);
        // The removed block was the only one that names an entry.
        await expect(page.locator('.overview-dashboard')).not.toContainText('Salário de teste');
        await expectDashboard(page);
    });

    await test.step('every screen tells the same numbers', async () => {
        await open(page, 'account/list');

        for (const [account, balance] of [[BANK, '2.550,00'], [SAVINGS, '400,00'], [BOX, '300,00'], [CARD, '0,00']] as const) {
            await expect(main(page).locator('.account-row').filter({ hasText: account })).toContainText(money(balance));
        }

        await open(page, 'finance/limits');
        // Groceries and dinner; the trip stays out of the month.
        await expect(main(page)).toContainText(/R\$\s500,00 \/ R\$\s600,00/);
        await open(page, 'finance/trips');
        await expect(trip(page)).toContainText(money('150,00'));
        await open(page, 'finance/savings');
        await expect(main(page)).toContainText(/Guardado\s*R\$\s300,00/);
        await open(page, 'finance/goals');
        await expect(main(page)).toContainText(/Falta\s*R\$\s1\.600,00/);
    });

    await test.step('the reports and the net worth agree', async () => {
        await open(page, 'finance/reports');
        // 200 + 300 + 150 + 100; transfers, the card payment and the goal are not spending.
        await expect(main(page)).toContainText(/Saídas\s*R\$\s750,00/);
        await expect(main(page)).toContainText(/Entradas\s*R\$\s3\.000,00/);
        await open(page, 'finance/net-worth');
        // 1000 + 3000 - 750
        await expect(main(page)).toContainText(/Patrimônio\s*R\$\s3\.250,00/);
        await open(page, 'statistics/transaction');
        await expect(main(page)).toContainText(/Saída Total\s*R\$\s750,00/);
    });
});
