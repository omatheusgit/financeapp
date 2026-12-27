import { expect, test } from '../fixtures.ts';
import { addMovement, onboard, signUp } from './app.ts';

test('the home flashes what is new', async ({ page }) => {
    await signUp(page);
    await onboard(page, { accountName: 'Conta do banco', openingBalance: '1000' });

    await addMovement(page, { type: 'Saída', amount: '10', description: 'primeiro', newCategory: 'Mercado' });
    await addMovement(page, { type: 'Saída', amount: '20', description: 'segundo' });
    const row = page.locator('.recent-transactions-widget__new');
    await expect(row).toHaveCount(1);
    await expect(row).toContainText('segundo');
});
