import type { Page } from '@playwright/test';
import { expect, money, test } from '../fixtures.ts';
import { addExpense, onboard, openPlanned, saveMovement, signUp, typeOnPad } from './app.ts';

test.beforeEach(async ({ page }) => {
    await signUp(page);
    await onboard(page, 'Conta do banco', '1000');
});

const current = (page: Page) => page.locator('.page-current');

// Page transitions take a moment: wait for the new screen's title before the next tap.
async function arrive(page: Page, title: string): Promise<void> {
    await expect(current(page).locator('.navbar .title, .navbar .destination-title').first()).toContainText(title);
}

async function back(page: Page): Promise<void> {
    await current(page).locator('.navbar a.back').click();
}

test('an expense typed on the number pad changes the balance and the list', async ({ page }) => {
    await addExpense(page, '42', 'Mercado de teste');
    const account = current(page).locator('.home-account-row').filter({ hasText: 'Conta do banco' });
    await expect(account).toContainText(money('958,00'));

    await bar(page, 'Movimentações').click();
    await expect(current(page)).toContainText('Mercado de teste');
    await expect(current(page)).toContainText(money('42,00'));
});

const bar = (page: Page, name: string) => current(page).getByRole('link', { name, exact: true });

async function expectActive(page: Page, name: string): Promise<void> {
    await expect(current(page).locator('.main-tabbar .tab-link-active')).toContainText(name);
}

test('the bottom bar goes between its screens without stacking them', async ({ page }) => {
    await bar(page, 'Guardar').click();
    await arrive(page, 'Guardar');
    await expectActive(page, 'Guardar');
    await expect(current(page).locator('.navbar a.back')).toHaveCount(0);

    await bar(page, 'Menu').click();
    await arrive(page, 'Menu');
    await expectActive(page, 'Menu');
    await expect(current(page).locator('.navbar a.back')).toHaveCount(0);

    await bar(page, 'Início').click();
    await expect(current(page)).toContainText('Saldo das contas');

    await bar(page, 'Movimentações').click();
    await arrive(page, 'Movimentações');
    await expectActive(page, 'Movimentações');
    await expect(current(page).locator('.navbar a.back')).toHaveCount(0);
    await bar(page, 'Início').click();
    await expect(current(page)).toContainText('Saldo das contas');
});

// Screen -> its address, the bar item that leads to it and the title of its section.
const planning: [string, string, string, string][] = [
    ['Contas a pagar', 'finance/bills', 'Menu', 'Contas a pagar'],
    ['Parcelas', 'finance/installments', 'Menu', 'Contas a pagar'],
    ['Assinaturas', 'finance/subscriptions', 'Menu', 'Contas a pagar'],
    ['Limites', 'finance/limits', 'Menu', 'Limites de gastos'],
    ['Viagens', 'finance/trips', 'Menu', 'Limites de gastos'],
    ['Metas', 'finance/goals', 'Guardar', 'Guardar'],
    ['Caixinhas', 'finance/savings', 'Guardar', 'Guardar'],
    ['Patrimônio', 'finance/net-worth', 'Menu', 'Bancos e cartões'],
    ['Relatórios', 'finance/reports', 'Menu', 'Relatórios'],
    ['Projeção', 'finance/projection', 'Menu', 'Relatórios']
];

test('every section screen opens with the bar and returns one step', async ({ page }) => {
    for (const [name, route, group, title] of planning) {
        await test.step(name, async () => {
            await openPlanned(page, name);
            await expect(page).toHaveURL(new RegExp(route));
            await arrive(page, title);
            await expectActive(page, group);
            // Switching tabs replaces the screen, so one step back is always the bar item.
            // "Guardar" is a bar screen, without a back arrow: the phone's own back still returns to the Menu.
            if (group === 'Guardar') {
                await expect(current(page).locator('.navbar a.back')).toHaveCount(0);
                await page.goBack();
            } else {
                await back(page);
            }

            await arrive(page, 'Menu');
        });
    }
});

test('a movement is not saved until a category is picked', async ({ page }) => {
    await bar(page, 'Nova movimentação').click();
    // Everything needed to save is on the screen, without scrolling.
    await expect(current(page).locator('.quick-entry-save')).toBeInViewport({ ratio: 1 });
    await expect(current(page).locator('.quick-entry-category').filter({ hasText: 'Mercado' })).toBeInViewport({ ratio: 1 });
    await typeOnPad(page, '10+5');
    await current(page).locator('.quick-entry-save').click();
    await expect(current(page)).toContainText('Escolha uma categoria');
    await current(page).locator('.quick-entry-category').filter({ hasText: 'Mercado' }).click();
    await saveMovement(page);
    await expect(current(page).locator('.home-account-row').filter({ hasText: 'Conta do banco' })).toContainText(money('985,00'));
});

test('the movement tabs switch between list, calendar and review', async ({ page }) => {
    await addExpense(page, '42', 'Mercado de teste');
    await bar(page, 'Movimentações').click();
    const tabs = current(page).locator('.section-tabs');
    const active = current(page).locator('.section-tab-active');
    await expect(current(page)).toContainText(/Saiu\s*R\$\s42,00/);

    await tabs.getByRole('link', { name: 'Calendário' }).click();
    await expect(active).toContainText('Calendário');
    await expect(current(page)).toContainText('Mercado de teste');

    await tabs.getByRole('link', { name: 'Revisar' }).click();
    await expect(page).toHaveURL(/finance\/review/);
    await expectActive(page, 'Movimentações');

    await current(page).locator('.section-tabs').getByRole('link', { name: 'Lista' }).click();
    await expect(active).toContainText('Lista');
    await expect(current(page)).toContainText('Mercado de teste');
});

test('the filter sheet narrows the list and clears', async ({ page }) => {
    await addExpense(page, '42', 'Mercado de teste');
    await bar(page, 'Movimentações').click();
    await current(page).getByRole('link', { name: 'Filtros' }).click();
    const sheet = page.locator('.filter-sheet.modal-in');
    await sheet.getByRole('link', { name: /Tipo/ }).click();
    await page.locator('.type-popover-menu.modal-in').getByText('Entrada', { exact: true }).click();
    await sheet.getByText('Ver resultados: 0').click();
    await expect(current(page)).not.toContainText('Mercado de teste');

    await current(page).getByRole('link', { name: 'Filtros 1' }).click();
    await sheet.getByRole('link', { name: 'Limpar' }).click();
    await sheet.getByText(/Ver resultados/).click();
    await expect(current(page)).toContainText('Mercado de teste');
});

test('the browser back button leaves a screen without leaving the app', async ({ page }) => {
    await openPlanned(page, 'Metas');
    await arrive(page, 'Guardar');
    await page.goBack();
    await arrive(page, 'Menu');
});

test('a block removed in "Personalizar" leaves the home and can be added again', async ({ page }) => {
    await current(page).locator('.home-customize-button').click();
    await current(page).getByRole('link', { name: 'Remover Limites' }).click();
    await current(page).getByRole('link', { name: 'Salvar' }).click();
    await expect(current(page)).toContainText('Saldo das contas');
    await expect(current(page).locator('.category-limits-widget')).toHaveCount(0);

    await current(page).locator('.home-customize-button').click();
    await current(page).getByRole('link', { name: 'Adicionar Limites' }).click();
    await current(page).getByRole('link', { name: 'Salvar' }).click();
    await expect(current(page).locator('.category-limits-widget')).toHaveCount(1);
});
