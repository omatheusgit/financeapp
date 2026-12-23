import type { Page } from '@playwright/test';
import { expect, money, test } from '../fixtures.ts';
import { addExpense, onboard, openPlanned, signUp } from './app.ts';

test.beforeEach(async ({ page }) => {
    await signUp(page);
    await onboard(page, 'Conta do banco', '1000');
});

const current = (page: Page) => page.locator('.page-current');

// Page transitions take a moment: wait for the new screen's title before the next tap.
async function arrive(page: Page, title: string): Promise<void> {
    await expect(current(page).locator('.navbar .title').first()).toContainText(title);
}

async function back(page: Page): Promise<void> {
    await current(page).locator('.navbar a.back').click();
}

test('an expense typed on the number pad changes the balance and the list', async ({ page }) => {
    await addExpense(page, '42', 'Mercado de teste');
    const account = current(page).getByRole('link', { name: /Conta do banco/ });
    await expect(account).toContainText(money('958,00'));

    await page.getByRole('link', { name: 'Movimentações' }).click();
    await expect(current(page)).toContainText('Mercado de teste');
    await expect(current(page)).toContainText(money('42,00'));
});

test('the bottom bar and the back button of each screen work', async ({ page }) => {
    for (const tab of ['Movimentações', 'Planejar', 'Mais', 'Estatísticas']) {
        await test.step(tab, async () => {
            const home = page.url();
            await page.getByRole('link', { name: tab, exact: true }).click();
            await expect(page).not.toHaveURL(home);
            await back(page);
            await expect(page.getByRole('link', { name: 'Nova movimentação' })).toBeVisible();
        });
    }
});

// Screen -> its address. Each is reached through "Planejar", some through a tab of their section.
const planning: [string, string][] = [
    ['Contas e faturas', 'finance/bills'],
    ['Parcelas', 'finance/installments'],
    ['Assinaturas', 'finance/subscriptions'],
    ['Limites', 'finance/limits'],
    ['Viagens', 'finance/trips'],
    ['Metas', 'finance/goals'],
    ['Caixinhas', 'finance/savings'],
    ['Patrimônio', 'finance/net-worth'],
    ['Relatórios', 'finance/reports'],
    ['Projeção', 'finance/projection']
];

test('every planning screen opens and returns', async ({ page }) => {
    await page.getByRole('link', { name: 'Planejar', exact: true }).click();

    for (const [name, route] of planning) {
        await test.step(name, async () => {
            await openPlanned(page, name);
            await expect(page).toHaveURL(new RegExp(route));
            await arrive(page, name);
            // Switching tabs replaces the screen, so one step back is always "Planejar".
            await back(page);
            await arrive(page, 'Planejamento');
        });
    }
});

test('the review queue opens from the movements list', async ({ page }) => {
    await page.getByRole('link', { name: 'Movimentações' }).click();
    await current(page).getByRole('link', { name: 'Revisar' }).click();
    await arrive(page, 'Revisar');
});

test('the browser back button leaves a screen without leaving the app', async ({ page }) => {
    await page.getByRole('link', { name: 'Planejar', exact: true }).click();
    await arrive(page, 'Planejamento');
    await openPlanned(page, 'Metas');
    await arrive(page, 'Metas');
    await page.goBack();
    await arrive(page, 'Planejamento');
    await page.goBack();
    await expect(page.getByRole('link', { name: 'Nova movimentação' })).toBeVisible();
});
