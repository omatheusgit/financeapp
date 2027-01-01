// Investments noted by hand (#625): add both ways, deposit, redeem, confirm the value and delete.
import { type Locator, type Page } from '@playwright/test';
import { expect, money, test } from '../fixtures.ts';
import { onboard, open, select, signUp, typeAmount } from './app.ts';

async function startAdding(page: Page, way: 'Digitar o que comprei' | 'Já tenho, só o valor de hoje', type: string): Promise<Locator> {
    await page.getByRole('button', { name: 'Anotar investimento' }).click();
    const form = page.getByRole('dialog');
    await form.getByText(way).click();
    await form.getByText(type, { exact: true }).click();
    return form;
}

// From the portfolio: opens the holding and one of its actions, and returns the dialog of the action.
async function act(page: Page, name: string, action: string): Promise<Locator> {
    await page.locator('.holding-row').filter({ hasText: name }).click();
    await page.getByRole('dialog').getByRole('button', { name: action, exact: true }).click();
    return page.getByRole('dialog').filter({ hasText: action });
}

async function save(form: Locator): Promise<void> {
    await form.getByRole('button', { name: 'Salvar' }).click();
    await expect(form).toBeHidden();
}

test('an investment is noted both ways, moved, checked and deleted', async ({ page }) => {
    await signUp(page);
    await onboard(page, { accountName: 'Conta do banco', openingBalance: '5000' });
    const main = page.getByRole('main');
    const totals = main.locator('.investment-totals');
    const availability = main.locator('.investment-availability');

    await page.getByRole('navigation', { name: 'Menu principal' }).getByRole('link', { name: 'Investimentos', exact: true }).click();
    await expect(main.getByText('Nenhum investimento anotado')).toBeVisible();

    // Broto says what is on the screen, and the "i" of a type does not choose it
    const broto = page.getByRole('button', { name: 'Assistente Broto' });
    await broto.click();
    await expect(page.locator('.finance-companion__balloon')).toContainText('Anote o que você já tem');
    await page.getByRole('button', { name: 'Anotar investimento' }).click();
    await page.getByRole('dialog').getByText('Digitar o que comprei').click();
    await page.getByRole('dialog').getByRole('button', { name: 'Como funciona: Tesouro Direto' }).click();
    await expect(page.getByRole('note')).toContainText('Título do governo federal');
    await page.keyboard.press('Escape');
    await expect(page.getByRole('dialog').getByText('Quanto você aplicou')).toHaveCount(0);
    await page.getByRole('dialog').getByRole('button', { name: 'Cancelar' }).click();
    await expect(page.getByRole('dialog')).toBeHidden();

    // with the amount and the day, out of an account
    let form = await startAdding(page, 'Digitar o que comprei', 'CDB');
    await form.getByRole('textbox', { name: 'Nome no app do banco' }).fill('CDB exemplo');
    await typeAmount(form.getByRole('textbox', { name: 'Quanto você aplicou' }), '1000');
    await typeAmount(form.getByRole('textbox', { name: 'Quanto vale hoje (opcional)' }), '1010');
    await select(page, form, 'Dá para sacar quando?', 'No mesmo dia');
    await expect(form.locator('.investment-computed')).toContainText('Disponível');
    await expect(form.locator('.investment-computed')).toContainText(money('10,00'));
    await save(form);

    // only with what it is worth today
    form = await startAdding(page, 'Já tenho, só o valor de hoje', 'Fundo');
    await form.getByRole('textbox', { name: 'Nome no app do banco' }).fill('Fundo exemplo');
    await typeAmount(form.getByRole('textbox', { name: 'Quanto vale hoje' }), '500');
    await save(form);

    await expect(totals).toContainText(money('1.510,00'));
    await expect(totals).toContainText(money('1.500,00'));
    await expect(totals).toContainText(money('10,00'));
    await expect(availability).toContainText(money('1.010,00'));
    await expect(availability).toContainText(money('500,00'));

    await main.getByRole('link', { name: 'Carteira', exact: true }).click();
    await expect(page.locator('.holding-row')).toHaveCount(2);
    const cdb = page.locator('.holding-row').filter({ hasText: 'CDB exemplo' });

    const deposit = await act(page, 'CDB exemplo', 'Aplicar mais');
    await typeAmount(deposit.getByRole('textbox', { name: 'Quanto você aplicou' }), '200');
    await expect(deposit).toContainText('Conta do banco');
    await save(deposit);
    await expect(cdb).toContainText(money('1.210,00'));

    const redeem = await act(page, 'CDB exemplo', 'Resgatar');
    await typeAmount(redeem.getByRole('textbox', { name: 'Quanto você resgatou' }), '5000');
    await expect(redeem).toContainText('O investimento não tem esse valor.');
    await expect(redeem.getByRole('button', { name: 'Salvar' })).toBeDisabled();
    await typeAmount(redeem.getByRole('textbox', { name: 'Quanto você resgatou' }), '110');
    await save(redeem);
    await expect(cdb).toContainText(money('1.100,00'));

    const value = await act(page, 'CDB exemplo', 'Valor no banco hoje');
    await typeAmount(value.getByRole('textbox', { name: 'Valor que o banco mostra' }), '1050');
    await expect(value).toContainText('Entra como perda.');
    await save(value);
    await expect(cdb).toContainText(money('1.050,00'));
    // put in 1.000 + 200 - 110: the loss is neither green nor spending
    await expect(cdb).toContainText(/R\$\s-40,00/);

    // the money from the account and back are transfers (the opening and the deposit), never spending
    await open(page, 'transaction/list');
    await expect(page.getByRole('row').filter({ hasText: 'Aporte no investimento CDB exemplo' })).toHaveCount(2);
    await expect(page.getByRole('row').filter({ hasText: 'Resgate do investimento CDB exemplo' })).toHaveCount(1);

    for (const type of ['2', '3']) {
        // no income and no expense: neither the yield, the loss nor the money from outside
        await open(page, `transaction/list?pageType=0&dateType=0&type=${type}`);
        await expect(page.getByText('Sem dados de movimentação')).toBeVisible();
    }

    // deleting with money asks where it goes
    await open(page, 'finance/investments?pageType=1');
    const removal = await act(page, 'CDB exemplo', 'Excluir');
    await expect(removal).toContainText('O que fazer com esse dinheiro?');
    await removal.getByRole('radio', { name: 'Transferir para outra conta' }).check();
    await expect(removal.getByRole('button', { name: 'Excluir investimento' })).toBeDisabled();
    await select(page, removal, 'Para qual conta', 'Conta do banco');
    await removal.getByRole('button', { name: 'Excluir investimento' }).click();
    await expect(removal).toBeHidden();
    await expect(cdb).toHaveCount(0);

    // 5.000 - 1.000 - 200 + 110 + 1.050
    await open(page, 'account/list');
    await expect(page.getByText(money('4.960,00')).first()).toBeVisible();
});

test('quotas of a FII are bought and sold by quantity and price', async ({ page }) => {
    await signUp(page);
    await onboard(page, { accountName: 'Conta do banco', openingBalance: '5000' });
    await open(page, 'finance/investments?pageType=1');

    // the price fills in the total; nothing is in an account before
    const form = await startAdding(page, 'Digitar o que comprei', 'Fundo imobiliário (FII)');
    await form.getByRole('textbox', { name: 'Nome no app do banco' }).fill('Fundo imobiliário exemplo');
    await form.getByRole('textbox', { name: 'Quantas cotas (opcional)' }).fill('10');
    await form.getByRole('textbox', { name: 'Preço de cada cota (opcional)' }).fill('100');
    await expect(form.getByRole('textbox', { name: 'Quanto você aplicou' })).toHaveValue('1000,00');
    await save(form);

    const fii = page.locator('.holding-row').filter({ hasText: 'Fundo imobiliário exemplo' });
    await expect(fii).toContainText('10 cotas');

    // 10 x 110 + 5 of fees: the average price goes from 100 to 105,25
    const buy = await act(page, 'Fundo imobiliário exemplo', 'Aplicar mais');
    await buy.getByRole('textbox', { name: 'Quantas cotas você comprou' }).fill('10');
    await buy.getByRole('textbox', { name: 'Preço de cada cota' }).fill('110');
    await buy.getByRole('textbox', { name: 'Taxas (opcional)' }).fill('5');
    await expect(buy.locator('.investment-trade-total')).toContainText(money('1.105,00'));
    await save(buy);
    await expect(fii).toContainText('20 cotas');
    await expect(fii).toContainText(money('105,25'));

    const sell = await act(page, 'Fundo imobiliário exemplo', 'Resgatar');
    await sell.getByRole('textbox', { name: 'Quantas cotas você vendeu' }).fill('21');
    await sell.getByRole('textbox', { name: 'Preço de cada cota' }).fill('120');
    await expect(sell).toContainText('Você não tem tantas cotas. O máximo é 20.');
    await expect(sell.getByRole('button', { name: 'Salvar' })).toBeDisabled();
    await sell.getByRole('textbox', { name: 'Quantas cotas você vendeu' }).fill('5');
    await expect(sell.locator('.investment-trade-total')).toContainText(money('600,00'));
    await save(sell);
    // selling keeps the average price
    await expect(fii).toContainText('15 cotas');
    await expect(fii).toContainText(money('105,25'));

    const value = await act(page, 'Fundo imobiliário exemplo', 'Valor no banco hoje');
    await value.getByRole('textbox', { name: 'Preço de uma cota hoje' }).fill('100');
    await expect(value.getByRole('textbox', { name: 'Valor que o banco mostra' })).toHaveValue('1500,00');
    await save(value);

    await fii.click();
    const detail = page.getByRole('dialog');
    await expect(detail.locator('.investment-quotas')).toContainText('15');
    await expect(detail.locator('.investment-quotas')).toContainText(money('105,25'));
    // 1.500,00 today against 15 x 105,25
    await expect(detail).toContainText(/R\$\s-78,75/);
    await detail.getByRole('button', { name: 'Fechar' }).click();

    // quotas noted as worth nothing can still be sold
    const zero = await act(page, 'Fundo imobiliário exemplo', 'Valor no banco hoje');
    await zero.getByRole('textbox', { name: 'Valor que o banco mostra' }).fill('0');
    await save(zero);
    const last = await act(page, 'Fundo imobiliário exemplo', 'Resgatar');
    await expect(last.getByRole('textbox', { name: 'Quantas cotas você vendeu' })).toBeVisible();
});
