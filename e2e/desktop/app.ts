// Page actions of the desktop app, written the way a person does them.
import { type Locator, type Page } from '@playwright/test';
import { PASSWORD, expect, newUsername } from '../fixtures.ts';

export async function open(page: Page, route: string): Promise<void> {
    await page.goto(`/desktop#/${route}`);
}

export async function signUp(page: Page): Promise<string> {
    const username = newUsername();
    await open(page, 'signup');
    await page.getByRole('textbox', { name: 'Nome de usuário' }).fill(username);
    await page.getByRole('textbox', { name: 'Nome de exibição' }).fill('Pessoa Teste');
    await page.getByRole('textbox', { name: 'E-mail' }).fill(`${username}@example.com`);
    await page.getByRole('textbox', { name: 'Senha', exact: true }).fill(PASSWORD);
    await page.getByRole('textbox', { name: 'Confirmar Senha' }).fill(PASSWORD);
    await page.getByRole('button', { name: 'Próximo' }).click();
    await page.getByRole('button', { name: 'Enviar' }).click();
    await expect(page.getByRole('dialog').getByText('Crie sua primeira conta').first()).toBeVisible();
    return username;
}

export interface Onboarding {
    accountName: string;
    openingBalance: string;
    limit?: { category: string, amount: string };
    goal?: { name: string, amount: string };
}

// The three first-run steps: first account, categories, a limit and a goal.
export async function onboard(page: Page, data: Onboarding): Promise<void> {
    const wizard = page.getByRole('dialog');
    await wizard.getByRole('textbox', { name: 'Nome da conta' }).fill(data.accountName);
    await typeAmount(wizard.getByRole('textbox', { name: 'Saldo inicial' }), data.openingBalance);
    await wizard.getByRole('button', { name: 'Continuar' }).click();
    // The categories step only shows to a user who has none yet.
    const categories = wizard.getByText('Escolha suas categorias de gasto').first();
    const limitAndGoal = wizard.getByText('Um limite e uma meta').first();
    await expect(categories.or(limitAndGoal).first()).toBeVisible();

    if (await categories.isVisible()) {
        await wizard.getByRole('button', { name: 'Continuar' }).click();
        await expect(limitAndGoal).toBeVisible();
    }

    if (data.limit) {
        await select(page, wizard, 'Categoria do limite', data.limit.category);
        await typeAmount(wizard.getByRole('textbox', { name: 'Limite do mês' }), data.limit.amount);
    }

    if (data.goal) {
        await wizard.getByRole('textbox', { name: 'Nome da meta' }).fill(data.goal.name);
        await typeAmount(wizard.getByRole('textbox', { name: 'Valor da meta' }), data.goal.amount);
    }

    await wizard.getByRole('button', { name: data.limit || data.goal ? 'Concluir' : 'Pular' }).click();
    await expect(wizard).toBeHidden();
    // The opening balance is dated "now" and the server refuses an entry dated before it, so an
    // entry typed within the same second fails.
    await page.waitForTimeout(1100);
}

// Amount fields format on blur.
export async function typeAmount(field: Locator, value: string): Promise<void> {
    await field.fill(value);
    await field.press('Tab');
}

export async function openSelect(page: Page, scope: Locator, label: string): Promise<void> {
    await scope.locator('.v-input').filter({ has: page.getByRole('combobox', { name: label, exact: true }) })
        .last().locator('.v-field').click();
}

export async function select(page: Page, scope: Locator, label: string, option: string): Promise<void> {
    await openSelect(page, scope, label);
    await page.getByRole('option').filter({ hasText: option })
        .or(page.locator('.v-overlay--active .v-list-item').filter({ hasText: option }))
        .last().click();
}

export interface Movement {
    type: 'Saída' | 'Entrada';
    amount: string;
    description: string;
    // Typed in the category picker and created on the spot when given.
    newCategory?: string;
    // Defaults to the account the form starts on.
    account?: string;
    // A tag typed in the tag field and created on the spot.
    newTag?: string;
}

// From the home screen: the "Adicionar gasto" button, then the form.
export async function addMovement(page: Page, movement: Movement): Promise<void> {
    await open(page, '');
    await page.getByRole('button', { name: 'Adicionar gasto' }).click();
    const form = page.getByRole('dialog');
    await form.getByRole('tab', { name: movement.type }).click();
    await typeAmount(form.getByRole('textbox', { name: `Valor da ${movement.type}` }), movement.amount);

    if (movement.newCategory) {
        await openSelect(page, form, 'Categoria');
        await page.getByRole('textbox', { name: 'Encontrar categoria' }).fill(movement.newCategory);
        await page.locator('.quick-create-primary').click();
        await expect(form.getByText(movement.newCategory).first()).toBeVisible();
    }

    if (movement.account) {
        await selectAccount(page, form, movement.account);
    }

    if (movement.newTag) {
        await form.getByRole('combobox', { name: 'Tags' }).fill(movement.newTag);
        await page.locator('.v-overlay--active .v-list-item').filter({ hasText: movement.newTag }).click();
        await expect(form.locator('.v-chip').filter({ hasText: movement.newTag })).toBeVisible();
    }

    await form.getByRole('textbox', { name: 'Descrição' }).fill(movement.description);
    await form.getByRole('button', { name: 'Adicionar', exact: true }).click();
    await expect(form).toBeHidden();
}

// The category picker has two columns: the category, then the subcategory that closes it.
export async function selectCategory(page: Page, scope: Locator, label: string, category: string, subcategory: string): Promise<void> {
    await openSelect(page, scope, label);
    const picker = page.locator('.two-column-select-menu');
    await picker.locator('.primary-list-container .v-list-item').filter({ hasText: category }).click();
    await picker.locator('.secondary-list-container .v-list-item').filter({ hasText: subcategory }).click();
    await expect(picker).toBeHidden();
}

// The account picker is also two columns: the kind of account, then the account.
export async function selectAccount(page: Page, scope: Locator, account: string, label = 'Conta', kind = 'Cartão de Crédito'): Promise<void> {
    await openSelect(page, scope, label);
    const picker = page.locator('.two-column-select-menu');
    const item = picker.locator('.secondary-list-container .v-list-item').filter({ hasText: account });

    await expect(picker.locator('.secondary-list-container .v-list-item').first()).toBeVisible();

    if (!(await item.isVisible())) {
        await picker.locator('.primary-list-container .v-list-item').filter({ hasText: kind }).click();
    }

    await item.click();
    await expect(picker).toBeHidden();
}
