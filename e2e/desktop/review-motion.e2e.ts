import { expect, test } from '../fixtures.ts';
import { addMovement, onboard, open, signUp } from './app.ts';

test('confirming the last entry empties the queue and celebrates', async ({ page }) => {
    await signUp(page);
    await onboard(page, { accountName: 'Conta do banco', openingBalance: '1000' });
    await addMovement(page, { type: 'Saída', amount: '25', description: 'Padaria' });
    await open(page, 'finance/review');

    const main = page.getByRole('main');
    // the opening balance may be in the queue too
    await expect(async () => {
        const confirm = main.getByRole('button', { name: 'Confirmar' });

        if (await confirm.isVisible()) {
            await confirm.click();
        }

        await expect(main.getByText('Tudo revisado')).toBeVisible({ timeout: 1000 });
    }).toPass({ timeout: 15_000 });

    await expect(page.locator('.review-leaving')).toHaveCount(0);
    await expect(page.getByText('Tudo conferido!')).toBeVisible();
});
