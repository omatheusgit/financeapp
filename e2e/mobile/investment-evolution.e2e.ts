// The 12-month evolution on the phone "Resumo" (#666, ADR-0047). The first test uses the real
// server; the second answers with fixed, fictitious months, so nothing depends on the current day.
import type { Page } from '@playwright/test';
import { expect, money, noteLockedInvestment, test } from '../fixtures.ts';
import { onboard, openPlanned, signUp } from './app.ts';

const point = (date: string, value: number | null, invested: number, cdiValue: number | null, ipcaValue: number | null) => ({
    year: Number(date.substring(0, 4)), month: Number(date.substring(5, 7)), date, value, invested, cdiValue, ipcaValue, ipcaPartial: false, missing: []
});

async function openInvestments(page: Page) {
    await openPlanned(page, 'Investimentos');
    const screen = page.locator('.page-current');
    await expect(screen).toContainText('Nenhum investimento anotado');
    return screen;
}

// nothing on the screen is wider than the phone
async function expectNoSideScroll(page: Page): Promise<void> {
    const content = page.locator('.page-current > .page-content');
    expect(await content.evaluate(element => element.scrollWidth - element.clientWidth)).toBeLessThanOrEqual(0);
}

test('phone: a new investment has one month, with the months before it empty', async ({ page }) => {
    await page.setViewportSize({ width: 360, height: 780 });
    await signUp(page);
    await onboard(page, 'Conta do banco', '5000');
    let screen = await openInvestments(page);
    let section = screen.locator('.investment-evolution');
    await expect(section).toHaveCount(0);

    await noteLockedInvestment(page, 'Tesouro de teste', 250000);
    // back to the start, so the screen is read again
    await page.goto('/mobile');
    await openPlanned(page, 'Investimentos');
    screen = page.locator('.page-current');
    section = screen.locator('.investment-evolution');

    await expect(section).toContainText('Evolução em 12 meses');
    await expect(section).toContainText('Por enquanto só há um mês.');
    await expect(section).toContainText('antes do seu primeiro registro');
    await expect(section).toContainText('Tesouro de teste (investimento)');
    await expect(section.locator('.evolution-selected')).toContainText(money('2.500,00'));
    await expect(section.locator('.evolution-money')).toContainText(money('2.500,00'));
    await expect(section.locator('.evolution-ipca')).toContainText('ainda não há um para comparar');
    await expectNoSideScroll(page);

    // the portfolio keeps only the list
    await screen.getByText('Carteira', { exact: true }).click();
    await expect(screen.locator('.holding-row')).toHaveCount(1);
    await expect(section).toHaveCount(0);
});

test('phone: a savings box alone shows the months and today against the CDI and the IPCA', async ({ page }) => {
    await page.setViewportSize({ width: 360, height: 780 });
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
    await onboard(page, 'Conta do banco', '5000');
    const screen = await openInvestments(page);
    const section = screen.locator('.investment-evolution');

    await expect(section).toContainText('Reserva de teste (caixinha), desde');
    await expect(section).toContainText('11/29: vazio, antes do seu primeiro registro.');

    const selected = section.locator('.evolution-selected');
    await expect(selected).toContainText('02/30');
    await expect(selected).toContainText(money('1.516,00'));
    await section.getByRole('button', { name: /^01\/30\./ }).click();
    await expect(selected).toContainText(money('1.508,00'));

    await section.getByRole('button', { name: 'Ver os números' }).click();
    await expect(section.locator('.evolution-table-row').filter({ hasText: '11/29' })).toContainText('sem números');
    await expect(section.locator('.evolution-table-row').filter({ hasText: '01/30' })).toContainText(money('1.508,00'));

    const compare = section.locator('.evolution-compare');
    await expect(compare.locator('.evolution-money')).toContainText(money('1.516,00'));
    await expect(compare.locator('.evolution-cdi')).toContainText('antes do imposto');
    await expect(compare.locator('.evolution-cdi')).toContainText(/Você tem R\$\s4,00 a menos/);
    await expect(compare.locator('.evolution-ipca')).toContainText(/Você tem R\$\s6,00 a mais/);
    await expect(compare).toContainText('ganha da inflação, mas está abaixo do que daria 100% do CDI.');
    await expectNoSideScroll(page);

    await compare.getByRole('button', { name: 'Como funciona: Rendimento comparado' }).click();
    await expect(page.locator('.explain-tip-sheet.modal-in')).toContainText('antes do Imposto de Renda');
});
