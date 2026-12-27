import { expect, test } from '../fixtures.ts';
import { onboard, openPlanned, signUp } from './app.ts';

test('phone: the "i" explains a number with a tap and closes with a tap outside', async ({ page }) => {
    const current = page.locator('.page-current');
    const sheet = page.locator('.explain-tip-sheet.modal-in');

    await signUp(page);
    await onboard(page, 'Banco de teste', '1000');

    await current.getByRole('button', { name: 'Como funciona: Quanto sobra no mês' }).click();
    await expect(sheet).toContainText('Caixinhas e empresa ficam fora');
    // the backdrop only takes the tap once the sheet finished opening
    await page.waitForTimeout(800);
    await page.mouse.click(5, 5);
    await expect(sheet).toBeHidden();

    await openPlanned(page, 'Contas a pagar');
    await current.getByRole('button', { name: 'Como funciona: Falta pagar' }).click();
    await expect(sheet).toContainText('Parcelas não entram');
    await sheet.getByText('Fechar').click();
    await expect(sheet).toBeHidden();

    await openPlanned(page, 'Metas e caixinhas');
    await current.getByRole('button', { name: 'Como funciona: Metas' }).click();
    await expect(sheet).toContainText('Caixinha é o dinheiro guardado');
    await sheet.getByText('Fechar').click();
    await expect(sheet).toBeHidden();

    await openPlanned(page, 'Limites');
    await current.getByRole('button', { name: 'Como funciona: Limites' }).click();
    await expect(sheet).toContainText('a partir de 80%');
    await page.keyboard.press('Escape');
    await expect(sheet).toBeHidden();
});
