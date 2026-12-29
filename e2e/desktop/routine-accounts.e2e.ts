// Four months of the same person, typed month by month with the browser clock set to each one, then
// everything the app derives from that history: subscriptions, projection, money to receive back,
// net worth and the review queue.
import type { Page } from '@playwright/test';
import { expect, money, test } from '../fixtures.ts';
import { addMovement, onboard, open, signUp } from './app.ts';

const BANK = 'Conta do banco';
const STREAMING = 'Streaming de teste';

const main = (page: Page) => page.locator('main');

// Noon on the 5th, so the date never crosses a month boundary in any time zone.
function monthsAgo(months: number): Date {
    const now = new Date();
    return new Date(now.getFullYear(), now.getMonth() - months, 5, 12);
}

test('months of use: subscriptions, projection, money to receive, net worth and review', async ({ page }) => {
    test.setTimeout(240_000);

    await test.step('signs up three months ago', async () => {
        await page.clock.setSystemTime(monthsAgo(3));
        await signUp(page);
        await onboard(page, { accountName: BANK, openingBalance: '1000' });
    });

    await test.step('types salary and streaming on each of three months', async () => {
        for (const months of [3, 2, 1]) {
            await page.clock.setSystemTime(monthsAgo(months));
            await addMovement(page, { type: 'Entrada', amount: '3000', description: 'Salário de teste' });
            await addMovement(page, { type: 'Saída', amount: '40', description: STREAMING });
        }

        await page.clock.setSystemTime(new Date());
        await open(page, '');
        // 1000 + 3 x (3000 - 40)
        await expect(page.getByRole('link', { name: new RegExp(BANK) })).toContainText(money('9.880,00'));
    });

    await test.step('finds the streaming among the subscriptions', async () => {
        await open(page, 'finance/subscriptions');
        await expect(main(page)).toContainText(STREAMING);
        await expect(main(page)).toContainText(money('40,00'));
    });

    await test.step('projects the next months from that history, with a what-if', async () => {
        await open(page, 'finance/projection');
        await expect(main(page)).toContainText(money('3.000,00'));
        await page.getByRole('textbox', { name: 'Descrição' }).fill('Notebook de teste');
        await page.getByRole('textbox', { name: 'Valor' }).fill('500');
        await main(page).getByRole('button', { name: 'Adicionar', exact: true }).click();
        await expect(main(page)).toContainText('Notebook de teste');
    });

    await test.step('pays for a friend and sees it as money to receive back', async () => {
        await addMovement(page, { type: 'Saída', amount: '100', description: 'Ingresso do amigo', newTag: 'De terceiros' });
        await open(page, 'finance/third-party');
        await expect(main(page)).toContainText('Ingresso do amigo');
        await expect(main(page)).toContainText(money('100,00'));
        await main(page).getByRole('button', { name: 'Transformar em fiado' }).click();
        const form = page.getByRole('dialog');
        await form.getByRole('textbox', { name: 'Quem te deve' }).fill('Amigo Teste');
        await form.getByRole('button', { name: 'Salvar' }).click();
        await expect(form).toBeHidden();
        await expect(page.locator('.fiado-card')).toContainText('Amigo Teste');
        await expect(main(page)).not.toContainText('Transformar em fiado');
    });

    await test.step('sees the net worth after everything', async () => {
        await open(page, 'finance/net-worth');
        await expect(main(page)).toContainText(/Patrimônio\s*R\$\s9\.780,00/);
    });

    await test.step('reviews an entry and undoes it', async () => {
        await open(page, 'finance/review');
        await expect(main(page)).toContainText(/0 de \d+ revisados/);
        await page.getByRole('button', { name: 'Confirmar' }).first().click();
        await expect(main(page)).toContainText('Tudo revisado');
        await page.getByRole('button', { name: 'Desfazer' }).click();
        await expect(main(page)).toContainText(/0 de \d+ revisados/);
    });
});
