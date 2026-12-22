import { expect, money, test } from '../fixtures.ts';
import { addMovement, onboard, open, signUp } from './app.ts';

test.beforeEach(async ({ page }) => {
    await signUp(page);
    await onboard(page, { accountName: 'Conta do banco', openingBalance: '1000', limit: { category: 'Alimentação', amount: '600' } });
});

test('an expense and an income change the balance, the list, the limit and the report', async ({ page }) => {
    // The category picker starts on the first expense category, the one with the limit.
    await addMovement(page, { type: 'Saída', amount: '42,50', description: 'Mercado de teste' });

    const account = page.getByRole('link', { name: /Conta do banco/ });
    await expect(account).toContainText(money('957,50'));

    await open(page, 'transaction/list?pageType=0&dateType=7');
    await expect(page.getByRole('row').filter({ hasText: 'Mercado de teste' })).toContainText(money('42,50'));

    await open(page, 'finance/limits');
    await expect(page.getByRole('main')).toContainText(money('42,50'));
    await expect(page.getByRole('main')).toContainText(money('557,50'));

    await open(page, 'finance/reports');
    await expect(page.getByRole('row', { name: /^Saídas/ })).toContainText(money('42,50'));

    await addMovement(page, { type: 'Entrada', amount: '500', description: 'Salário de teste', newCategory: 'Freela' });
    await expect(account).toContainText(money('1.457,50'));
});

test('a new user can record an income without creating a category first', async ({ page }) => {
    await addMovement(page, { type: 'Entrada', amount: '500', description: 'Salário de teste' });
    await expect(page.getByRole('link', { name: /Conta do banco/ })).toContainText(money('1.500,00'));
});

test('a category created by typing its name does not get the food icon', async ({ page }) => {
    const created = page.waitForResponse(response => /transaction\/categories\/add(_batch)?\.json/.test(response.url()));
    await addMovement(page, { type: 'Saída', amount: '10', description: 'Aula de teste', newCategory: 'Zumba' });
    const body = JSON.stringify(await (await created).json());
    expect(body).toContain('"name":"Zumba"');
    // 561 is the neutral "shapes" icon (src/lib/finance_category.ts); 1 is food.
    expect(body).toMatch(/"icon":"561"/);
    expect(body).not.toMatch(/"icon":"1"[,}]/);
});
