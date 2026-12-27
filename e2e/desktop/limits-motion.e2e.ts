import { expect, test } from '../fixtures.ts';
import { onboard, open, openSelect, selectCategory, signUp, typeAmount } from './app.ts';

test('the limit over its amount comes first, and editing does not fill the bars again', async ({ page }) => {
    await signUp(page);
    await onboard(page, { accountName: 'Conta do banco', openingBalance: '1000' });
    await open(page, '');
    await page.getByRole('button', { name: 'Adicionar gasto' }).click();
    const expense = page.getByRole('dialog');
    await typeAmount(expense.getByRole('textbox', { name: 'Valor da Saída' }), '80');
    await selectCategory(page, expense, 'Categoria', 'Alimentação', 'Mercado');
    await expense.getByRole('button', { name: 'Adicionar', exact: true }).click();
    await expect(expense).toBeHidden();
    await open(page, 'finance/limits');

    for (const [category, amount] of [['Contas da casa', '500'], ['Alimentação', '50']]) {
        await page.getByRole('button', { name: 'Novo limite' }).click();
        const form = page.getByRole('dialog');
        await openSelect(page, form, 'Categoria');
        await page.getByRole('option', { name: category, exact: true }).click();
        await typeAmount(form.getByRole('textbox', { name: 'Limite por mês' }), amount!);
        await form.getByRole('button', { name: 'Salvar' }).click();
        await expect(form).toBeHidden();
    }

    const cards = page.getByRole('main').locator('.limits-card');
    await expect(cards).toHaveText([/Alimentação/, /Contas da casa/]);
    await expect(page.locator('.limits-grown')).toBeVisible();

    await cards.first().getByRole('button', { name: 'Editar' }).click();
    const form = page.getByRole('dialog');
    await typeAmount(form.getByRole('textbox', { name: 'Limite por mês' }), '2000');
    await form.getByRole('button', { name: 'Salvar' }).click();
    await expect(form).toBeHidden();

    await expect(cards).toHaveText([/Alimentação/, /Contas da casa/]);
    await expect(cards.filter({ hasText: 'Alimentação' })).toContainText(/R\$\s80,00 \/ R\$\s2\.000,00/);
    const running = await cards.first().evaluate(card => card.closest('.v-row')!
        .getAnimations({ subtree: true }).filter(a => (a as CSSAnimation).animationName === 'ebk-grow-x').length);
    expect(running).toBe(0);
});
