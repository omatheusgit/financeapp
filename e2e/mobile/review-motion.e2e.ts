import { expect, test } from '../fixtures.ts';
import { addExpense, onboard, signUp } from './app.ts';

test('phone: confirming the last entry empties the queue and celebrates', async ({ page }) => {
    const current = page.locator('.page-current');
    await signUp(page);
    await onboard(page, 'Banco de teste', '1000');
    await addExpense(page, '25', 'Padaria de teste');
    await current.getByRole('link', { name: 'Movimentações', exact: true }).click();
    await current.locator('.section-tabs').getByRole('link', { name: 'Revisar' }).click();

    // the opening balance may be in the queue too
    await expect(async () => {
        const confirm = current.getByRole('button', { name: 'Confirmar' });

        if (await confirm.isVisible()) {
            await confirm.click();
        }

        await expect(current.getByText('Tudo revisado')).toBeVisible({ timeout: 1000 });
    }).toPass({ timeout: 15_000 });

    await expect(page.locator('.review-leaving')).toHaveCount(0);
    await expect(page.getByText('Tudo conferido!')).toBeVisible();
});
