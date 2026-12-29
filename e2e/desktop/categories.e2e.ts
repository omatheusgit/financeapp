// An account that was not created on the signup screen still starts with the basic categories
// (ADR-0033), and "Add default categories" does not duplicate them.
import { PASSWORD, expect, newUsername, test } from '../fixtures.ts';

test('an account with no category gets the basic list at first run', async ({ page, request }) => {
    const username = newUsername();
    const registered = await request.post('/api/register.json', {
        headers: { 'X-Timezone-Name': 'America/Sao_Paulo', 'X-Timezone-Offset': '-180' },
        data: { username, email: `${username}@example.com`, nickname: 'Pessoa Teste', password: PASSWORD, language: 'pt-BR', defaultCurrency: 'BRL', firstDayOfWeek: 0, categories: [] }
    });
    expect(registered.ok(), await registered.text()).toBe(true);

    await page.goto('/desktop#/login');
    await page.getByRole('textbox', { name: /usuário/i }).fill(username);
    await page.getByRole('textbox', { name: 'Senha' }).fill(PASSWORD);
    await page.getByRole('button', { name: 'Entrar' }).click();
    await expect(page.getByRole('dialog').getByText('Crie sua primeira conta').first()).toBeVisible();

    // Leave the wizard (both steps) and the tour offer.
    const wizard = page.getByRole('dialog');
    await wizard.getByRole('button', { name: 'Pular' }).click();
    await wizard.getByRole('button', { name: 'Pular' }).click();
    await page.getByRole('button', { name: 'Agora não' }).click();

    await page.goto('/desktop#/category/list');
    await expect(page.getByText('Saúde e beleza').first()).toBeVisible();

    // Adding the default categories again changes nothing.
    await page.getByRole('button', { name: 'Mais' }).first().click();
    await page.getByText('Adicionar Categorias Padrão').click();
    await page.getByRole('dialog').getByRole('button', { name: 'Salvar' }).click();
    await expect(page.getByRole('dialog')).toBeHidden();
    await expect(page.getByText('Saúde e beleza')).toHaveCount(1);
});
