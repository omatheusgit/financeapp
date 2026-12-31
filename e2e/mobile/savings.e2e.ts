import { expect, money, test } from '../fixtures.ts';
import { addExpense, onboard, openPlanned, signUp } from './app.ts';

test('a savings box says what can be withdrawn only when it knows the rule', async ({ page }) => {
    await signUp(page);
    await onboard(page, 'Conta do banco', '1000');
    await openPlanned(page, 'Metas e caixinhas');

    const current = page.locator('.page-current');
    await current.getByRole('button', { name: 'Novo' }).click();
    await page.locator('.actions-modal.modal-in').getByText('Nova caixinha').click();
    const form = page.locator('.popup.modal-in');
    await form.locator('li').filter({ hasText: 'Nome da caixinha' }).locator('input').fill('Reserva');
    await form.locator('li').filter({ hasText: 'Quanto guardar' }).locator('input').fill('1000');
    await form.getByText('Salvar', { exact: true }).click();
    await expect(form).toBeHidden();

    await expect(current).toContainText(money('1.000,00'));
    await expect(current).toContainText('Líquido estimado');
    await expect(current).not.toContainText('Dá para sacar hoje');

    // money is added from the box itself, as a transfer that says where it came from
    for (const add of [current.locator('.save-card .save-add'), current.locator('.save-card .save-main')]) {
        await expect(add).toBeVisible();
    }

    await current.locator('.save-card').getByRole('button', { name: 'Adicionar' }).last().click();
    await expect(page.locator('.page-current')).toContainText('Nova movimentação');
    await expect(page.locator('.page-current')).toContainText('Entrada');
    await page.goBack();
    await expect(current).toContainText(money('1.000,00'));

    await current.getByText('Informar quando posso sacar').click();
    await form.locator('select').filter({ hasText: 'Ainda não sei' }).selectOption('daily');
    await form.getByText('Salvar', { exact: true }).click();
    await expect(form).toBeHidden();
    await expect(current).toContainText('Dá para sacar hoje');

    await current.getByRole('button', { name: 'Como funciona: Quando posso sacar' }).click();
    const sheet = page.locator('.explain-tip-sheet.modal-in');
    await expect(sheet).toContainText('Liquidez diária');
    await sheet.getByText('Fechar').click();
    await expect(sheet).toBeHidden();

    // the purpose is on the card, and deleting gives the money back to where it came from
    await expect(current.locator('.save-card')).toContainText('Caixinha · Reserva de emergência');
    await current.locator('.save-card').getByRole('button', { name: 'Editar' }).click();
    await form.getByText('Excluir caixinha').click();
    await expect(form).toContainText('voltam para Conta do banco');
    await form.getByText('Excluir e devolver').click();
    await expect(current.locator('.save-card')).toHaveCount(0);
});

test('the emergency reserve says how many months of spending it covers', async ({ page }) => {
    await signUp(page);
    await onboard(page, 'Conta do banco', '1000');
    await openPlanned(page, 'Metas e caixinhas');

    const current = page.locator('.page-current');
    await current.getByRole('button', { name: 'Novo' }).click();
    await page.locator('.actions-modal.modal-in').getByText('Nova caixinha').click();
    const form = page.locator('.popup.modal-in');
    await form.locator('li').filter({ hasText: 'Nome da caixinha' }).locator('input').fill('Reserva');
    await form.locator('li').filter({ hasText: 'Quanto guardar' }).locator('input').fill('600');
    await form.getByText('Salvar', { exact: true }).click();
    await expect(form).toBeHidden();

    await page.goto('/mobile');
    await addExpense(page, '200', 'Mercado teste');
    await openPlanned(page, 'Metas e caixinhas');
    await page.reload();

    await expect(current).toContainText('Cobre 3 meses das suas saídas');
    await expect(current).toContainText(money('600,00'));
});

test('the owner confirms the monthly cost of the reserve', async ({ page }) => {
    await signUp(page);
    await onboard(page, 'Conta do banco', '1000');
    await openPlanned(page, 'Metas e caixinhas');

    const current = page.locator('.page-current');
    await current.getByRole('button', { name: 'Novo' }).click();
    await page.locator('.actions-modal.modal-in').getByText('Nova caixinha').click();
    const form = page.locator('.popup.modal-in');
    await form.locator('li').filter({ hasText: 'Nome da caixinha' }).locator('input').fill('Reserva');
    await form.locator('li').filter({ hasText: 'Quanto guardar' }).locator('input').fill('600');
    await form.getByText('Salvar', { exact: true }).click();
    await expect(form).toBeHidden();

    await page.goto('/mobile');
    await addExpense(page, '200', 'Mercado teste');
    await openPlanned(page, 'Metas e caixinhas');
    await page.reload();

    await expect(current).toContainText('Primeiro passo: 6 meses');
    await current.getByRole('button', { name: /Custo por mês: .*200,00.*conferir/ }).click();
    const popup = page.locator('.popup.modal-in');
    const cost = popup.locator('li').filter({ hasText: 'Custo por mês' }).locator('input');
    await expect(cost).toHaveValue('200,00');
    await expect(popup).toContainText('Inclua as parcelas');
    await cost.fill('100');
    await popup.getByText('Salvar', { exact: true }).click();
    await expect(popup).toBeHidden();

    await expect(current).toContainText('Cobre 6 meses das suas saídas');
    await expect(current).toContainText('Sinal verde');
    await expect(current.getByRole('button', { name: /Custo por mês: .*100,00/ })).toBeVisible();
});
