// Reports on their own, with two months of entries: the month table, one day against another, the
// flow of each month and the exported file.
import { readFile } from 'node:fs/promises';
import type { Page } from '@playwright/test';
import { expect, money, test } from '../fixtures.ts';
import { addMovement, onboard, open, signUp } from './app.ts';

const main = (page: Page) => page.locator('main');
const card = (page: Page, title: string) => main(page).locator('.v-card').filter({ hasText: title });

test('two months in the reports: table, days, flow and export', async ({ page }) => {
    test.slow();
    const now = new Date();
    // The 1st: the running month is compared with the same days of the month before, so a later day
    // would be left out in the first days of a month. Noon never crosses a month boundary.
    const lastMonth = new Date(now.getFullYear(), now.getMonth() - 1, 1, 12);
    const lastMonthDate = `${lastMonth.getFullYear()}-${String(lastMonth.getMonth() + 1).padStart(2, '0')}-01`;

    await test.step('types one entry and one expense in each month', async () => {
        await page.clock.setSystemTime(lastMonth);
        await signUp(page);
        await onboard(page, { accountName: 'Conta do banco', openingBalance: '1000' });
        await addMovement(page, { type: 'Entrada', amount: '1000', description: 'Salário antigo' });
        await addMovement(page, { type: 'Saída', amount: '100', description: 'Mercado antigo' });
        await page.clock.setSystemTime(now);
        await addMovement(page, { type: 'Entrada', amount: '1500', description: 'Salário novo' });
        await addMovement(page, { type: 'Saída', amount: '250', description: 'Mercado novo' });
    });

    await test.step('month by month, newest first, with the change', async () => {
        await open(page, 'finance/reports');
        const rows = card(page, 'Mês a mês').locator('tbody tr');
        await expect(rows).toHaveCount(2);
        await expect(rows.nth(0)).toContainText(money('1.500,00'));
        await expect(rows.nth(0)).toContainText(money('250,00'));
        await expect(rows.nth(0)).toContainText(money('1.250,00'));
        await expect(rows.nth(0)).toContainText('150');
        await expect(rows.nth(1)).toContainText(money('1.000,00'));
        await expect(rows.nth(1)).toContainText(money('900,00'));
    });

    await test.step('one day against another', async () => {
        await main(page).getByRole('button', { name: 'Dia contra dia' }).click();
        const days = main(page).locator('.reports-day-against-day');
        await days.getByLabel('Segundo dia').fill(lastMonthDate);
        await expect(days.getByRole('row', { name: /^Saídas/ })).toContainText(money('250,00'));
        await expect(days.getByRole('row', { name: /^Saídas/ })).toContainText(money('100,00'));
        await expect(days.getByRole('row', { name: /Alimentação/ })).toContainText(money('150,00'));
    });

    await test.step('the flow of this month and of the one before', async () => {
        const flow = card(page, 'Entradas e saídas').filter({ has: page.getByRole('button', { name: 'Mês anterior' }) });
        await expect(flow).toContainText(/Sobrou\s*R\$\s1\.250,00/);
        await flow.getByRole('button', { name: 'Mês anterior' }).click();
        await expect(flow).toContainText(/Sobrou\s*R\$\s900,00/);
    });

    await test.step('asks its own question', async () => {
        const builder = main(page).locator('.v-card').filter({ has: page.locator('.report-builder') });
        const answer = builder.locator('.report-builder-answer');
        await expect(answer).toContainText(money('350,00'));
        await builder.getByRole('button', { name: 'Este mês', exact: true }).click();
        await expect(answer).toContainText(money('250,00'));
        // leaving every category but the chosen one out must keep its total
        await builder.getByRole('button', { name: 'Alimentação', exact: true }).click();
        await expect(answer).toContainText(/250,00 em Alimentação/);
        await builder.getByRole('button', { name: 'Por dia da semana' }).click();
        await expect(builder).toContainText('Um mês tem só uns 4 de cada dia da semana');
    });

    await test.step('exports the months', async () => {
        const download = page.waitForEvent('download');
        await main(page).getByRole('button', { name: 'Exportar CSV' }).click();
        const file = await readFile(await (await download).path(), 'utf8');

        for (const amount of ['1500', '250', '1000', '100']) {
            expect(file).toContain(amount);
        }
    });
});
