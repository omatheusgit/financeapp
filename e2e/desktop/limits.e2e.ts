// Monthly limits on their own: create, spend in a subcategory, go over, correct the amount, look at
// another month and delete.
import type { Page } from '@playwright/test';
import { expect, money, test } from '../fixtures.ts';
import { onboard, open, openSelect, selectCategory, signUp, typeAmount } from './app.ts';

const main = (page: Page) => page.locator('main');
const widget = (page: Page) => page.locator('.overview-dashboard .category-limits-widget');

async function spend(page: Page, amount: string, subcategory: string): Promise<void> {
    await open(page, '');
    await page.getByRole('button', { name: 'Adicionar gasto' }).click();
    const form = page.getByRole('dialog');
    await typeAmount(form.getByRole('textbox', { name: 'Valor da Saída' }), amount);
    await selectCategory(page, form, 'Categoria', 'Alimentação', subcategory);
    await form.getByRole('button', { name: 'Adicionar', exact: true }).click();
    await expect(form).toBeHidden();
}

test('a limit: created, spent, exceeded, raised and deleted', async ({ page }) => {
    await signUp(page);
    await onboard(page, { accountName: 'Conta do banco', openingBalance: '1000' });

    await test.step('creates the limit', async () => {
        await open(page, 'finance/limits');
        await expect(main(page)).toContainText('Nenhum limite neste mês');
        await page.getByRole('button', { name: 'Novo limite' }).click();
        const form = page.getByRole('dialog');
        // The whole category, not one of its subcategories.
        await openSelect(page, form, 'Categoria');
        await page.getByRole('option', { name: 'Alimentação', exact: true }).click();
        await typeAmount(form.getByRole('textbox', { name: 'Limite por mês' }), '200');
        await form.getByRole('button', { name: 'Salvar' }).click();
        await expect(form).toBeHidden();
        await expect(main(page)).toContainText(/R\$\s0,00 \/ R\$\s200,00/);
    });

    await test.step('expenses of two subcategories count in it', async () => {
        await spend(page, '120', 'Mercado');
        await spend(page, '50', 'Delivery');
        await open(page, 'finance/limits');
        await expect(main(page)).toContainText(/R\$\s170,00 \/ R\$\s200,00/);
        await expect(main(page)).toContainText(/Falta\s*R\$\s30,00/);
        await open(page, '');
        await expect(widget(page)).toContainText(/sobra R\$\s30,00/);
    });

    await test.step('goes over, and the dashboard says by how much', async () => {
        await spend(page, '80', 'Restaurante');
        await expect(widget(page)).toContainText(/passou R\$\s50,00/);
        await open(page, 'finance/limits');
        await expect(main(page)).toContainText(/Passou do limite\s*R\$\s50,00/);
    });

    await test.step('raises the amount', async () => {
        await main(page).getByRole('button', { name: 'Editar' }).click();
        const form = page.getByRole('dialog');
        await typeAmount(form.getByRole('textbox', { name: 'Limite por mês' }), '400');
        await form.getByRole('button', { name: 'Salvar' }).click();
        await expect(form).toBeHidden();
        await expect(main(page)).toContainText(/R\$\s250,00 \/ R\$\s400,00/);
        await expect(main(page)).not.toContainText('Passou do limite');
    });

    await test.step('the month before has no limit', async () => {
        await main(page).getByRole('button', { name: 'Mês anterior' }).click();
        await expect(main(page)).toContainText('Nenhum limite neste mês');
        await main(page).getByRole('button', { name: 'Mês atual' }).click();
        await expect(main(page)).toContainText(money('400,00'));
    });

    await test.step('deletes it, and the dashboard forgets it', async () => {
        await main(page).getByRole('button', { name: 'Excluir' }).click();
        await page.getByRole('dialog').getByRole('button', { name: 'OK' }).click();
        await expect(main(page)).toContainText('Nenhum limite neste mês');
        await open(page, '');
        await expect(widget(page)).toContainText('Nenhum limite neste mês');
    });
});
