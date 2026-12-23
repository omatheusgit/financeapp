// A trip from the plan to the bill: its expenses add up on their own and stay out of the monthly
// limits, until the trip is deleted.
import type { Page } from '@playwright/test';
import { expect, money, test } from '../fixtures.ts';
import { addMovement, onboard, open, signUp, typeAmount } from './app.ts';

const BANK = 'Conta do banco';
const TRIP = 'Praia de teste';

const main = (page: Page) => page.locator('main');
const card = (page: Page) => main(page).locator('.trip-card').filter({ hasText: TRIP });

async function spendOnTrip(page: Page, amount: string, description: string): Promise<void> {
    await open(page, 'finance/trips');
    await card(page).getByRole('button', { name: 'Lançar gasto' }).click();
    const form = page.getByRole('dialog');
    await expect(form.locator('.v-chip').filter({ hasText: TRIP })).toBeVisible();
    await typeAmount(form.getByRole('textbox', { name: 'Valor da Saída' }), amount);
    await form.getByRole('textbox', { name: 'Descrição' }).fill(description);
    await form.getByRole('button', { name: 'Adicionar', exact: true }).click();
    await expect(form).toBeHidden();
}

async function expectLimitLeft(page: Page, value: string): Promise<void> {
    await open(page, 'finance/limits');
    await expect(main(page)).toContainText(money(value));
}

test('a trip: budget, expenses apart from the month, edit and delete', async ({ page }) => {
    test.setTimeout(180_000);

    await test.step('signs up with an account and a monthly limit', async () => {
        await signUp(page);
        await onboard(page, { accountName: BANK, openingBalance: '2000', limit: { category: 'Alimentação', amount: '600' } });
    });

    await test.step('creates the trip', async () => {
        await open(page, 'finance/trips');
        await page.getByRole('button', { name: 'Nova viagem' }).click();
        const form = page.getByRole('dialog');
        await form.getByRole('textbox', { name: 'Nome da viagem' }).fill(TRIP);
        await typeAmount(form.getByRole('textbox', { name: 'Limite da viagem' }), '500');
        await form.getByRole('button', { name: 'Salvar' }).click();
        await expect(form).toBeHidden();
        await expect(card(page)).toContainText('Acontecendo agora');
    });

    await test.step('spends on the trip: the bank drops, the month limit does not', async () => {
        await spendOnTrip(page, '300', 'Hotel de teste');
        await expect(card(page)).toContainText(money('300,00'));
        await expect(card(page)).toContainText(money('200,00'));
        await expectLimitLeft(page, '600,00');
        await open(page, '');
        await expect(page.getByRole('link', { name: new RegExp(BANK) })).toContainText(money('1.700,00'));
    });

    await test.step('a normal expense counts in the month and not in the trip', async () => {
        await addMovement(page, { type: 'Saída', amount: '100', description: 'Mercado de teste' });
        await expectLimitLeft(page, '500,00');
        await open(page, 'finance/trips');
        await expect(card(page)).toContainText(money('300,00'));
    });

    await test.step('goes over the budget and reads the expenses', async () => {
        await spendOnTrip(page, '250', 'Passeio de teste');
        await expect(card(page)).toContainText(money('550,00'));
        await expect(card(page)).toContainText(money('50,00'));
        await card(page).getByRole('button', { name: 'Gastos (2)' }).click();
        const list = page.getByRole('dialog');
        await expect(list).toContainText('Hotel de teste');
        await expect(list).toContainText('Passeio de teste');
        await expect(list).not.toContainText('Mercado de teste');
        await list.getByRole('button', { name: 'Fechar' }).click();
    });

    await test.step('raises the budget and renames the trip, keeping the expenses', async () => {
        await card(page).getByRole('button', { name: 'Editar' }).click();
        const form = page.getByRole('dialog');
        await form.getByRole('textbox', { name: 'Nome da viagem' }).fill(`${TRIP} 2`);
        await typeAmount(form.getByRole('textbox', { name: 'Limite da viagem' }), '800');
        await form.getByRole('button', { name: 'Salvar' }).click();
        await expect(form).toBeHidden();
        await expect(card(page)).toContainText(`${TRIP} 2`);
        await expect(card(page)).toContainText(money('250,00'));
    });

    await test.step('deletes the trip: the expenses count in the month again', async () => {
        await card(page).getByRole('button', { name: 'Excluir' }).click();
        await page.getByRole('dialog').getByRole('button', { name: 'OK' }).click();
        await expect(main(page)).toContainText('Nenhuma viagem ainda');
        await expectLimitLeft(page, '50,00');
    });
});
