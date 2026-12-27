import { expect, test } from '../fixtures.ts';
import { addMovement, onboard, open, signUp } from './app.ts';

test('another month replaces the report in place, without filling the bars again', async ({ page }) => {
    await signUp(page);
    await onboard(page, { accountName: 'Conta do banco', openingBalance: '1000' });
    await addMovement(page, { type: 'Saída', amount: '250', description: 'Mercado' });
    await open(page, 'finance/reports');

    const report = page.getByRole('main').locator('.reports-flow');
    await expect(report.locator('.reports-spending-row')).toHaveCount(1);
    await expect(page.locator('.reports-grown')).toBeVisible();

    await page.getByRole('button', { name: 'Mês anterior' }).click();
    await expect(report).toContainText('Nenhum gasto neste mês');
    await page.getByRole('button', { name: 'Próximo mês' }).click();
    await expect(report.locator('.reports-spending-row')).toHaveCount(1);

    const running = await report.evaluate(element => element.getAnimations({ subtree: true })
        .filter(a => (a as CSSAnimation).animationName === 'ebk-grow-x').length);
    expect(running).toBe(0);
});
