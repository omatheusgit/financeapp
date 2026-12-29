// Planning screens: what is typed on one of them must show up on the others.
import { expect, money, test } from '../fixtures.ts';
import { addMovement, onboard, open, select, selectCategory, signUp, typeAmount, openNew, saveCard, choosePlace, setCardDays } from './app.ts';
import type { Page } from '@playwright/test';

const CARD = 'Cartão de teste';

test.beforeEach(async ({ page }) => {
    await signUp(page);
    await onboard(page, { accountName: 'Conta do banco', openingBalance: '1000' });
});

async function addCard(page: Page): Promise<void> {
    await open(page, 'account/list');
    await page.getByRole('button', { name: 'Nova conta', exact: true }).click();
    const form = page.getByRole('dialog');
    await form.getByRole('textbox', { name: 'Nome da Conta' }).fill(CARD);
    await select(page, form, 'Categoria da Conta', 'Cartão de Crédito');
    await form.getByRole('button', { name: 'Adicionar' }).click();
    await expect(form).toBeHidden();
}

async function buyInInstallments(page: Page): Promise<void> {
    await addCard(page);
    await open(page, 'finance/installments');
    await page.getByRole('button', { name: 'Nova compra parcelada' }).click();
    const form = page.getByRole('dialog');
    await form.getByRole('textbox', { name: 'O que você comprou?' }).fill('Geladeira de teste');
    await typeAmount(form.getByRole('textbox', { name: 'Valor total' }), '1200');
    await select(page, form, 'Cartão ou conta', CARD);
    await selectCategory(page, form, 'Categoria', 'Moradia', 'Manutenção');
    await form.getByRole('button', { name: 'Salvar' }).click();
    await expect(form).toBeHidden();
}

test('an installment purchase shows its schedule and what is still to pay', async ({ page }) => {
    await buyInInstallments(page);
    const main = page.getByRole('main');
    await expect(main).toContainText('Geladeira de teste');
    await expect(main).toContainText(/Ainda faltam R\$\s1\.200,00/);
    await expect(main).toContainText(/Próxima parcela\s*1\/12 · R\$\s100,00/);
});

test('an installment purchase can be corrected and deleted', async ({ page }) => {
    await buyInInstallments(page);
    const main = page.getByRole('main');

    await main.getByRole('button', { name: 'Editar' }).click();
    const form = page.getByRole('dialog');
    await typeAmount(form.getByRole('textbox', { name: 'Valor total' }), '600');
    await form.getByRole('button', { name: 'Salvar' }).click();
    await expect(form).toBeHidden();
    await expect(main).toContainText(/Ainda faltam R\$\s600,00/);

    await main.getByRole('button', { name: 'Excluir' }).click();
    await page.getByRole('dialog').getByRole('button', { name: /^(OK|Excluir|Confirmar)$/ }).click();
    await expect(main).toContainText('Nenhuma compra parcelada ainda');
});

test('an ongoing installment purchase is registered by the value of one installment', async ({ page }) => {
    await addCard(page);
    await open(page, 'finance/installments');
    await page.getByRole('button', { name: 'Nova compra parcelada' }).click();
    const form = page.getByRole('dialog');
    await form.getByRole('textbox', { name: 'O que você comprou?' }).fill('Sofá de teste');
    await form.getByRole('button', { name: 'Sei a parcela' }).click();
    await typeAmount(form.getByRole('textbox', { name: 'Valor da parcela' }), '200');
    await form.getByRole('spinbutton', { name: 'Próxima nº' }).fill('6');
    await select(page, form, 'Cartão ou conta', CARD);
    await selectCategory(page, form, 'Categoria', 'Moradia', 'Manutenção');
    await expect(form).toContainText(/Faltam 7 de 12 parcelas de R\$\s200,00.*R\$\s2\.400,00/);
    await form.getByRole('button', { name: 'Salvar' }).click();
    await expect(form).toBeHidden();

    const main = page.getByRole('main');
    await expect(main).toContainText(/Ainda faltam R\$\s1\.400,00/);
    await expect(main).toContainText(/Próxima parcela\s*6\/12 · R\$\s200,00/);
});

test('a card purchase reaches the statement and can be marked as paid', async ({ page }) => {
    await addCard(page);
    await open(page, 'finance/bills');
    await page.getByRole('button', { name: 'Definir dias' }).click();
    const form = page.getByRole('dialog');
    await form.getByRole('spinbutton', { name: 'Dia do fechamento' }).fill('28');
    await form.getByRole('spinbutton', { name: 'Dia do vencimento' }).fill('10');
    await form.getByRole('button', { name: 'Salvar' }).click();
    await expect(form).toBeHidden();

    await addMovement(page, { type: 'Saída', amount: '80', description: 'Compra no cartão', account: CARD });

    await open(page, 'finance/bills');
    const main = page.getByRole('main');
    // A purchase made today is due this month or in one of the next two, depending on the closing day.
    await expect(async () => {
        if (!(await main.getByText(money('80,00')).count())) {
            await main.getByRole('button', { name: 'Próximo mês' }).click();
        }
        await expect(main.getByText(money('80,00')).first()).toBeVisible({ timeout: 2000 });
    }).toPass({ timeout: 20_000 });
    const paid = main.getByRole('checkbox', { name: /Pago/ }).first();
    await paid.click();
    await expect(paid).toBeChecked();
});

test('a new savings box takes the money from an account and gives it back', async ({ page }) => {
    await open(page, 'finance/goals');
    const form = await openNew(page, 'Nova caixinha');
    await form.getByRole('textbox', { name: 'Nome da caixinha' }).fill('Reserva');
    await typeAmount(form.getByRole('textbox', { name: 'Quanto guardar' }), '600');
    await expect(form).toContainText(/Saldo em Conta do banco: R\$\s400,00/);
    await form.getByRole('button', { name: 'Salvar' }).click();
    await expect(form).toBeHidden();
    await expect(page.getByRole('main')).toContainText(/Guardado\s*R\$\s600,00/);
    // The less used figures stay one click away.
    await expect(page.getByText('CDB, RDB, Tesouro ou parecido')).toHaveCount(0);
    await page.getByRole('button', { name: 'Detalhes' }).click();
    await expect(page.getByRole('main')).toContainText('CDB, RDB, Tesouro ou parecido');

    // Without the redeem rule the app does not promise the money can leave.
    const main = page.getByRole('main');
    await expect(main).toContainText(/Líquido estimado.*R\$\s600,00/s);
    await expect(main).not.toContainText('Dá para sacar hoje');
    await page.getByRole('button', { name: 'Informar quando posso sacar' }).click();
    await select(page, form, 'Quando dá para tirar o dinheiro?', 'A qualquer momento');
    await form.getByRole('button', { name: 'Salvar' }).click();
    await expect(form).toBeHidden();
    await expect(main).toContainText(/Dá para sacar hoje.*R\$\s600,00/s);

    // It shows up with its purpose and among the accounts, and the money is out of the bank account.
    await expect(saveCard(page, 'Reserva')).toContainText('Caixinha · Reserva de emergência');
    await open(page, 'account/list');
    await expect(main).toContainText('Caixinhas');
    await expect(main.locator('.account-row').filter({ hasText: 'Conta do banco' })).toContainText(money('400,00'));
    await expect(main.locator('.account-row').filter({ hasText: 'Reserva' })).toContainText(money('600,00'));

    // Deleting gives it all back.
    await open(page, 'finance/goals');
    await saveCard(page, 'Reserva').getByRole('button', { name: /Opções/ }).click();
    await page.getByRole('dialog').getByRole('button', { name: 'Editar' }).click();
    await page.getByRole('dialog').getByRole('button', { name: 'Excluir caixinha' }).click();
    await expect(page.getByRole('dialog')).toContainText(/R\$\s600,00 voltam para Conta do banco/);
    await page.getByRole('dialog').getByRole('button', { name: 'Excluir e devolver' }).click();
    await expect(page.locator('.save-card')).toHaveCount(0);
    await open(page, 'account/list');
    await expect(main.locator('.account-row').filter({ hasText: 'Conta do banco' })).toContainText(money('1.000,00'));
});

test('a goal shows how much is saved and how much is missing', async ({ page }) => {
    await open(page, 'finance/goals');
    const form = await openNew(page, 'Nova meta');
    await form.getByRole('textbox', { name: 'Nome da meta' }).fill('Viagem de teste');
    await typeAmount(form.getByRole('textbox', { name: 'Valor da meta' }), '2000');
    await choosePlace(form, 'Numa conta que já tenho');
    await select(page, form, 'Conta', 'Conta do banco');
    await typeAmount(form.getByRole('textbox', { name: 'Já guardado' }), '500');
    await form.getByRole('button', { name: 'Salvar' }).click();
    await expect(form).toBeHidden();

    const main = page.getByRole('main');
    await expect(main).toContainText('25%');
    await expect(main).toContainText(/faltam R\$\s1\.500,00/);
});

test('paying a fixed bill takes the money from the account and unmarking gives it back', async ({ page }) => {
    await open(page, 'finance/bills');
    await page.getByRole('button', { name: 'Nova conta fixa' }).click();
    const bill = page.getByRole('dialog');
    await bill.getByRole('textbox', { name: 'Nome' }).fill('Internet');
    await typeAmount(bill.getByRole('textbox', { name: 'Valor previsto' }), '100');
    await bill.getByRole('button', { name: 'Salvar' }).click();
    await expect(bill).toBeHidden();

    const paid = page.getByRole('row', { name: /Internet/ }).getByRole('checkbox', { name: /Pago/ });
    await paid.click();
    const payment = page.getByRole('dialog');
    await selectCategory(page, payment, 'Categoria', 'Contas da casa', 'Internet');
    await payment.getByRole('button', { name: 'Marcar como paga' }).click();
    await expect(payment).toBeHidden();
    await expect(paid).toBeChecked();

    await open(page, '');
    await expect(page.getByRole('main')).toContainText(money('900,00'));

    await open(page, 'finance/bills');
    await paid.click();
    await expect(paid).not.toBeChecked();
    await open(page, '');
    await expect(page.getByRole('main')).toContainText(money('1.000,00'));
});

test('a new installment purchase starts on the due day of the chosen card', async ({ page }) => {
    await addCard(page);
    await setCardDays(page, '5', '12');
    await open(page, 'finance/installments');
    await page.getByRole('button', { name: 'Nova compra parcelada' }).click();
    const form = page.getByRole('dialog');
    const dueDay = form.getByRole('spinbutton', { name: 'Dia do vencimento' });
    await expect(dueDay).toHaveValue('10');

    await select(page, form, 'Cartão ou conta', CARD);
    await expect(dueDay).toHaveValue('12');
    await select(page, form, 'Cartão ou conta', 'Conta do banco');
    await expect(dueDay).toHaveValue('10');

    // a typed day is kept when the card changes
    await dueDay.fill('20');
    await select(page, form, 'Cartão ou conta', CARD);
    await expect(dueDay).toHaveValue('20');
});

test('closing and due days typed in the card form are the ones the bills use', async ({ page }) => {
    await open(page, 'account/list');
    await page.getByRole('button', { name: 'Nova conta', exact: true }).click();
    const form = page.getByRole('dialog');
    await form.getByRole('textbox', { name: 'Nome da Conta' }).fill(CARD);
    await select(page, form, 'Categoria da Conta', 'Cartão de Crédito');
    await form.getByRole('spinbutton', { name: 'Dia do fechamento' }).fill('28');
    await form.getByRole('spinbutton', { name: 'Dia do vencimento' }).fill('10');
    await form.getByRole('button', { name: 'Adicionar' }).click();
    await expect(form).toBeHidden();

    await open(page, 'finance/bills');
    const days = page.getByRole('main').getByRole('button', { name: 'Fecha dia 28, vence dia 10' });
    await expect(days).toBeVisible();

    // changing only the due day in the card form is saved too
    await open(page, 'account/list');
    await page.getByRole('button', { name: `Ações da conta: ${CARD}` }).click();
    await page.locator('.v-overlay--active .v-list-item').filter({ hasText: 'Editar' }).click();
    const dueDay = form.getByRole('spinbutton', { name: 'Dia do vencimento' });
    await expect(dueDay).toHaveValue('10');
    await dueDay.fill('12');
    await form.getByRole('button', { name: 'Salvar' }).click();
    await expect(form).toBeHidden();

    await open(page, 'finance/bills');
    await expect(page.getByRole('main').getByRole('button', { name: 'Fecha dia 28, vence dia 12' })).toBeVisible();
});

test('a card with only one day asks for the other, and with none says there is no statement', async ({ page }) => {
    await open(page, 'account/list');
    await page.getByRole('button', { name: 'Nova conta', exact: true }).click();
    const form = page.getByRole('dialog');
    await form.getByRole('textbox', { name: 'Nome da Conta' }).fill(CARD);
    await select(page, form, 'Categoria da Conta', 'Cartão de Crédito');
    await expect(form.getByText('a fatura deste cartão não aparece')).toBeVisible();

    await form.getByRole('spinbutton', { name: 'Dia do fechamento' }).fill('28');
    await expect(form.getByText('Informe também o dia do vencimento')).toBeVisible();
    await form.getByRole('button', { name: 'Adicionar' }).click();
    await expect(form).toBeVisible();

    await form.getByRole('spinbutton', { name: 'Dia do vencimento' }).fill('10');
    await form.getByRole('button', { name: 'Adicionar' }).click();
    await expect(form).toBeHidden();
});
