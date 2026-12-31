// "Guardar": goals and savings boxes on one screen (ADR-0022, ADR-0023).
import { expect, money, test } from '../fixtures.ts';
import { choosePlace, addAccount, addMovement, onboard, open, openNew, saveCard, select, signUp, typeAmount } from './app.ts';

test('a goal with its own savings box is one card, and money is added to it', async ({ page }) => {
    await signUp(page);
    await onboard(page, { accountName: 'Conta do banco', openingBalance: '1000' });
    await open(page, 'finance/savings');
    await expect(page).toHaveURL(/#\/finance\/goals/);
    const main = page.getByRole('main');

    const form = await openNew(page, 'Nova meta');
    await form.getByRole('textbox', { name: 'Nome da meta' }).fill('Videogame');
    await typeAmount(form.getByRole('textbox', { name: 'Valor da meta' }), '2000');
    await choosePlace(form, 'Numa caixinha nova');
    await form.getByRole('button', { name: 'Salvar' }).click();
    await expect(form).toBeHidden();

    const card = saveCard(page, 'Videogame');
    await expect(card).toContainText('Meta · Caixinha');
    await expect(page.locator('.save-card')).toHaveCount(1);

    // the money comes from the only other account, as a transfer
    await card.getByRole('button', { name: 'Registrar entrada' }).click();
    const money_in = page.getByRole('dialog');
    await typeAmount(money_in.getByRole('textbox', { name: 'Valor' }), '300');
    await select(page, money_in, 'Esse dinheiro já está onde?', 'Sai de Conta do banco');
    await money_in.getByRole('button', { name: 'Salvar' }).click();
    await expect(money_in).toBeHidden();
    await expect(card).toContainText(money('300,00'));
    await expect(main.locator('.save-total')).toContainText(money('300,00'));

    // a box alone has its own "Adicionar", which opens the transfer into it
    const box = await openNew(page, 'Nova caixinha');
    await box.getByRole('textbox', { name: 'Nome da caixinha' }).fill('Reserva');
    await box.getByRole('button', { name: 'Salvar' }).click();
    await expect(box).toBeHidden();
    await saveCard(page, 'Reserva').getByRole('button', { name: 'Adicionar' }).click();
    const transfer = page.getByRole('dialog');
    await expect(transfer).toContainText('Conta do banco');
    await typeAmount(transfer.getByRole('textbox', { name: 'Valor da Transferência de Saída' }), '50');
    await transfer.getByRole('button', { name: 'Adicionar', exact: true }).click();
    await expect(transfer).toBeHidden();
    await expect(main.locator('.save-total')).toContainText(money('350,00'));

    // the reserve is what the server counts: the box of the goal stays out of it
    await addMovement(page, { type: 'Saída', amount: '25', description: 'Mercado teste' });
    await open(page, 'finance/goals');
    const reserve = main.locator('.savings-summary-card').filter({ hasText: 'Reserva de emergência' });
    await expect(reserve).toContainText('Cobre 2 meses das suas saídas');
    await expect(reserve).toContainText(money('50,00'));
});

test('saving more than the account has asks how the money got there', async ({ page }) => {
    await signUp(page);
    await onboard(page, { accountName: 'Conta do banco', openingBalance: '100' });
    await open(page, 'finance/goals');

    const form = await openNew(page, 'Nova meta');
    await form.getByRole('textbox', { name: 'Nome da meta' }).fill('Videogame');
    await typeAmount(form.getByRole('textbox', { name: 'Valor da meta' }), '2000');
    await choosePlace(form, 'Numa caixinha nova');
    await form.getByRole('button', { name: 'Salvar' }).click();
    await expect(form).toBeHidden();

    await saveCard(page, 'Videogame').getByRole('button', { name: 'Registrar entrada' }).click();
    const money_in = page.getByRole('dialog');
    await typeAmount(money_in.getByRole('textbox', { name: 'Valor' }), '500');
    await select(page, money_in, 'Esse dinheiro já está onde?', 'Sai de Conta do banco');
    await money_in.getByRole('button', { name: 'Salvar' }).click();

    const question = page.getByRole('dialog').filter({ hasText: 'Essa conta não tem esse valor' });
    await expect(question).toContainText(money('400,00'));
    await question.getByRole('button', { name: 'Lançar uma entrada' }).click();
    const entry = page.getByRole('dialog').filter({ hasText: 'Nova movimentação' });
    await entry.getByRole('button', { name: 'Adicionar', exact: true }).click();
    await expect(entry).toBeHidden();

    // the form stayed open, and now the money is there
    await money_in.getByRole('button', { name: 'Salvar' }).click();
    await expect(money_in).toBeHidden();
    await expect(saveCard(page, 'Videogame')).toContainText(money('500,00'));
});

test('the missing money transfer arrives in the account that is short', async ({ page }) => {
    await signUp(page);
    await onboard(page, { accountName: 'Conta do banco', openingBalance: '100' });
    await addAccount(page, 'Poupança extra');
    await open(page, 'finance/goals');

    const form = await openNew(page, 'Nova meta');
    await form.getByRole('textbox', { name: 'Nome da meta' }).fill('Videogame');
    await typeAmount(form.getByRole('textbox', { name: 'Valor da meta' }), '2000');
    await choosePlace(form, 'Numa caixinha nova');
    await form.getByRole('button', { name: 'Salvar' }).click();
    await expect(form).toBeHidden();

    await saveCard(page, 'Videogame').getByRole('button', { name: 'Registrar entrada' }).click();
    const money_in = page.getByRole('dialog');
    await typeAmount(money_in.getByRole('textbox', { name: 'Valor' }), '500');
    await select(page, money_in, 'Esse dinheiro já está onde?', 'Sai de Poupança extra');
    await money_in.getByRole('button', { name: 'Salvar' }).click();
    await page.getByRole('button', { name: 'Transferir de outra conta' }).click();

    const entry = page.getByRole('dialog').filter({ hasText: 'Nova movimentação' });
    await expect(entry.locator('.v-input').filter({ hasText: 'Conta de Origem' }).first()).toContainText('Conta do banco');
    await expect(entry.locator('.v-input').filter({ hasText: 'Conta de Destino' }).first()).toContainText('Poupança extra');
});

test('the owner confirms the monthly cost and the steps of the reserve', async ({ page }) => {
    await signUp(page);
    await onboard(page, { accountName: 'Conta do banco', openingBalance: '1000' });
    await open(page, 'finance/goals');

    const box = await openNew(page, 'Nova caixinha');
    await box.getByRole('textbox', { name: 'Nome da caixinha' }).fill('Reserva');
    await box.getByRole('textbox', { name: 'Quanto guardar' }).fill('600');
    await box.getByRole('button', { name: 'Salvar' }).click();
    await expect(box).toBeHidden();

    await addMovement(page, { type: 'Saída', amount: '200', description: 'Mercado teste' });
    await open(page, 'finance/goals');

    const reserve = page.getByRole('main').locator('.savings-summary-card').filter({ hasText: 'Reserva de emergência' });
    await expect(reserve).toContainText('Primeiro passo: 6 meses');
    await reserve.getByRole('button', { name: /Custo por mês: .*200,00.*conferir/ }).click();
    const dialog = page.getByRole('dialog');
    await expect(dialog).toContainText('Inclua as parcelas');
    await typeAmount(dialog.getByRole('textbox', { name: 'Custo por mês' }), '100');

    // the green light cannot come after the full reserve
    await dialog.getByRole('textbox', { name: 'Sinal verde (meses)' }).fill('13');
    await expect(dialog.getByRole('button', { name: 'Salvar' })).toBeDisabled();
    await dialog.getByRole('textbox', { name: 'Sinal verde (meses)' }).fill('3');
    await dialog.getByRole('textbox', { name: 'Reserva completa (meses)' }).fill('6');
    await dialog.getByRole('button', { name: 'Salvar' }).click();
    await expect(dialog).toBeHidden();

    await expect(reserve).toContainText('Cobre 6 meses das suas saídas');
    await expect(reserve).toContainText('Reserva completa: os 6 meses estão cobertos');
    await expect(reserve).toContainText('o indicado são 12 meses');
});
