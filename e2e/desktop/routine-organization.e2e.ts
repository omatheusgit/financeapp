// Someone who arranges the app their own way: a category, a tag and a template, all used in entries,
// then the data export, a new display name, a new password and a fresh login.
import { readFile } from 'node:fs/promises';
import type { Page } from '@playwright/test';
import { PASSWORD, expect, money, test } from '../fixtures.ts';
import { addMovement, onboard, open, selectCategory, signUp, typeAmount } from './app.ts';

const BANK = 'Conta do banco';
const NEW_PASSWORD = `${PASSWORD}-nova`;

const main = (page: Page) => page.locator('main');
const bankOnHome = (page: Page) => page.getByRole('link', { name: new RegExp(BANK) });

async function addCategoryName(page: Page, name: string): Promise<void> {
    await main(page).getByRole('button', { name: 'Adicionar', exact: true }).click();
    const form = page.getByRole('dialog');
    await form.getByRole('textbox', { name: 'Nome da Categoria' }).fill(name);
    await form.getByRole('button', { name: 'Adicionar' }).click();
    await expect(form).toBeHidden();
    await expect(main(page)).toContainText(name);
}

async function logOut(page: Page): Promise<void> {
    await page.locator('header [aria-label="Configurações"]').click();
    await page.locator('.v-overlay--active').getByText('Sair', { exact: true }).click();
}

async function logIn(page: Page, username: string, password: string): Promise<void> {
    await page.getByRole('textbox', { name: /Nome de usuário/ }).fill(username);
    await page.getByRole('textbox', { name: 'Senha' }).fill(password);
    await page.getByRole('button', { name: 'Entrar', exact: true }).click();
}

test('arranges categories, tags and templates, exports, and changes the password', async ({ page }) => {
    test.setTimeout(240_000);
    let username = '';

    await test.step('signs up and does the first run', async () => {
        username = await signUp(page);
        await onboard(page, { accountName: BANK, openingBalance: '1000' });
    });

    await test.step('creates a category with a subcategory and spends in it', async () => {
        await open(page, 'category/list');
        await addCategoryName(page, 'Hobby de teste');
        await main(page).getByRole('row', { name: /Hobby de teste/ }).getByText('Hobby de teste').click();
        await addCategoryName(page, 'Aquarela de teste');

        await open(page, '');
        await page.getByRole('button', { name: 'Adicionar gasto' }).click();
        const form = page.getByRole('dialog');
        await typeAmount(form.getByRole('textbox', { name: 'Valor da Saída' }), '50');
        await selectCategory(page, form, 'Categoria', 'Hobby de teste', 'Aquarela de teste');
        await form.getByRole('textbox', { name: 'Descrição' }).fill('Tintas de teste');
        await form.getByRole('button', { name: 'Adicionar', exact: true }).click();
        await expect(form).toBeHidden();
        await expect(bankOnHome(page)).toContainText(money('950,00'));
    });

    await test.step('creates a tag and finds it on the entry that uses it', async () => {
        await open(page, 'tag/list');
        await main(page).getByRole('button', { name: 'Adicionar', exact: true }).click();
        await main(page).getByRole('textbox').last().fill('Férias de teste');
        await main(page).getByRole('button', { name: 'Salvar' }).click();
        await expect(main(page)).toContainText('Férias de teste');

        await addMovement(page, { type: 'Saída', amount: '30', description: 'Protetor solar de teste', newTag: 'Férias de teste' });
        await open(page, 'transaction/list');
        await expect(main(page).getByRole('row', { name: /Protetor solar de teste/ })).toContainText('Férias de teste');
        await expect(main(page).getByRole('row', { name: /Tintas de teste/ })).toContainText('Aquarela de teste');
    });

    await test.step('saves a template and launches an entry from it', async () => {
        await open(page, 'template/list');
        await main(page).getByRole('button', { name: 'Adicionar', exact: true }).click();
        const template = page.getByRole('dialog');
        await template.getByRole('textbox', { name: 'Nome do Modelo' }).fill('Padaria de teste');
        await typeAmount(template.getByRole('textbox', { name: 'Valor da Saída' }), '20');
        await template.getByRole('button', { name: 'Adicionar' }).click();
        await expect(template).toBeHidden();
        await expect(main(page)).toContainText('Padaria de teste');

        await open(page, 'transaction/list');
        await main(page).getByRole('button', { name: 'Mais opções de lançamento' }).hover();
        await page.locator('.v-overlay--active').getByText('Padaria de teste').click();
        const form = page.getByRole('dialog');
        await form.getByRole('button', { name: 'Adicionar', exact: true }).click();
        await expect(form).toBeHidden();
        await open(page, '');
        await expect(bankOnHome(page)).toContainText(money('900,00'));
    });

    await test.step('exports the data and every entry is in the file', async () => {
        await open(page, 'settings/user/data_management');
        await page.getByRole('button', { name: 'Exportar Dados' }).click();
        const download = page.waitForEvent('download');
        await page.getByText('Arquivo CSV (Valores separados por vírgulas)').click();
        const file = await readFile(await (await download).path(), 'utf8');

        for (const text of ['Tintas de teste', 'Protetor solar de teste', 'Aquarela de teste', 'Férias de teste']) {
            expect(file).toContain(text);
        }
    });

    await test.step('changes the display name', async () => {
        await open(page, 'settings/user/basic');
        await page.getByPlaceholder('Como quer ser chamado (opcional)').fill('Nome Novo de Teste');
        await page.getByRole('button', { name: 'Salvar Alterações' }).click();
        await expect(page.getByText('Seu perfil foi atualizado com sucesso')).toBeVisible();
        await page.reload();
        await expect(page.getByPlaceholder('Como quer ser chamado (opcional)')).toHaveValue('Nome Novo de Teste');
    });

    await test.step('changes the password, logs out and only the new one works', async () => {
        await open(page, 'settings/user/security');
        await page.getByLabel('Senha Atual').first().fill(PASSWORD);
        await page.getByLabel('Nova Senha').first().fill(NEW_PASSWORD);
        await page.getByLabel('Confirmar Senha').first().fill(NEW_PASSWORD);
        await page.getByRole('button', { name: 'Salvar Alterações' }).click();
        await expect(page.getByLabel('Senha Atual').first()).toHaveValue('');

        await logOut(page);
        await logIn(page, username, PASSWORD);
        await expect(page).toHaveURL(/#\/login/);
        await expect(page.getByText(/Nome de login ou senha|[Ss]enha (está )?(incorreta|inválida)/).first()).toBeVisible();
        await page.keyboard.press('Escape');
        await logIn(page, username, NEW_PASSWORD);
        await expect(bankOnHome(page)).toContainText(money('900,00'));
    });
});
