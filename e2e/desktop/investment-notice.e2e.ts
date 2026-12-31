// The maturity notice on the home (#628): it shows close to the date and goes away when dismissed.
import { expect, money, test } from '../fixtures.ts';
import { onboard, open, signUp } from './app.ts';

// "YYYY-MM-DD" days ahead of today in Brasília
function inDays(days: number): string {
    return new Date(Date.now() - 3 * 3600_000 + days * 86400_000).toISOString().slice(0, 10);
}

test('an investment close to maturity is announced on the home until dismissed', async ({ page }) => {
    await signUp(page);
    await onboard(page, { accountName: 'Conta do banco', openingBalance: '5000' });
    const token = await page.evaluate(() => localStorage.getItem('ebk_user_token'));
    const response = await page.request.post('/api/v1/finance/investments/create.json', {
        headers: { 'Authorization': `Bearer ${token}`, 'X-Timezone-Offset': '-180' },
        data: { name: 'CDB exemplo', currency: 'BRL', type: 'cdb', liquidity: 'at_maturity', maturityDate: inDays(5), currentValue: 100000 }
    });
    expect(response.ok(), await response.text()).toBe(true);

    await open(page, '/');
    await page.reload();
    const notice = page.getByRole('region', { name: 'Investimento vencendo' });
    await expect(notice).toContainText('CDB exemplo vence em 5 dias');
    await expect(notice).toContainText(money('1.000,00'));

    await notice.getByRole('button', { name: 'Ok, entendi' }).click();
    await expect(notice).toBeHidden();

    // the next visit does not bring it back
    const asked = page.waitForResponse(res => res.url().includes('investments/notices.json'));
    await page.reload();
    expect((await (await asked).json()).result).toEqual([]);
    await expect(notice).toBeHidden();
});
