// The maturity notice on the phone home (#628).
import { expect, money, test } from '../fixtures.ts';
import { onboard, signUp } from './app.ts';

test('an investment close to maturity is announced on the home until dismissed', async ({ page }) => {
    await signUp(page);
    await onboard(page, 'Conta do banco', '5000');
    const token = await page.evaluate(() => localStorage.getItem('ebk_user_token'));
    // 5 days ahead in Brasília
    const maturityDate = new Date(Date.now() - 3 * 3600_000 + 5 * 86400_000).toISOString().slice(0, 10);
    const response = await page.request.post('/api/v1/finance/investments/create.json', {
        headers: { 'Authorization': `Bearer ${token}`, 'X-Timezone-Offset': '-180' },
        data: { name: 'CDB exemplo', currency: 'BRL', type: 'cdb', liquidity: 'at_maturity', maturityDate, currentValue: 100000 }
    });
    expect(response.ok(), await response.text()).toBe(true);

    await page.reload();
    const notice = page.getByRole('region', { name: 'Investimento vencendo' });
    await expect(notice).toContainText('CDB exemplo vence em 5 dias');
    await expect(notice).toContainText(money('1.000,00'));

    await notice.getByRole('button', { name: 'Ok, entendi' }).click();
    await expect(notice).toBeHidden();
});
