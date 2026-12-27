import { expect, test } from '../fixtures.ts';
import { onboard, open, select, selectCategory, signUp, typeAmount } from './app.ts';

test('an installment purchase fills its bar once and editing does not fill it again', async ({ page }) => {
    await signUp(page);
    await onboard(page, { accountName: 'Conta do banco', openingBalance: '1000' });
    await open(page, 'finance/installments');

    await page.getByRole('button', { name: 'Nova compra parcelada' }).click();
    const form = page.getByRole('dialog');
    await form.getByRole('textbox', { name: 'O que você comprou?' }).fill('Geladeira');
    await typeAmount(form.getByRole('textbox', { name: 'Valor total' }), '1200');
    await form.getByRole('spinbutton', { name: 'Já pagas' }).fill('3');
    await select(page, form, 'Cartão ou conta', 'Conta do banco');
    await selectCategory(page, form, 'Categoria', 'Alimentação', 'Mercado');
    await form.getByRole('button', { name: 'Salvar' }).click();
    await expect(form).toBeHidden();

    const card = page.getByRole('main').locator('.installment-card');
    await expect(card).toContainText('3/12');
    await expect(page.locator('.ebk-grown')).toBeVisible();

    await card.getByRole('button', { name: 'Editar' }).click();
    await form.getByRole('textbox', { name: 'O que você comprou?' }).fill('Geladeira nova');
    await form.getByRole('button', { name: 'Salvar' }).click();
    await expect(form).toBeHidden();
    await expect(card).toContainText('Geladeira nova');

    const running = await card.evaluate(element => element.getAnimations({ subtree: true })
        .filter(a => (a as CSSAnimation).animationName === 'ebk-grow-x').length);
    expect(running).toBe(0);
});
