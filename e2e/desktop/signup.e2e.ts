import { PASSWORD, expect, money, test } from '../fixtures.ts';
import { onboard, open, signUp } from './app.ts';

test('a new user signs up, fills the first-run steps and signs in again', async ({ page, context }) => {
    const username = await signUp(page);
    await onboard(page, {
        accountName: 'Conta do banco',
        openingBalance: '1000',
        limit: { category: 'Alimentação', amount: '600' },
        goal: { name: 'Viagem de teste', amount: '3000' }
    });

    await test.step('what was typed reaches each screen', async () => {
        await expect(page.getByRole('link', { name: /Conta do banco/ })).toContainText(money('1.000,00'));
        await open(page, 'finance/limits');
        await expect(page.getByRole('main')).toContainText('Alimentação');
        await expect(page.getByRole('main')).toContainText(money('600,00'));
        await open(page, 'finance/goals');
        await expect(page.getByRole('main')).toContainText('Viagem de teste');
        await expect(page.getByRole('main')).toContainText(money('3.000,00'));
    });

    await test.step('signing in again from a clean browser shows the same data', async () => {
        await context.clearCookies();
        await page.evaluate(() => {
            localStorage.clear();
            sessionStorage.clear();
        });
        await open(page, 'login');
        await page.reload();
        // The page focuses the username on its own shortly after loading, which can send the password
        // typed right after it into the username field. Fill until both fields hold what was typed.
        const usernameField = page.getByRole('textbox', { name: 'Nome de usuário' });
        const passwordField = page.getByRole('textbox', { name: 'Senha' });
        await expect(async () => {
            await usernameField.fill(username);
            await passwordField.fill('senha-errada');
            await expect(usernameField).toHaveValue(username, { timeout: 500 });
            await expect(passwordField).toHaveValue('senha-errada', { timeout: 500 });
        }).toPass();
        await page.getByRole('button', { name: /Login|Entrar/ }).click();
        await expect(page).toHaveURL(/#\/login/);
        await page.getByRole('textbox', { name: 'Senha' }).fill(PASSWORD);
        await page.getByRole('button', { name: /Login|Entrar/ }).click();
        await expect(page.getByRole('link', { name: /Conta do banco/ })).toContainText(money('1.000,00'));
    });
});
