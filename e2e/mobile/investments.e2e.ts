// Investments noted by hand on the phone (#626): add both ways, edit, deposit, redeem, confirm the
// value, delete and read without a connection.
import type { Locator, Page } from '@playwright/test';
import { expect, money, noteLockedInvestment, test } from '../fixtures.ts';
import { onboard, openMenu, openPlanned, signUp } from './app.ts';

const current = (page: Page) => page.locator('.page-current');
const popup = (page: Page) => page.locator('.popup.modal-in');

async function shot(page: Page, name: string): Promise<void> {
    // the sheet and the popups slide in
    await page.waitForTimeout(600);
    await page.screenshot({ path: `test-results/shots/mobile-investments-${name}.png` });
}

function field(form: Locator, label: string): Locator {
    return form.locator('li').filter({ hasText: label }).locator('input, select');
}

// A row holds the name of the type and its hint: tell "Fundo" from "Fundo imobiliário" by both.
async function startAdding(page: Page, way: string, type: RegExp): Promise<Locator> {
    await current(page).getByRole('link', { name: 'Anotar investimento' }).click();
    const form = popup(page);
    await form.getByText(way).click();
    await form.getByRole('link', { name: type }).click();
    return form;
}

async function save(page: Page): Promise<void> {
    await popup(page).getByText('Salvar', { exact: true }).click();
    await expect(popup(page)).toHaveCount(0);
}

// From the portfolio: opens the holding and one of its actions.
async function act(page: Page, name: string, action: string): Promise<Locator> {
    await current(page).locator('.holding-row').filter({ hasText: name }).click();
    await popup(page).getByRole('button', { name: action, exact: true }).click();
    const next = page.locator('.popup.modal-in:not(.investment-detail)');
    await expect(next).toBeVisible();
    await expect(page.locator('.investment-detail.modal-in')).toHaveCount(0);
    return next;
}

test('phone: an investment is noted both ways, moved, edited, checked and deleted', async ({ page }) => {
    await page.setViewportSize({ width: 360, height: 780 });
    await signUp(page);
    await onboard(page, 'Conta do banco', '5000');
    const screen = current(page);
    const totals = screen.locator('.investment-totals');

    await openPlanned(page, 'Investimentos');
    await expect(screen.getByText('Nenhum investimento anotado')).toBeVisible();
    await expect(page.locator('.page-current .main-tabbar .tab-link-active')).toContainText('Menu');
    await screen.getByRole('button', { name: 'Como funciona: Investimentos' }).click();
    const sheet = page.locator('.explain-tip-sheet.modal-in');
    await expect(sheet).toContainText('O app não indica produto');
    await sheet.getByText('Fechar').click();
    await expect(sheet).toBeHidden();
    await shot(page, 'empty');

    // with the amount and the day, out of an account
    await screen.getByRole('button', { name: 'Anotar investimento' }).click();
    await shot(page, 'how');
    await popup(page).getByText('Digitar o que comprei').click();
    await shot(page, 'types');
    // the "i" of a type does not choose it
    await popup(page).getByRole('button', { name: 'Como funciona: Tesouro Direto' }).click();
    await expect(sheet).toContainText('Título do governo federal');
    await shot(page, 'type-tip');
    await sheet.getByText('Fechar').click();
    await expect(sheet).toBeHidden();
    await popup(page).getByRole('link', { name: /CDB\s*Você empresta/ }).click();
    let form = popup(page);
    await field(form, 'Nome no app do banco').fill('CDB exemplo');
    await field(form, 'Quanto você aplicou').fill('1000');
    await field(form, 'Quanto vale hoje (opcional)').fill('1010');
    await field(form, 'Dá para sacar quando?').selectOption('daily');
    await expect(form.locator('.investment-computed')).toContainText('Disponível');
    await expect(form.locator('.investment-computed')).toContainText(money('10,00'));
    await shot(page, 'form');
    await form.locator('.investment-computed').scrollIntoViewIfNeeded();
    await shot(page, 'form-end');
    await save(page);

    // only with what it is worth today
    form = await startAdding(page, 'Já tenho, só o valor de hoje', /Fundo\s*Um gestor/);
    await field(form, 'Nome no app do banco').fill('Fundo exemplo com um nome bem comprido');
    await field(form, 'Quanto vale hoje').fill('500');
    await save(page);

    await expect(totals).toContainText(money('1.510,00'));
    await expect(totals).toContainText(money('10,00'));
    await expect(screen.locator('.investment-availability')).toContainText(money('1.010,00'));
    await expect(screen.locator('.investment-availability')).toContainText(money('500,00'));
    await shot(page, 'summary');
    await page.getByRole('button', { name: 'Assistente Broto' }).click();
    await expect(page.locator('.finance-companion__balloon')).toContainText('Você tem 2 investimentos anotados.');
    await shot(page, 'broto');
    await page.locator('.finance-companion__close').click();
    await screen.getByRole('button', { name: 'Ver carteira' }).scrollIntoViewIfNeeded();
    await shot(page, 'summary-end');

    await screen.locator('.section-tabs').getByRole('link', { name: 'Carteira', exact: true }).click();
    await expect(screen.locator('.holding-row')).toHaveCount(2);
    await shot(page, 'portfolio');
    await screen.getByRole('button', { name: 'CDB', exact: true }).click();
    await expect(screen.locator('.holding-row')).toHaveCount(1);
    await screen.getByRole('button', { name: 'Tudo', exact: true }).click();
    const cdb = screen.locator('.holding-row').filter({ hasText: 'CDB exemplo' });

    await cdb.click();
    await expect(popup(page)).toContainText('Valor anotado em');
    await shot(page, 'detail');
    await popup(page).getByText('Fechar').click();
    await expect(popup(page)).toHaveCount(0);

    let next = await act(page, 'CDB exemplo', 'Aplicar mais');
    await field(next, 'Quanto você aplicou').fill('200');
    await expect(field(next, 'De onde veio o dinheiro?').locator('option:checked')).toHaveText('Conta do banco');
    await shot(page, 'deposit');
    await save(page);
    await expect(cdb).toContainText(money('1.210,00'));

    next = await act(page, 'CDB exemplo', 'Resgatar');
    await field(next, 'Quanto você resgatou').fill('5000');
    await expect(next).toContainText('O investimento não tem esse valor.');
    await field(next, 'Quanto você resgatou').fill('110');
    await save(page);
    await expect(cdb).toContainText(money('1.100,00'));

    next = await act(page, 'CDB exemplo', 'Valor no banco hoje');
    await field(next, 'Valor que o banco mostra').fill('1050');
    await expect(next).toContainText('Entra como perda.');
    await shot(page, 'value');
    await save(page);
    await expect(cdb).toContainText(money('1.050,00'));
    await expect(cdb).toContainText(/R\$\s-40,00/);

    next = await act(page, 'CDB exemplo', 'Editar');
    await expect(field(next, 'Nome no app do banco')).toHaveValue('CDB exemplo');
    await expect(field(next, 'Dá para sacar quando?')).toHaveValue('daily');
    await field(next, 'Onde você comprou').fill('Banco de teste');
    await save(page);
    await expect(cdb).toContainText('Banco de teste');

    // deleting with money asks where it goes
    next = await act(page, 'CDB exemplo', 'Excluir');
    await expect(next).toContainText('O que fazer com esse dinheiro?');
    await next.getByText('Transferir para outra conta').click();
    const remove = next.getByRole('button', { name: 'Excluir investimento' });
    await expect(remove).toHaveClass(/disabled/);
    await field(next, 'Para qual conta').selectOption({ label: 'Conta do banco' });
    await shot(page, 'delete');
    await remove.click();
    await expect(popup(page)).toHaveCount(0);
    await expect(current(page).locator('.holding-row')).toHaveCount(1);
});

test.describe('without a connection', () => {
    // the offline copy is kept by the service worker, which the other tests block
    test.use({ serviceWorkers: 'allow' });

    test('phone: what was read is still shown', async ({ page, context }) => {
        await signUp(page);
        await onboard(page, 'Conta do banco', '5000');
        await noteLockedInvestment(page, 'Tesouro de teste', 250000);
        // the first load is not yet controlled by the worker
        await page.evaluate(() => navigator.serviceWorker.ready);
        await page.reload();
        await openPlanned(page, 'Investimentos');
        await expect(current(page).locator('.investment-totals')).toContainText(money('2.500,00'));

        await context.setOffline(true);
        await current(page).locator('.navbar a.back').click();
        await openMenu(page);
        await current(page).locator('a[href="/finance/investments"]').click();
        await expect(current(page).locator('.investment-totals')).toContainText(money('2.500,00'));
    });
});
