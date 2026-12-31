// Official rates and the CDB x LCI calculator (#629). The rates job of the test server may or may not
// have reached the Central Bank, so both answers are fictitious; the sums are tested on the server.
import { type Page } from '@playwright/test';
import { expect, money, test } from '../fixtures.ts';
import { onboard, signUp } from './app.ts';

async function fillOffers(page: Page): Promise<void> {
    const main = page.getByRole('main');
    await main.getByRole('textbox', { name: 'Quanto você aplicaria' }).fill('10.000');
    await main.getByRole('textbox', { name: 'Por quantos dias' }).fill('365');
    await main.getByRole('textbox', { name: 'CDB' }).fill('110');
    await main.getByRole('textbox', { name: 'LCI ou LCA' }).fill('90');
}

test('the market tab says when there is no rate yet, then shows rates and compares two offers', async ({ page }) => {
    await signUp(page);
    await onboard(page, { accountName: 'Conta do banco', openingBalance: '5000' });
    const main = page.getByRole('main');

    await page.route('**/finance/investments/market.json', route => route.fulfill({ json: { success: true, result: { rates: [] } } }));
    await page.route('**/finance/investments/compare.json*', route => route.fulfill({ status: 400, json: {
        success: false, errorCode: 292005, errorMessage: 'official CDI rate is not available yet'
    } }));

    await page.getByRole('navigation', { name: 'Menu principal' }).getByRole('link', { name: 'Investimentos', exact: true }).click();
    await main.getByRole('link', { name: 'Mercado', exact: true }).click();
    await expect(main.getByText('As taxas oficiais ainda não chegaram.')).toBeVisible();

    await expect(main.getByRole('button', { name: 'Calcular' })).toBeDisabled();
    await fillOffers(page);
    await main.getByRole('button', { name: 'Calcular' }).click();
    await expect(page.getByText('A taxa oficial do CDI ainda não chegou.')).toBeVisible();

    await page.route('**/finance/investments/market.json', route => route.fulfill({ json: { success: true, result: { rates: [
        { key: 'selic', valueE8: 1000000000, date: '2027-01-04' },
        { key: 'cdi', valueE8: 990000000, date: '2027-01-04' }
    ] } } }));
    await page.route('**/finance/investments/compare.json*', route => route.fulfill({ json: { success: true, result: {
        cdiYearE8: 990000000, cdiDate: '2027-01-04', issueDate: '2027-01-05',
        cdb: { gross: 108900, iof: 0, ir: 19058, irRateBp: 1750, iofPercent: 0, yield: 89842, total: 1089842 },
        lci: { gross: 89100, iof: 0, ir: 4455, irRateBp: 500, iofPercent: 0, yield: 84645, total: 1084645 }
    } } }));

    await page.getByRole('button', { name: 'Atualizar' }).click();
    await expect(main.getByText('Selic meta')).toBeVisible();
    await expect(main.getByText('10,00% ao ano')).toBeVisible();

    await fillOffers(page);
    await main.getByRole('button', { name: 'Calcular' }).click();
    await expect(main.getByText(money('10.898,42'))).toBeVisible();
    await expect(main.getByText(money('10.846,45'))).toBeVisible();
    await expect(main.getByText(/o CDB deixa R\$\s51,97 a mais/)).toBeVisible();

    // a changed number takes the old result away
    await main.getByRole('textbox', { name: 'CDB' }).fill('100');
    await expect(main.getByText(money('10.898,42'))).toBeHidden();
});
