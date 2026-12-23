import { expect, money, test } from '../fixtures.ts';
import { addExpense, onboard, signUp } from './app.ts';

test.beforeEach(async ({ page }) => {
    await signUp(page);
    await onboard(page, 'Conta do banco', '1000');
});

test('expenses typed without a connection are sent when it returns, and one can be discarded', async ({ page, context }) => {
    await context.setOffline(true);
    await addExpense(page, '42', 'Mercado sem rede');
    await addExpense(page, '7', 'Engano');

    await page.getByRole('button', { name: 'Lançamentos aguardando envio: 2' }).click();
    const panel = page.getByRole('dialog').filter({ hasText: 'Lançamentos guardados' });
    const mistake = panel.getByRole('listitem').filter({ hasText: 'Engano' });
    await mistake.getByRole('button', { name: 'Descartar' }).click();
    await mistake.getByRole('button', { name: 'Toque de novo para descartar' }).click();
    await expect(panel.getByRole('listitem')).toHaveCount(1);
    await panel.getByRole('button', { name: 'Fechar' }).click();

    await context.setOffline(false);
    await expect(page.getByRole('button', { name: 'Lançamentos enviados: 1' })).toBeVisible();
    await page.locator('.page-current').getByRole('link', { name: 'Movimentações' }).click();
    const list = page.locator('.page-current');
    await expect(list).toContainText('Mercado sem rede');
    await expect(list).toContainText(money('42,00'));
    await expect(list).not.toContainText('Engano');
});
