// Dividends ("Proventos", #665) on a 360px phone: none without a holding, one received into an
// account, one expected then received, and deleting. Dates come from today, so any day works.
import type { Locator, Page } from '@playwright/test';
import { expect, money, test } from '../fixtures.ts';
import { onboard, openPlanned, signUp } from './app.ts';

const current = (page: Page) => page.locator('.page-current');
const popup = (page: Page) => page.locator('.popup.modal-in');

// "YYYY-MM-DD" in local time, some days from today
function day(offset: number): string {
    const date = new Date();
    date.setDate(date.getDate() + offset);
    return [date.getFullYear(), String(date.getMonth() + 1).padStart(2, '0'), String(date.getDate()).padStart(2, '0')].join('-');
}

function field(form: Locator, label: string): Locator {
    return form.locator('li').filter({ hasText: label }).locator('input, select');
}

async function save(page: Page): Promise<void> {
    await popup(page).getByText('Salvar', { exact: true }).click();
    await expect(popup(page)).toHaveCount(0);
}

async function noteHolding(page: Page): Promise<void> {
    await current(page).getByRole('link', { name: 'Anotar investimento' }).click();
    const form = popup(page);
    await form.getByText('Já tenho, só o valor de hoje').click();
    await form.getByRole('link', { name: /Fundo imobiliário/ }).click();
    await field(form, 'Nome no app do banco').fill('Fundo exemplo');
    await field(form, 'Quanto vale hoje').fill('500');
    await save(page);
}

async function fitsTheScreen(page: Page): Promise<void> {
    const wide = await current(page).locator('.page-content.ptr-content').evaluate(element => element.scrollWidth - element.clientWidth);
    expect(wide).toBeLessThanOrEqual(0);
}

test('phone: a dividend is noted, expected, received and deleted', async ({ page }) => {
    await page.setViewportSize({ width: 360, height: 780 });
    await signUp(page);
    await onboard(page, 'Conta do banco', '1000');
    const screen = current(page);
    const tabs = screen.locator('.section-tabs');

    await openPlanned(page, 'Investimentos');
    await tabs.getByRole('link', { name: 'Proventos', exact: true }).click();
    await expect(screen.getByText('Anote um investimento primeiro')).toBeVisible();
    await expect(screen.getByRole('button', { name: 'Anotar provento' })).toHaveCount(0);
    await noteHolding(page);

    await expect(screen.getByText('Nenhum provento anotado ainda.')).toBeVisible();
    await screen.getByRole('button', { name: 'Anotar provento' }).click();
    await field(popup(page), 'Quanto').fill('25');
    await expect(popup(page)).toContainText('entrada "Rendimentos"');

    // before the opening balance of the account: refused with plain words
    await field(popup(page), 'Em que dia?').fill(day(-40));
    await popup(page).getByText('Salvar', { exact: true }).click();
    await expect(popup(page).getByRole('alert')).toContainText('anterior ao saldo inicial da conta Conta do banco');
    await field(popup(page), 'Em que dia?').fill(day(0));
    await save(page);

    const totals = screen.locator('.dividend-totals');
    const received = screen.locator('.dividend-received-list');
    await expect(totals).toContainText(money('25,00'));
    await expect(received).toContainText('Conta do banco');

    // an expected one moves nothing until it arrives
    await screen.getByRole('button', { name: 'Anotar provento' }).click();
    await popup(page).getByText('Ainda vou receber').click();
    await field(popup(page), 'Quanto').fill('30');
    await field(popup(page), 'Em que dia?').fill(day(40));
    await expect(popup(page)).toContainText('Nenhum saldo muda até você marcar como recebido.');
    await save(page);

    const expected = screen.locator('.dividend-expected-list');
    await expected.getByRole('button', { name: 'Editar' }).click();
    await field(popup(page), 'Quanto').fill('35');
    await save(page);
    await expect(expected).toContainText(money('35,00'));
    await fitsTheScreen(page);

    await expected.getByRole('button', { name: 'Recebi' }).click();
    await field(popup(page), 'Para onde foi o dinheiro?').selectOption({ label: 'Para fora do app' });
    await expect(popup(page)).toContainText('Fica só anotado');
    await save(page);
    await expect(expected).toHaveCount(0);
    await expect(totals).toContainText(money('60,00'));

    // from the holding itself
    await tabs.getByRole('link', { name: 'Carteira', exact: true }).click();
    await screen.locator('.holding-row').filter({ hasText: 'Fundo exemplo' }).click();
    await popup(page).getByRole('button', { name: 'Recebi provento' }).click();
    const form = page.locator('.dividend-form.modal-in');
    await expect(form).toContainText('Fundo exemplo');
    await expect(page.locator('.investment-detail.modal-in')).toHaveCount(0);
    // the Proventos tab mounted a second form: this one still shows which status is chosen
    await expect(form.locator('input[type="radio"]:checked')).toHaveCount(1);
    await field(form, 'Quanto').fill('5');
    await save(page);

    // deleting says what happens to the money, then takes it back
    await tabs.getByRole('link', { name: 'Proventos', exact: true }).click();
    await received.locator('.dividend-row').filter({ hasText: money('25,00') }).getByRole('button', { name: 'Excluir' }).click();
    await expect(popup(page)).toContainText('também é excluída');
    await popup(page).getByRole('button', { name: 'Excluir provento' }).click();
    await expect(popup(page)).toHaveCount(0);
    await expect(totals).toContainText(money('40,00'));

    // the money is back to what it was, plus the one from the holding: 1000 + 5
    await openPlanned(page, 'Bancos e cartões');
    await expect(current(page)).toContainText(money('1.005,00'));
});
