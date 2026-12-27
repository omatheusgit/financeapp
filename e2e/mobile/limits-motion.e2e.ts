import { expect, money, test } from '../fixtures.ts';
import { addExpense, onboard, openPlanned, signUp } from './app.ts';

test('phone: the limit over its amount comes first, and editing does not fill the bars again', async ({ page }) => {
    const current = page.locator('.page-current');
    const popup = page.locator('.popup.modal-in');
    const rows = current.locator('.limits-row');

    await signUp(page);
    await onboard(page, 'Banco de teste', '1000');
    await addExpense(page, '80', 'Mercado de teste');
    await openPlanned(page, 'Limites');

    for (const [category, amount] of [['Contas da casa', '500'], ['Alimentação', '50']]) {
        await current.getByRole('link', { name: 'Novo limite' }).click();
        await popup.locator('select').selectOption({ label: category! });
        await popup.locator('input[type=text]').fill(amount!);
        await popup.getByRole('link', { name: 'Salvar' }).click();
        await expect(popup).toBeHidden();
    }

    await expect(rows).toHaveText([/Alimentação/, /Contas da casa/]);
    await expect(current.locator('.limits-grown')).toBeVisible();

    await rows.first().getByText('Alimentação').click();
    await popup.locator('input[type=text]').fill('2000');
    await popup.getByRole('link', { name: 'Salvar' }).click();
    await expect(popup).toBeHidden();

    await expect(rows).toHaveText([/Alimentação/, /Contas da casa/]);
    await expect(rows.filter({ hasText: 'Alimentação' })).toContainText(money('2.000,00'));
    const filling = await current.locator('.limits-list').evaluate(list => list
        .getAnimations({ subtree: true }).filter(a => (a as CSSAnimation).animationName === 'ebk-fill').length);
    expect(filling).toBe(0);
});
