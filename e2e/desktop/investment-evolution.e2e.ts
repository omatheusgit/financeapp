// The 12-month evolution on "Resumo" (#666, ADR-0047). The first test uses the real server; the
// second answers with fixed, fictitious months, so nothing depends on the day the test runs.
import { expect, money, noteLockedInvestment, test } from '../fixtures.ts';
import { onboard, open, signUp } from './app.ts';

const point = (date: string, value: number | null, invested: number, cdiValue: number | null, ipcaValue: number | null) => ({
    year: Number(date.substring(0, 4)), month: Number(date.substring(5, 7)), date, value, invested, cdiValue, ipcaValue, ipcaPartial: false, missing: []
});

test('a new investment has one month, with the months before it empty', async ({ page }) => {
    await signUp(page);
    await onboard(page, { accountName: 'Conta do banco', openingBalance: '5000' });
    await open(page, 'finance/investments');
    const section = page.getByRole('main').locator('.investment-evolution');
    await expect(page.getByText('Nenhum investimento anotado')).toBeVisible();
    await expect(section).toHaveCount(0);

    await noteLockedInvestment(page, 'Tesouro de teste', 250000);
    await page.getByRole('button', { name: 'Atualizar' }).click();

    await expect(section).toContainText('Evolução em 12 meses');
    await expect(section).toContainText('Por enquanto só há um mês.');
    await expect(section).toContainText('antes do seu primeiro registro');
    await expect(section).toContainText('Tesouro de teste (investimento)');
    await expect(section.locator('canvas')).toBeVisible();
    await expect(section.locator('.evolution-money')).toContainText(money('2.500,00'));
    await expect(section.locator('.evolution-ipca')).toContainText('ainda não há um para comparar');

    // the portfolio keeps only the list
    await open(page, 'finance/investments?pageType=1');
    await expect(page.locator('.holding-row')).toHaveCount(1);
    await expect(section).toHaveCount(0);
});

test('a savings box alone shows the months and today against the CDI and the IPCA', async ({ page }) => {
    await page.route('**/finance/investments/evolution.json', route => route.fulfill({ json: { success: true, result: {
        currency: 'BRL',
        points: [
            point('2029-11-30', 0, 0, 0, 0),
            point('2029-12-31', 100000, 100000, 100000, 100000),
            point('2030-01-31', 150800, 150000, 150900, 150500),
            point('2030-02-15', 151600, 150000, 152000, 151000)
        ],
        accounts: [{ accountId: '1', name: 'Reserva de teste', kind: 'box', since: '2029-12-05', investedKnown: true }],
        cdiThrough: '2030-02-14', ipcaThrough: '2030-01', skippedCurrencies: []
    } } }));
    await signUp(page);
    await onboard(page, { accountName: 'Conta do banco', openingBalance: '5000' });
    await open(page, 'finance/investments');
    const section = page.getByRole('main').locator('.investment-evolution');

    await expect(page.getByText('Nenhum investimento anotado')).toBeVisible();
    await expect(section).toContainText('Reserva de teste (caixinha), desde');
    await expect(section).toContainText('11/29: vazio, antes do seu primeiro registro.');
    await section.getByRole('button', { name: 'Ver os números' }).click();
    await expect(section.getByRole('row').filter({ hasText: '11/29' })).toContainText('sem números');
    await expect(section.getByRole('row').filter({ hasText: '01/30' })).toContainText(money('1.508,00'));

    const compare = section.locator('.evolution-compare');
    await expect(compare.locator('.evolution-money')).toContainText(money('1.516,00'));
    await expect(compare.locator('.evolution-cdi')).toContainText('antes do imposto');
    await expect(compare.locator('.evolution-cdi')).toContainText(/Você tem R\$\s4,00 a menos/);
    await expect(compare.locator('.evolution-ipca')).toContainText(/Você tem R\$\s6,00 a mais/);
    await expect(compare).toContainText('ganha da inflação, mas está abaixo do que daria 100% do CDI.');

    await section.getByRole('button', { name: 'Como funciona: Rendimento comparado' }).click();
    await expect(page.getByRole('note')).toContainText('antes do Imposto de Renda');
});
