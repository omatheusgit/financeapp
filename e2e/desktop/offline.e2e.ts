import type { Page } from '@playwright/test';
import { expect, money, test } from '../fixtures.ts';
import { addMovement, onboard, open, signUp } from './app.ts';

const ADD_URL = '**/api/v1/transactions/add.json';

test.beforeEach(async ({ page }) => {
    await signUp(page);
    await onboard(page, { accountName: 'Conta do banco', openingBalance: '1000' });
});

const waiting = (page: Page, count: number) => page.getByRole('button', { name: `Lançamentos aguardando envio: ${count}` });

async function expectOnce(page: Page, description: string): Promise<void> {
    await open(page, 'transaction/list');
    await expect(page.getByRole('row').filter({ hasText: description })).toHaveCount(1);
}

test('entries typed without a connection survive a reload and are sent once', async ({ page, context }) => {
    await context.setOffline(true);
    await addMovement(page, { type: 'Saída', amount: '42', description: 'Mercado sem rede' });
    await addMovement(page, { type: 'Entrada', amount: '10', description: 'Troco sem rede' });
    await expect(waiting(page, 2)).toBeVisible();

    // back online but with the server still unreachable: nothing is lost
    await page.route(ADD_URL, route => route.abort('connectionrefused'));
    await context.setOffline(false);
    await page.reload();
    await expect(waiting(page, 2)).toBeVisible();

    // The server stays away until the queue is open: otherwise the automatic retry can send the
    // entries first and take the button away.
    await waiting(page, 2).click();
    const sendNow = page.getByRole('dialog').getByRole('button', { name: 'Enviar agora' });
    await expect(sendNow).toBeVisible();
    await page.unroute(ADD_URL);
    await sendNow.click();
    await expect(page.getByRole('button', { name: 'Lançamentos enviados: 2' })).toBeVisible();

    await expectOnce(page, 'Mercado sem rede');
    await expectOnce(page, 'Troco sem rede');
    await open(page, '');
    await expect(page.getByText(money('968,00')).first()).toBeVisible();
});

test('a lost answer does not duplicate and a refused entry stays until the user decides', async ({ page }) => {
    // the server saves the entry, but the answer never arrives
    await page.route(ADD_URL, async route => {
        await route.fetch();
        await route.abort('connectionreset');
    });
    await addMovement(page, { type: 'Saída', amount: '42', description: 'Resposta perdida' });
    await expect(waiting(page, 1)).toBeVisible();
    await page.unroute(ADD_URL);
    await page.reload();
    await expect(page.getByRole('button', { name: 'Lançamentos enviados: 1' })).toBeVisible();
    await expectOnce(page, 'Resposta perdida');

    await page.route(ADD_URL, route => route.abort('connectionrefused'));
    await addMovement(page, { type: 'Saída', amount: '7', description: 'Lançamento recusado' });
    await page.unroute(ADD_URL);
    await page.route(ADD_URL, route => route.fulfill({ status: 400, json: { success: false, errorCode: 205999, errorMessage: 'Unable to add transaction' } }));
    await page.reload();

    const refused = page.getByRole('button', { name: 'Lançamentos recusados: 1' });
    await refused.click();
    const panel = page.getByRole('dialog').filter({ hasText: 'Lançamentos guardados' });
    await expect(panel).toContainText('Recusado');
    await expect(panel).toContainText(money('7,00'));

    await page.unroute(ADD_URL);
    await panel.getByRole('button', { name: 'Enviar de novo' }).click();
    await expect(panel).toBeHidden();
    await expectOnce(page, 'Lançamento recusado');
});

test.describe('with the service worker', () => {
    test.use({ serviceWorkers: 'allow' });

    test('the app opens without a connection and keeps a new entry', async ({ page, context }) => {
        // the first load installs the service worker, the second one is served through it
        await page.reload();
        await page.evaluate(() => navigator.serviceWorker.ready);
        await page.reload();
        await open(page, '');
        await expect(page.getByText(money('1.000,00')).first()).toBeVisible();
        await page.waitForLoadState('networkidle');

        await context.setOffline(true);
        await page.reload();
        await addMovement(page, { type: 'Saída', amount: '42', description: 'Aberto sem rede' });
        await expect(waiting(page, 1)).toBeVisible();

        await context.setOffline(false);
        await expect(page.getByRole('button', { name: 'Lançamentos enviados: 1' })).toBeVisible();
        await expectOnce(page, 'Aberto sem rede');
    });
});
