// Conquistas on the phone: opened from the Menu, with what was reached and what is closest.
import type { Page } from '@playwright/test';
import { expect, money, test } from '../fixtures.ts';
import { onboard, openPlanned, signUp, swipeLeft } from './app.ts';

const current = (page: Page) => page.locator('.page-current');
const popup = (page: Page) => page.locator('.popup.modal-in');

const field = (page: Page, label: string) => popup(page).locator('li').filter({ hasText: label }).locator('input, select').first();

async function save(page: Page): Promise<void> {
    await popup(page).getByRole('link', { name: 'Salvar' }).click();
    await expect(popup(page)).toBeHidden();
}

async function addInstallments(page: Page, name: string, total: string, count: string, due?: { month: string, day: string }): Promise<void> {
    await openPlanned(page, 'Parcelas');
    await current(page).getByRole('link', { name: 'Nova compra parcelada' }).click();
    const form = popup(page);
    await form.getByRole('textbox', { name: /O que você comprou|Geladeira/ }).fill(name);
    await form.locator('input[inputmode=decimal]').fill(total);
    await form.locator('input[min="1"][max="360"]').fill(count);
    await form.locator('select').first().selectOption({ label: 'Banco de teste' });
    await form.locator('a').filter({ hasText: 'Categoria' }).click();
    const picker = page.locator('.sheet-modal.modal-in');
    await picker.getByText('Moradia', { exact: true }).click();
    await picker.getByText('Manutenção', { exact: true }).click();
    await expect(picker).toBeHidden();

    if (due) {
        await form.locator('input[type=month]').fill(due.month);
        await form.locator('input[min="1"][max="31"]').fill(due.day);
    }

    await save(page);
    await expect(current(page)).toContainText(name);
}

test('phone: Conquistas opens from the Menu and starts empty', async ({ page }) => {
    await page.setViewportSize({ width: 360, height: 780 });
    await signUp(page);
    await onboard(page, 'Banco de teste', '1000');

    await openPlanned(page, 'Conquistas');
    await expect(current(page)).toContainText('Sua primeira conquista aparece aqui');
    await expect(current(page).locator('.main-tabbar .tab-link-active')).toContainText('Menu');
    // the screen has its own sleeping piggy, so the loose one steps aside
    await expect(page.locator('.finance-companion')).toBeHidden();

    await current(page).getByRole('button', { name: 'Como funciona: Conquistas' }).click();
    const help = page.locator('.explain-tip-sheet.modal-in');
    await expect(help).toContainText('Gastar não gera conquista.');
    await help.getByText('Fechar').click();
    await expect(help).toBeHidden();

    await current(page).locator('.navbar a.back').click();
    await expect(current(page).locator('a[href="/finance/achievements"]')).toBeVisible();
});

test('phone: a reached goal is listed, explained and closed with "Fechar"', async ({ page }) => {
    await signUp(page);
    await onboard(page, 'Banco de teste', '1000');

    await openPlanned(page, 'Metas');
    await current(page).getByRole('link', { name: 'Nova meta' }).click();
    await field(page, 'Nome da meta').fill('Viagem de teste');
    await field(page, 'Valor da meta').fill('300');
    await save(page);
    await swipeLeft(page, current(page).locator('li.swipeout').filter({ hasText: 'Viagem de teste' }));
    await page.waitForTimeout(600);
    await current(page).locator('.swipeout-actions-right').getByText('Guardar dinheiro', { exact: true }).tap();
    await field(page, 'Valor').fill('300');
    await field(page, 'Onde está o dinheiro?').selectOption({ label: 'Banco de teste' });
    await save(page);
    await expect(page.locator('.finance-celebration')).toBeHidden();
    await addInstallments(page, 'Geladeira de teste', '1200', '12');

    await openPlanned(page, 'Conquistas');
    await expect(current(page)).toContainText('Conquistadas · 1');
    await expect(current(page)).toContainText('Em andamento');
    await expect(current(page)).toContainText('0 de 12 parcelas');

    const row = current(page).locator('.achievements__earned a').filter({ hasText: 'Viagem de teste' });
    const detail = page.locator('.achievements-sheet.modal-in');
    await row.click();
    await expect(detail).toContainText('Meta alcançada');
    await expect(detail).toContainText(/Conquistada em \p{Ll}+ de \d{4}/u);
    await expect(detail).toContainText(money('300,00'));
    await detail.getByText('Fechar', { exact: true }).click();
    await expect(page.locator('.achievements-sheet')).toBeHidden();

    // the eye of the home screen hides the money here too
    await current(page).locator('.main-tabbar').getByRole('link', { name: 'Início' }).click();
    await current(page).getByRole('link', { name: 'Ocultar valores' }).click();
    await openPlanned(page, 'Conquistas');
    await row.click();
    await expect(detail).toContainText('alvo de');
    await expect(detail).not.toContainText(money('300,00'));
    await detail.getByText('Fechar', { exact: true }).click();
    await expect(page.locator('.achievements-sheet')).toBeHidden();
});

test('phone: a purchase just paid off is highlighted as new, once', async ({ page }) => {
    await signUp(page);
    await onboard(page, 'Banco de teste', '1000');

    // due yesterday, so it can be posted now
    const due = new Intl.DateTimeFormat('sv', { timeZone: 'America/Sao_Paulo' }).format(Date.now() - 86400000);
    await addInstallments(page, 'Sofá de teste', '150', '1', { month: due.slice(0, 7), day: String(Number(due.slice(8))) });
    await current(page).getByText('Lançar parcelas vencidas agora').click();
    await expect(current(page)).toContainText('1/1');

    await openPlanned(page, 'Conquistas');
    const fresh = current(page).locator('.achievements__fresh');
    await expect(fresh).toContainText('Compra quitada: Sofá de teste');
    await expect(fresh).toContainText('Nova');
    await expect(current(page).locator('.achievements__freed')).toHaveText(money('150,00'));
    await expect(current(page)).toContainText(/Já quitado: R\$\s150,00/);

    await page.reload();
    await openPlanned(page, 'Conquistas');
    await expect(current(page)).toContainText('Sofá de teste');
    await expect(fresh).toHaveCount(0);
});
