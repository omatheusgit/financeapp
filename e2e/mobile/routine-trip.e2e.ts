// A trip on the phone: create it, spend on it, check the month limit is untouched, then delete it.
import type { Page } from '@playwright/test';
import { expect, money, test } from '../fixtures.ts';
import { onboard, signUp, typeOnPad } from './app.ts';

const TRIP = 'Praia de teste';

const current = (page: Page) => page.locator('.page-current');
const popup = (page: Page) => page.locator('.popup.modal-in');
const field = (page: Page, label: string) => popup(page).locator('li').filter({ hasText: label }).locator('input, select').first();

async function plan(page: Page, name: string): Promise<void> {
    await page.goto('/mobile');
    await expect(current(page)).toContainText('Saldo das contas');
    await page.getByRole('link', { name: 'Planejar', exact: true }).click();
    await current(page).getByRole('link', { name }).first().click();
    await expect(current(page).locator('.navbar .title').first()).toContainText(name);
}

test('a trip on the phone: budget, expense apart from the month, delete', async ({ page }) => {
    test.setTimeout(180_000);

    await test.step('signs up and sets a monthly limit', async () => {
        await signUp(page);
        await onboard(page, 'Conta do banco', '2000');
        await plan(page, 'Limites');
        await page.getByRole('link', { name: 'Novo limite' }).click();
        await field(page, 'Categoria').selectOption({ label: 'Alimentação' });
        await field(page, 'Limite por mês').fill('600');
        await popup(page).getByRole('link', { name: 'Salvar' }).click();
        await expect(popup(page)).toHaveCount(0);
    });

    await test.step('creates the trip', async () => {
        await plan(page, 'Viagens');
        await page.getByRole('link', { name: 'Nova viagem' }).click();
        await field(page, 'Nome da viagem').fill(TRIP);
        await field(page, 'Limite da viagem').fill('500');
        await popup(page).getByRole('link', { name: 'Salvar' }).click();
        await expect(popup(page)).toHaveCount(0);
        await expect(current(page)).toContainText('Acontecendo agora');
    });

    await test.step('spends on the trip from its card', async () => {
        await current(page).getByText('Lançar gasto', { exact: true }).click();
        await expect(page).toHaveURL(/transaction\/add/);
        const form = current(page);
        await expect(form).toContainText(TRIP);
        await typeOnPad(page, form.getByRole('link', { name: /Valor da Saída/ }), '300');
        await form.getByRole('textbox', { name: /descrição/i }).fill('Hotel de teste');
        await form.locator('.navbar a').filter({ hasText: 'checkmark_alt' }).click();
        await expect(page).not.toHaveURL(/transaction\/add/);
        await expect(current(page)).toContainText(money('200,00'));
        await current(page).getByRole('link', { name: new RegExp(TRIP) }).click();
        await expect(popup(page)).toContainText('Hotel de teste');
        await popup(page).getByRole('link', { name: 'Fechar' }).click();
        await expect(popup(page)).toHaveCount(0);
    });

    await test.step('the month limit does not count it', async () => {
        await plan(page, 'Limites');
        await expect(current(page)).toContainText(money('600,00'));
        await expect(current(page)).toContainText('0%');
    });

    await test.step('deletes the trip: the expense counts in the month again', async () => {
        await plan(page, 'Viagens');
        await current(page).getByRole('link', { name: new RegExp(TRIP) }).click();
        await popup(page).getByText('Excluir viagem', { exact: true }).click();
        await page.locator('.dialog.modal-in').getByText('OK', { exact: true }).click();
        await expect(current(page)).toContainText('Nenhuma viagem ainda');
        await plan(page, 'Limites');
        await expect(current(page)).toContainText(money('300,00'));
    });
});
