import { expect, test } from '../fixtures.ts';
import { onboard, openPlanned, signUp } from './app.ts';

test('phone: an installment purchase fills its bar once and editing does not fill it again', async ({ page }) => {
    const current = page.locator('.page-current');
    const popup = page.locator('.popup.modal-in');
    const row = current.locator('.installments-row');

    await signUp(page);
    await onboard(page, 'Banco de teste', '1000');
    await openPlanned(page, 'Parcelas');

    await current.getByRole('link', { name: 'Nova compra parcelada' }).click();
    await popup.locator('input[type=text]').nth(0).fill('Geladeira');
    await popup.locator('input[type=text]').nth(1).fill('1200');
    await popup.locator('input[type=number]').nth(1).fill('3');
    await popup.locator('select').first().selectOption({ label: 'Banco de teste' });
    await popup.getByText('Categoria', { exact: true }).click();
    const sheet = page.locator('.sheet-modal.modal-in');
    await sheet.getByText('Alimentação', { exact: true }).click();
    await sheet.getByText('Mercado', { exact: true }).click();
    await expect(sheet).toHaveCount(0);
    await popup.getByRole('link', { name: 'Salvar' }).click();
    await expect(popup).toBeHidden();

    await expect(row).toContainText('3/12');
    await expect(current.locator('.installments-grown')).toBeVisible();

    await row.getByText('Geladeira').click();
    await page.getByText('Editar', { exact: true }).click();
    await popup.locator('input[type=text]').nth(0).fill('Geladeira nova');
    await popup.getByRole('link', { name: 'Salvar' }).click();
    await expect(popup).toBeHidden();
    await expect(row).toContainText('Geladeira nova');

    const filling = await current.locator('.installments-list').evaluate(list => list
        .getAnimations({ subtree: true }).filter(a => (a as CSSAnimation).animationName === 'ebk-fill').length);
    expect(filling).toBe(0);
});
