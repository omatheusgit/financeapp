// Dividends ("Proventos", #665) on the computer: none without a holding, one received into an
// account, one expected then received, and deleting. Dates come from today, so any day works.
import { type Locator, type Page } from '@playwright/test';
import { expect, money, test } from '../fixtures.ts';
import { onboard, open, select, signUp, typeAmount } from './app.ts';

// "YYYY-MM-DD" in local time, some days from today
function day(offset: number): string {
    const date = new Date();
    date.setDate(date.getDate() + offset);
    return [date.getFullYear(), String(date.getMonth() + 1).padStart(2, '0'), String(date.getDate()).padStart(2, '0')].join('-');
}

async function noteHolding(page: Page): Promise<void> {
    await page.getByRole('button', { name: 'Anotar investimento' }).click();
    const form = page.getByRole('dialog');
    await form.getByText('Já tenho, só o valor de hoje').click();
    await form.getByText('Fundo imobiliário (FII)', { exact: true }).click();
    await form.getByRole('textbox', { name: 'Nome no app do banco' }).fill('Fundo exemplo');
    await typeAmount(form.getByRole('textbox', { name: 'Quanto vale hoje' }), '500');
    await form.getByRole('button', { name: 'Salvar' }).click();
    await expect(form).toBeHidden();
}

async function save(form: Locator): Promise<void> {
    await form.getByRole('button', { name: 'Salvar' }).click();
    await expect(form).toBeHidden();
}

test('a dividend is noted, expected, received and deleted', async ({ page }) => {
    await signUp(page);
    await onboard(page, { accountName: 'Conta do banco', openingBalance: '1000' });
    const main = page.getByRole('main');
    const dialog = page.getByRole('dialog');

    await open(page, 'finance/investments?pageType=3');
    await expect(main.getByText('Anote um investimento primeiro')).toBeVisible();
    await expect(main.getByRole('button', { name: 'Anotar provento' })).toHaveCount(0);
    await noteHolding(page);

    await expect(main.getByText('Nenhum provento anotado ainda.')).toBeVisible();
    await main.getByRole('button', { name: 'Anotar provento' }).click();
    await typeAmount(dialog.getByRole('textbox', { name: 'Quanto' }), '25');
    await expect(dialog).toContainText('entrada "Rendimentos"');

    // before the opening balance of the account: refused with plain words
    await dialog.getByLabel('Em que dia?').fill(day(-40));
    await dialog.getByRole('button', { name: 'Salvar' }).click();
    await expect(dialog.getByRole('alert')).toContainText('anterior ao saldo inicial da conta Conta do banco');
    await dialog.getByLabel('Em que dia?').fill(day(0));
    await save(dialog);

    const totals = main.locator('.dividend-totals');
    const received = main.locator('.dividend-received-list');
    await expect(totals).toContainText(money('25,00'));
    await expect(received).toContainText('Fundo exemplo');
    await expect(received).toContainText('Conta do banco');

    // an expected one moves nothing until it arrives
    await main.getByRole('button', { name: 'Anotar provento' }).click();
    await dialog.getByLabel('Ainda vou receber').check();
    await typeAmount(dialog.getByRole('textbox', { name: 'Quanto' }), '30');
    await dialog.getByLabel('Em que dia?').fill(day(40));
    await expect(dialog).toContainText('Nenhum saldo muda até você marcar como recebido.');
    await save(dialog);
    await expect(main.locator('.dividend-expected')).toContainText(money('30,00'));

    const expected = main.locator('.dividend-expected-list');
    await expected.getByRole('button', { name: 'Editar' }).click();
    await typeAmount(dialog.getByRole('textbox', { name: 'Quanto' }), '35');
    await save(dialog);
    await expect(expected).toContainText(money('35,00'));

    await expected.getByRole('button', { name: 'Recebi' }).click();
    await select(page, dialog, 'Para onde foi o dinheiro?', 'Para fora do app');
    await expect(dialog).toContainText('Fica só anotado');
    await save(dialog);
    await expect(expected).toHaveCount(0);
    await expect(totals).toContainText(money('60,00'));

    // from the holding itself
    await main.getByRole('link', { name: 'Carteira', exact: true }).click();
    await page.locator('.holding-row').filter({ hasText: 'Fundo exemplo' }).click();
    await dialog.getByRole('button', { name: 'Recebi provento' }).click();
    // the holding's dialog is still closing
    const form = page.getByRole('dialog').filter({ has: page.locator('.dividend-form') });
    await expect(form).toContainText('Fundo exemplo');
    await typeAmount(form.getByRole('textbox', { name: 'Quanto' }), '5');
    await save(form);

    // the money is in the account: 1000 + 25 + 5
    await open(page, 'account/list');
    await expect(main).toContainText(money('1.030,00'));

    // deleting says what happens to the money, then takes it back
    await open(page, 'finance/investments?pageType=3');
    await received.locator('.dividend-row').filter({ hasText: money('25,00') }).getByRole('button', { name: 'Excluir' }).click();
    await expect(dialog).toContainText('também é excluída');
    await dialog.getByRole('button', { name: 'Excluir' }).click();
    await expect(dialog).toBeHidden();
    await expect(totals).toContainText(money('40,00'));

    await open(page, 'account/list');
    await expect(main).toContainText(money('1.005,00'));
});
