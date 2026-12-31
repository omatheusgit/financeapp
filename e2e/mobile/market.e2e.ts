// The "Mercado" view of the investments on the phone (#629). Both answers are fictitious: the rates
// job of the test server may or may not have reached the Central Bank, and the sums are tested there.
import { expect, money, test } from '../fixtures.ts';
import { onboard, openPlanned, signUp } from './app.ts';

test('phone: official rates with their date and two offers compared', async ({ page }) => {
    await page.setViewportSize({ width: 360, height: 780 });
    await page.route('**/finance/investments/market.json', route => route.fulfill({ json: { success: true, result: { rates: [
        { key: 'selic', valueE8: 1000000000, date: '2027-01-04' },
        { key: 'ipca12m', valueE8: 400000000, date: '2026-12-01' }
    ] } } }));
    await page.route('**/finance/investments/compare.json*', route => route.fulfill({ json: { success: true, result: {
        cdiYearE8: 990000000, cdiDate: '2027-01-04', issueDate: '2027-01-05',
        cdb: { gross: 108900, iof: 0, ir: 19058, irRateBp: 1750, iofPercent: 0, yield: 89842, total: 1089842 },
        lci: { gross: 89100, iof: 0, ir: 4455, irRateBp: 500, iofPercent: 0, yield: 84645, total: 1084645 }
    } } }));
    await signUp(page);
    await onboard(page, 'Conta do banco', '5000');
    const screen = page.locator('.page-current');

    await openPlanned(page, 'Investimentos');
    await screen.locator('.section-tabs').getByRole('link', { name: 'Mercado', exact: true }).click();
    await expect(screen.getByText('10,00% ao ano')).toBeVisible();
    await expect(screen.getByText('até 12/2026')).toBeVisible();

    const field = (label: string) => screen.locator('li').filter({ hasText: label }).locator('input');
    await field('Quanto você aplicaria').fill('10.000');
    await field('Por quantos dias').fill('365');
    await field('CDB (% do CDI)').fill('110');
    await field('LCI ou LCA (% do CDI)').fill('90');
    await screen.getByRole('button', { name: 'Calcular' }).click();
    await expect(screen.getByText(money('10.898,42'))).toBeVisible();
    await expect(screen.getByText(/o CDB deixa R\$\s51,97 a mais/)).toBeVisible();

    // nothing is cut on a narrow phone
    await page.screenshot({ path: 'test-results/shots/mobile-market.png', fullPage: true });
    await screen.locator('.page-content.ptr-content').evaluate(element => element.scrollTo(0, element.scrollHeight));
    await page.screenshot({ path: 'test-results/shots/mobile-market-bottom.png' });
});
