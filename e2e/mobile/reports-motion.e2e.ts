import { expect, money, test } from '../fixtures.ts';
import { addExpense, onboard, openPlanned, signUp } from './app.ts';

test('phone: the reports fill the bars once and another month does not fill them again', async ({ page }) => {
    const current = page.locator('.page-current');
    const list = current.locator('.reports-flow-list');
    const row = list.locator('.reports-flow-row');
    const filling = () => list.evaluate(element => element
        .getAnimations({ subtree: true }).filter(a => (a as CSSAnimation).animationName === 'ebk-fill').length);

    await signUp(page);
    await onboard(page, 'Banco de teste', '1000');
    await addExpense(page, '80', 'Mercado de teste');
    await openPlanned(page, 'Relatórios');

    await expect(row).toContainText(money('80,00'));
    await expect(current.locator('.reports-flow-list.reports-grown')).toBeVisible();

    await current.getByRole('link', { name: 'Mês anterior' }).click();
    await expect(list).toContainText('Nenhum gasto neste mês.');
    await current.getByRole('link', { name: 'Próximo mês' }).click();
    await expect(row).toContainText(money('80,00'));
    expect(await filling()).toBe(0);

    // what "Comparar dias" answered is now asked in "Monte o seu"
    const builder = current.locator('.report-builder-mobile');
    await builder.getByRole('button', { name: 'Por dia da semana' }).click();
    await expect(builder.locator('.report-builder-bars li')).not.toHaveCount(0);
});
