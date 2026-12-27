import { expect, test } from '../fixtures.ts';
import { onboard, signUp, swipeLeft } from './app.ts';

test('phone: skip one month of a monthly income', async ({ page }) => {
    const current = page.locator('.page-current');

    await test.step('first use and a monthly income', async () => {
        await signUp(page);
        await onboard(page, 'Banco de teste', '1000');

        // The income is created through the API: this routine is about changing one of its months.
        const failure = await page.evaluate(async () => {
            const headers = { 'Authorization': `Bearer ${localStorage.getItem('ebk_user_token')}`, 'Content-Type': 'application/json', 'X-Timezone-Offset': '-180', 'X-Timezone-Name': 'America/Sao_Paulo' };
            const accounts = await (await fetch('/api/v1/accounts/list.json', { headers })).json();
            const categories = await (await fetch('/api/v1/transaction/categories/list.json', { headers })).json();
            const response = await fetch('/api/v1/transaction/templates/add.json', {
                method: 'POST', headers, body: JSON.stringify({
                    templateType: 2, name: 'Salário mensal', type: 2, categoryId: categories.result['1'][0].subCategories[0].id,
                    sourceAccountId: accounts.result[0].id, destinationAccountId: '0', sourceAmount: 500000, destinationAmount: 0,
                    tagIds: [], comment: '', scheduledFrequencyType: 2, scheduledFrequency: '5', timeZone: 'America/Sao_Paulo', utcOffset: -180
                })
            });
            return response.ok ? '' : response.text();
        });
        expect(failure).toBe('');
    });

    await test.step('skip next month, see it listed and undo it', async () => {
        await page.goto('/mobile/#!/schedule/list');
        // a new load shows the splash, which covers the list and eats the swipe
        await expect(page.locator('.app-splash')).toHaveCount(0);
        const row = current.locator('.scheduled-transaction-list li').filter({ hasText: 'Salário mensal' });
        await swipeLeft(page, row);
        await page.waitForTimeout(600);
        await row.getByText('Mês', { exact: true }).tap();

        const form = page.locator('.popup.modal-in');
        await expect(form.getByText('Nenhum mês alterado')).toBeVisible();
        await form.getByText('Salvar').click();
        await expect(form.getByText('Mês pulado')).toBeVisible();
        await page.screenshot({ path: 'test-results/schedule-month-phone.png' });

        const changed = form.locator('li').filter({ hasText: 'Mês pulado' });
        await swipeLeft(page, changed);
        await page.waitForTimeout(600);
        await changed.getByText('Remover').tap();
        await expect(form.getByText('Nenhum mês alterado')).toBeVisible();
    });
});
