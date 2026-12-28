// Page actions of the desktop app, written the way a person does them.
import { type Locator, type Page } from '@playwright/test';
import { PASSWORD, expect, money, newUsername } from '../fixtures.ts';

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
    // A new user is then offered the guided tour (tour.e2e.ts takes it).
    await page.getByRole('button', { name: 'Agora não' }).click();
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

export async function addAccount(page: Page, name: string, category?: string): Promise<void> {
    await open(page, 'account/list');
    await page.getByRole('button', { name: 'Nova conta', exact: true }).click();
    const form = page.getByRole('dialog');
    await form.getByRole('textbox', { name: 'Nome da Conta' }).fill(name);

    if (category) {
        await select(page, form, 'Categoria da Conta', category);
    }

    await form.getByRole('button', { name: 'Adicionar' }).click();
    await expect(form).toBeHidden();
}

// Closing and due day of the only card that has none yet, set where the bills are.
export async function setCardDays(page: Page, closing: string, due: string): Promise<void> {
    await open(page, 'finance/bills');
    await page.getByRole('button', { name: 'Definir dias' }).click();
    const days = page.getByRole('dialog');
    await days.getByRole('spinbutton', { name: 'Dia do fechamento' }).fill(closing);
    await days.getByRole('spinbutton', { name: 'Dia do vencimento' }).fill(due);
    await days.getByRole('button', { name: 'Salvar' }).click();
    await expect(days).toBeHidden();
}

// Opens the bills screen on the month that holds the card statement with this total.
export async function openStatement(page: Page, total: string): Promise<void> {
    const main = page.locator('main');
    await open(page, 'finance/bills');
    await expect(main.getByText('Faturas dos cartões', { exact: true })).toBeVisible();

    await expect(async () => {
        if (!(await main.getByText(money(total)).count())) {
            await main.getByRole('button', { name: 'Próximo mês' }).click();
        }

        await expect(main.getByText(money(total)).first()).toBeVisible({ timeout: 2000 });
    }).toPass({ timeout: 20_000 });
}

export interface Transfer {
    amount: string;
    from: string;
    fromKind: string;
    to: string;
    toKind: string;
}

// From the home screen. The form starts on the last account used, so both sides are chosen.
export async function addTransfer(page: Page, transfer: Transfer): Promise<void> {
    await open(page, '');
    await page.getByRole('button', { name: 'Adicionar gasto' }).click();
    const form = page.getByRole('dialog');
    await form.getByRole('tab', { name: 'Transferência' }).click();
    await typeAmount(form.getByRole('textbox', { name: 'Valor da Transferência de Saída' }), transfer.amount);
    await selectAccount(page, form, transfer.from, 'Conta de Origem', transfer.fromKind);
    await selectAccount(page, form, transfer.to, 'Conta de Destino', transfer.toKind);
    await form.getByRole('button', { name: 'Adicionar', exact: true }).click();
    await expect(form).toBeHidden();
}

// "Novo" on the Guardar screen, then what to create; returns the form.
export async function openNew(page: Page, what: 'Nova meta' | 'Nova caixinha'): Promise<Locator> {
    await page.getByRole('button', { name: 'Novo', exact: true }).click();
    await page.getByRole('listitem').or(page.locator('.v-overlay--active .v-list-item')).filter({ hasText: what }).last().click();
    return page.getByRole('dialog');
}

// Picks where the money of a new goal stays.
export async function choosePlace(form: Locator, place: 'Numa conta que já tenho' | 'Numa caixinha que já tenho' | 'Numa caixinha nova' | 'Decidir depois'): Promise<void> {
    await form.getByRole('radio', { name: new RegExp(`^${place}`) }).check();
}

export function saveCard(page: Page, name: string): Locator {
    return page.locator('.save-card').filter({ has: page.locator('.v-card-title', { hasText: name }) });
}
