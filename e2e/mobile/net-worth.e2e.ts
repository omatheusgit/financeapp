import { money, noteLockedInvestment, test, expect } from '../fixtures.ts';
import { onboard, openPlanned, signUp } from './app.ts';

test('phone: the net worth says how much is available and how much is locked', async ({ page }) => {
    const current = page.locator('.page-current');
    const parts = /Disponível\s*R\$\s1\.000,00\s*Preso ou oscila\s*R\$\s2\.500,00/;

    await signUp(page);
    await onboard(page, 'Banco de teste', '1000');
    await noteLockedInvestment(page, 'Tesouro de teste', 250000);
    await page.reload();

    await openPlanned(page, 'Patrimônio');
    await expect(current.locator('.networth-summary')).toContainText(money('3.500,00'));
    await expect(current.locator('.net-worth-split')).toContainText(parts);
    await page.screenshot({ path: 'test-results/shots/mobile-net-worth-split.png' });

    await current.locator('.net-worth-split .explain-tip').click();
    await expect(page.getByText('As duas somadas dão o patrimônio')).toBeVisible();
    await page.screenshot({ path: 'test-results/shots/mobile-net-worth-explain.png' });
    await page.locator('.explain-tip-sheet.modal-in').getByRole('button', { name: 'Fechar' }).or(page.locator('.explain-tip-sheet.modal-in').getByText('Fechar')).first().click();

    await current.locator('.section-tabs').getByRole('link', { name: 'Saldos', exact: true }).click();
    await expect(current.locator('.account-net-worth .net-worth-split')).toContainText(parts);
    await page.screenshot({ path: 'test-results/shots/mobile-accounts-split.png' });

    // The home block with the net worth, which the person adds, splits it the same way.
    await current.getByRole('link', { name: 'Início', exact: true }).click();
    await current.locator('.home-customize-button').click();
    await current.getByRole('link', { name: 'Adicionar Patrimônio' }).click();
    await current.getByRole('link', { name: 'Salvar' }).click();
    const block = current.locator('.account-overview-card');
    await expect(block.locator('.net-worth-split')).toContainText(parts);
    await block.scrollIntoViewIfNeeded();
    await page.screenshot({ path: 'test-results/shots/mobile-home-split.png' });
});
