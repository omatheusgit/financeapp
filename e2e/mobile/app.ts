// Page actions of the mobile app, written the way a person taps through it.
import type { Locator, Page } from '@playwright/test';
import { PASSWORD, expect, newUsername } from '../fixtures.ts';

export async function signUp(page: Page): Promise<void> {
    const username = newUsername();
    await page.goto('/mobile');
    await page.getByRole('link', { name: 'Criar uma conta' }).click();
    const form = page.locator('.page-current');
    await form.locator('input[type=text]').first().fill(username);
    await form.locator('input[type=password]').nth(0).fill(PASSWORD);
    await form.locator('input[type=password]').nth(1).fill(PASSWORD);
    await form.locator('input[type=email]').fill(`${username}@example.com`);
    await form.locator('.navbar a').filter({ hasText: 'checkmark_alt' }).click();
    await expect(page.getByText('Crie sua primeira conta').first()).toBeVisible();
}

export async function onboard(page: Page, accountName: string, openingBalance: string): Promise<void> {
    await page.getByRole('textbox', { name: 'Ex.: Conta do banco' }).fill(accountName);
    const balance = page.getByRole('textbox', { name: '0,00' });
    await balance.fill(openingBalance);
    await balance.press('Tab');
    await page.getByRole('link', { name: 'Continuar' }).click();

    // The categories step only shows to a user who has none yet.
    const categories = page.getByText('Escolha suas categorias de gasto').first();
    const limitAndGoal = page.getByText('Um limite e uma meta').first();
    await expect(categories.or(limitAndGoal).first()).toBeVisible();

    if (await categories.isVisible()) {
        await page.getByRole('link', { name: 'Continuar' }).click();
        await expect(limitAndGoal).toBeVisible();
    }

    await page.getByRole('link', { name: 'Pular' }).click();
    await expect(limitAndGoal).toBeHidden();
    // A new user is then offered the guided tour (tour.e2e.ts takes it).
    await page.getByRole('button', { name: 'Agora não' }).click();
    // The opening balance is dated "now" and the server refuses an entry dated before it, so an
    // entry typed within the same second fails.
    await page.waitForTimeout(1100);
}

// Amounts are typed on the app's own number pad, which a new movement shows right away.
export async function typeOnPad(page: Page, digits: string): Promise<void> {
    const pad = page.locator('.page-current .amount-pad');

    for (const key of digits) {
        await pad.getByRole('button', { name: key, exact: true }).click();
    }
}

export async function saveMovement(page: Page): Promise<void> {
    await page.locator('.page-current .quick-entry-save').click();
    await expect(page).not.toHaveURL(/transaction\/(add|edit)/);
}

// The bottom bar button, the amount, the category, then "Salvar".
export async function addMovement(page: Page, type: 'Saída' | 'Entrada', digits: string, description: string): Promise<void> {
    await page.locator('.page-current').getByRole('link', { name: 'Nova movimentação' }).click();
    const form = page.locator('.page-current');

    if (type === 'Entrada') {
        await form.locator('.quick-entry-type').getByText(type, { exact: true }).click();
    }

    await typeOnPad(page, digits);
    await form.locator('.quick-entry-category').filter({ hasText: type === 'Entrada' ? 'Salário' : 'Mercado' }).first().click();
    await form.getByRole('textbox', { name: /descrição/i }).fill(description);
    await saveMovement(page);
}

export function addExpense(page: Page, digits: string, description: string): Promise<void> {
    return addMovement(page, 'Saída', digits, description);
}

// A finger swipe to the left, which is how a row shows "Editar" and the trash button.
export async function swipeLeft(page: Page, row: Locator): Promise<void> {
    await row.scrollIntoViewIfNeeded();
    const box = await row.boundingBox();

    if (!box) {
        throw new Error('the row to swipe is not on screen');
    }

    const touch = await page.context().newCDPSession(page);
    const y = box.y + box.height / 2;
    const start = box.x + box.width * 0.9;
    await touch.send('Input.dispatchTouchEvent', { type: 'touchStart', touchPoints: [{ x: start, y }] });

    for (let step = 1; step <= 10; step++) {
        await touch.send('Input.dispatchTouchEvent', { type: 'touchMove', touchPoints: [{ x: start - step * box.width * 0.07, y }] });
        await page.waitForTimeout(16);
    }

    await touch.send('Input.dispatchTouchEvent', { type: 'touchEnd', touchPoints: [] });
    await touch.detach();
}

// Screens reached through a tab: screen -> the entry of its section.
const TABS: Record<string, string> = {
    'Parcelas': 'Contas a pagar',
    'Assinaturas': 'Contas a pagar',
    'Me devem': 'Contas a pagar',
    'Viagens': 'Limites',
    'Metas': 'Metas e caixinhas',
    'Caixinhas': 'Metas e caixinhas',
    'Patrimônio': 'Bancos e cartões',
    'Projeção': 'Relatórios'
};

// The address behind each entry. Their icons are part of the link's name, so tap by address.
const ENTRIES: Record<string, string> = {
    'Contas a pagar': '/finance/bills',
    'Limites': '/finance/limits',
    'Metas e caixinhas': '/finance/goals',
    'Bancos e cartões': '/account/list',
    'Relatórios': '/finance/reports'
};

// Banks and cards and the reports are under "Mais"; the rest of the sections under "Planejar".
const UNDER_MORE = ['Bancos e cartões', 'Relatórios'];

// Opens a screen from the bottom bar: the entry of its section, then the tab when it is not the first.
export async function openPlanned(page: Page, name: string): Promise<void> {
    const current = page.locator('.page-current');
    const entry = TABS[name] ?? name;
    const group = UNDER_MORE.includes(entry) ? 'Mais' : 'Planejar';
    await current.getByRole('link', { name: group, exact: true }).click();
    await expect(current.locator(`a[href="${ENTRIES[entry]}"]`)).toBeVisible();
    await current.locator(`a[href="${ENTRIES[entry]}"]`).click();

    if (entry !== name && name !== 'Metas') {
        await expect(current.locator('.section-tabs')).toBeVisible();
        await current.locator('.section-tabs').getByRole('link', { name, exact: true }).click();
    }
}
