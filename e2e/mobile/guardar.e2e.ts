import type { Page } from '@playwright/test';
import { expect, money, test } from '../fixtures.ts';
import { onboard, signUp } from './app.ts';

const current = (page: Page) => page.locator('.page-current');
const popup = (page: Page) => page.locator('.popup.modal-in');
const card = (page: Page, name: string) => current(page).locator('.save-card').filter({ hasText: name });
const field = (page: Page, label: string) => popup(page).locator('li').filter({ has: page.getByText(label, { exact: true }) }).locator('input, select');

const bar = (page: Page, name: string) => current(page).locator('.main-tabbar').getByRole('link', { name, exact: true });

async function newGoal(page: Page, name: string, target: string): Promise<void> {
    await current(page).getByRole('button', { name: 'Novo' }).click();
    await page.locator('.actions-modal.modal-in').getByText('Nova meta').click();
    await field(page, 'Nome da meta').fill(name);
    await field(page, 'Valor da meta').fill(target);
}

async function save(page: Page): Promise<void> {
    await popup(page).locator('.navbar').getByText('Salvar', { exact: true }).click();
    await expect(popup(page)).toHaveCount(0);
}

test.beforeEach(async ({ page }) => {
    await page.setViewportSize({ width: 360, height: 780 });
    await signUp(page);
    await onboard(page, 'Conta do banco', '1000');
    await bar(page, 'Guardar').click();
    await expect(current(page)).toContainText('Metas e caixinhas');
});

test('phone: one form creates a goal and its caixinha, shown as one card', async ({ page }) => {
    await newGoal(page, 'Videogame', '3800');
    await popup(page).getByText('Numa caixinha nova').click();
    await field(page, 'Quanto já tem? (opcional)').fill('300');
    await field(page, 'Esse dinheiro já está onde?').selectOption({ label: 'Sai de Conta do banco (transferência)' });
    await save(page);

    await expect(current(page).locator('.save-card')).toHaveCount(1);
    const goal = card(page, 'Videogame');
    await expect(goal).toContainText('Meta · Caixinha');
    await expect(goal).toContainText('Na caixinha Videogame');
    await expect(goal).toContainText(money('300,00'));
    await expect(goal).toContainText('100% do CDI');
    await expect(current(page).locator('.save-total')).toContainText(money('300,00'));

    for (const action of ['Registrar entrada', 'Tirar', 'Histórico', 'Editar meta', 'Atualizar valor', 'Aportes', 'Editar caixinha']) {
        await expect(goal.getByRole('button', { name: action, exact: true })).toBeVisible();
    }

    await goal.getByRole('button', { name: 'Registrar entrada' }).click();
    await field(page, 'Valor').fill('100');
    await field(page, 'Esse dinheiro já está onde?').selectOption({ label: 'Sai de Conta do banco (transferência)' });
    await save(page);
    await page.locator('.ebk-celebration, .finance-celebration').first().click({ timeout: 3000 }).catch(() => undefined);
    await expect(goal).toContainText(money('400,00'));
    expect(await current(page).evaluate(screen => screen.scrollWidth <= window.innerWidth)).toBe(true);
});

test('phone: a goal without a place takes money only with the first deposit', async ({ page }) => {
    await newGoal(page, 'Curso', '1200');
    await popup(page).getByText('Decidir depois').click();
    await expect(popup(page).getByText('Já guardado')).toHaveCount(0);
    await save(page);

    const goal = card(page, 'Curso');
    await expect(goal).toContainText('Falta escolher onde guardar');
    await goal.getByRole('button', { name: 'Primeiro depósito' }).click();
    await field(page, 'Valor').fill('200');
    // no place, no save
    await expect(popup(page).locator('.navbar a').filter({ hasText: 'Salvar' })).toHaveClass(/disabled/);
    await field(page, 'Onde o dinheiro fica?').selectOption({ label: 'Conta do banco' });
    await save(page);

    await expect(goal).toContainText('Guardado em Conta do banco');
    await expect(goal).toContainText(money('200,00'));
    await expect(goal).toContainText('Reservado para metas');
    await expect(goal.getByRole('button', { name: 'Anotar valor na meta' })).toBeVisible();
});

test('phone: the address follows the bar to the Home, so reloading stays there', async ({ page }) => {
    // By the HTML standard an empty address keeps the current one, "#" included. The Chromium of
    // these tests drops it instead, which hid the bug, so it is made to behave like the standard.
    await page.addInitScript(() => {
        const replace = history.replaceState.bind(history);
        history.replaceState = (state, title, url) => url === '' ? replace(state, title) : replace(state, title, url);
    });
    const home = async (): Promise<void> => {
        await expect(current(page)).toContainText('Saldo das contas');
        await expect(page).not.toHaveURL(/#!/);
        await page.reload();
        await expect(current(page)).toContainText('Saldo das contas');
    };

    await page.reload();
    await expect(current(page)).toContainText('Metas e caixinhas');
    await bar(page, 'Início').click();
    await home();

    // closing "+" goes back to the Home too
    await bar(page, 'Menu').click();
    await expect(page).toHaveURL(/settings/);
    await bar(page, 'Início').click();
    await bar(page, 'Nova movimentação').click();
    await expect(page).toHaveURL(/transaction\/add/);
    await current(page).locator('[aria-label="Fechar"]:visible').first().click();
    await home();

    // the old address of the savings boxes, opened from outside
    await page.goto('about:blank');
    await page.goto('/mobile#!/finance/savings');
    await expect(current(page)).toContainText('Metas e caixinhas');
});

test('phone: Conquistas is one tap from Guardar', async ({ page }) => {
    await current(page).locator('a[href="/finance/achievements"]').click();
    await expect(current(page)).toContainText('Sua primeira conquista aparece aqui');
    await current(page).locator('.navbar a.back').click();
    await expect(current(page)).toContainText('Metas e caixinhas');
});

test('phone: saving more than the account has asks how the money got there', async ({ page }) => {
    await newGoal(page, 'Videogame', '3800');
    await popup(page).getByText('Numa caixinha nova').click();
    await field(page, 'Quanto já tem? (opcional)').fill('5000');
    await field(page, 'Esse dinheiro já está onde?').selectOption({ label: 'Sai de Conta do banco (transferência)' });
    await popup(page).locator('.navbar').getByText('Salvar', { exact: true }).click();

    const question = page.locator('.dialog.modal-in');
    await expect(question).toContainText('Essa conta não tem esse valor');
    await expect(question).toContainText(money('4.000,00'));
    await page.screenshot({ path: 'test-results/missing-phone.png' });
    await question.getByText('Lançar uma entrada').click();
    await expect(page).toHaveURL(/\/transaction\/add\?type=2/);
    await expect(current(page)).toContainText('4.000,00');
    await page.screenshot({ path: 'test-results/missing-phone-entry.png' });
});

test('phone: the missing money transfer arrives in the account that is short', async ({ page }) => {
    await newGoal(page, 'Videogame', '3800');
    await popup(page).getByText('Numa caixinha nova').click();
    await field(page, 'Quanto já tem? (opcional)').fill('5000');
    await field(page, 'Esse dinheiro já está onde?').selectOption({ label: 'Sai de Conta do banco (transferência)' });
    await popup(page).locator('.navbar').getByText('Salvar', { exact: true }).click();
    await page.locator('.dialog.modal-in').getByText('Transferir de outra conta').click();

    // there is no other account, so the origin stays empty and the destination is the short one
    await expect(page).toHaveURL(/destinationAccountId=/);
    const destination = current(page).locator('li').filter({ hasText: 'Conta de Destino' }).first();
    await expect(destination).toContainText('Conta do banco');
    await expect(current(page).locator('li').filter({ hasText: 'Conta de Origem' }).first()).not.toContainText('Conta do banco');
});
