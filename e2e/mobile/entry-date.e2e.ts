import { expect, test } from '../fixtures.ts';
import { onboard, signUp, typeOnPad } from './app.ts';

test('phone: yesterday is one tap, and "Add another" keeps it', async ({ page }) => {
    const current = page.locator('.page-current');
    const sent: number[] = [];
    page.on('request', request => {
        if (/transactions\/add\.json/.test(request.url())) {
            sent.push((request.postDataJSON() as { time: number }).time);
        }
    });

    await signUp(page);
    await onboard(page, 'Banco de teste', '1000');
    await page.locator('a[href^="/transaction/add"]:visible').last().click();
    await typeOnPad(page, '10');

    await current.locator('.quick-entry-button').filter({ hasText: 'Hoje' }).click();
    const sheet = page.locator('.date-time-selection-sheet.modal-in');
    await expect(sheet.locator('.time-picker-container')).toBeHidden();
    await sheet.getByRole('link', { name: 'Ontem' }).click();
    await expect(sheet).toBeHidden();
    await expect(current.locator('.quick-entry-button').filter({ hasText: 'Ontem' })).toBeVisible();
    await page.screenshot({ path: 'test-results/entry-date-phone.png' });
    await current.locator('.quick-entry-category').filter({ hasText: 'Mercado' }).first().click();
    await current.locator('.quick-entry-save').click();
    await page.getByText('Lançar outro').click();

    await typeOnPad(page, '20');
    await expect(current.locator('.quick-entry-button').filter({ hasText: 'Ontem' })).toBeVisible();
    await current.locator('.quick-entry-category').filter({ hasText: 'Mercado' }).first().click();
    await current.locator('.quick-entry-save').click();
    await expect.poll(() => sent.length).toBe(2);
    expect(sent[1]).toBe(sent[0]);
});
