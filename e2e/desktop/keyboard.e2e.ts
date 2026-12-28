import { expect, money, test } from '../fixtures.ts';
import { onboard, open, signUp } from './app.ts';

test('Tab follows the fields of a new entry and Enter saves it once', async ({ page }) => {
    await signUp(page);
    await onboard(page, { accountName: 'Conta do banco', openingBalance: '1000' });
    await open(page, '');

    let saves = 0;
    page.on('request', request => saves += /transactions\/add\.json/.test(request.url()) ? 1 : 0);

    await page.getByRole('button', { name: 'Adicionar gasto' }).click();
    const form = page.getByRole('dialog');
    const amount = form.getByRole('textbox', { name: 'Valor da Saída' });
    await amount.fill('42,50');
    await amount.press('Tab');

    const category = form.getByRole('combobox', { name: 'Categoria' });
    await expect(category).toBeFocused();
    // On a picker Enter opens the list and saves nothing.
    await page.keyboard.press('Enter');
    await expect(page.locator('.two-column-select-menu')).toBeVisible();
    await page.keyboard.press('Escape');
    await expect(page.locator('.two-column-select-menu')).toBeHidden();
    await expect(form).toBeVisible();

    const description = form.getByRole('textbox', { name: 'Descrição' });
    await description.fill('Mercado');
    await description.press('Enter');
    await expect(description).toHaveValue('Mercado\n');
    expect(saves).toBe(0);

    await amount.press('Enter');
    await expect(form).toBeHidden();
    expect(saves).toBe(1);
    await expect(page.getByRole('link', { name: /Conta do banco/ })).toContainText(money('957,50'));
});

test('Enter creates an account from its name', async ({ page }) => {
    await signUp(page);
    await onboard(page, { accountName: 'Conta do banco', openingBalance: '1000' });
    await open(page, 'account/list');
    await page.getByRole('button', { name: 'Nova conta', exact: true }).click();
    const form = page.getByRole('dialog');
    const name = form.getByRole('textbox', { name: 'Nome da Conta' });
    await name.fill('Reserva de teste');
    await name.press('Enter');
    await expect(form).toBeHidden();
    await expect(page.getByRole('main')).toContainText('Reserva de teste');
});
