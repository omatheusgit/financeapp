import { money, noteLockedInvestment, test, expect } from '../fixtures.ts';
import { onboard, open, signUp } from './app.ts';

test('the net worth says how much is available and how much is locked', async ({ page }) => {
    await signUp(page);
    await onboard(page, { accountName: 'Conta do banco', openingBalance: '1000' });

    await open(page, 'finance/net-worth');
    const main = page.locator('main');
    await expect(main).toContainText(money('1.000,00'));
    await expect(main.locator('.net-worth-split')).toHaveCount(0);

    await noteLockedInvestment(page, 'Tesouro de teste', 250000);
    await page.reload();

    const split = main.locator('.net-worth-split');
    await expect(split).toContainText(/Disponível\s*R\$\s1\.000,00\s*Preso ou oscila\s*R\$\s2\.500,00/);
    await expect(main).toContainText(/Patrimônio\s*R\$\s3\.500,00/);
    await split.getByRole('button', { name: /Disponível e preso/ }).click();
    await expect(page.getByText('As duas somadas dão o patrimônio')).toBeVisible();
    await page.keyboard.press('Escape');
    await page.screenshot({ path: 'test-results/shots/desktop-net-worth-split.png' });

    await open(page, 'account/list');
    await expect(split).toContainText(/Disponível\s*R\$\s1\.000,00\s*Preso ou oscila\s*R\$\s2\.500,00/);
});
