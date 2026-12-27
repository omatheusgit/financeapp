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
    await expect(sheet).toContainText('Meta é um objetivo');
    await sheet.getByText('Fechar').click();
    await expect(sheet).toBeHidden();

    await openPlanned(page, 'Limites');
    await current.getByRole('button', { name: 'Como funciona: Limites de gastos' }).click();
    await expect(sheet).toContainText('a partir de 80%');
    await page.keyboard.press('Escape');
    await expect(sheet).toBeHidden();
});

test('phone: every home block and screen has its "i" next to the title', async ({ page }) => {
    await page.setViewportSize({ width: 360, height: 780 });
    const current = page.locator('.page-current');
    const sheet = page.locator('.explain-tip-sheet.modal-in');
    const tip = (subject: string) => current.getByRole('button', { name: `Como funciona: ${subject}`, exact: true });

    await signUp(page);
    await onboard(page, 'Banco de teste', '1000');

    for (const block of ['Quanto sobra no mês', 'Contas a vencer', 'Limites', 'Meu mês', 'Saldo das contas', 'Últimas movimentações']) {
        await expect(tip(block)).toBeVisible();
    }

    // the eye button is not pushed off a narrow phone
    await expect(current.getByRole('link', { name: 'Ocultar valores' })).toBeInViewport({ ratio: 1 });
    // a long name takes a second line instead of ending in "..."
    const greeting = current.locator('.home-greeting');
    expect(await greeting.evaluate(element => element.scrollWidth <= element.clientWidth)).toBe(true);
    await tip('Início').click();
    await expect(sheet).toContainText('Cada bloco tem o seu');
    await sheet.getByText('Fechar').click();
    await expect(sheet).toBeHidden();

    await openPlanned(page, 'Parcelas');
    await tip('Parcelas').click();
    await expect(sheet).toContainText('Compras parceladas');
    await sheet.getByText('Fechar').click();
    await expect(sheet).toBeHidden();

    await openPlanned(page, 'Patrimônio');
    await tip('Patrimônio').click();
    await expect(sheet).toContainText('menos o que você deve');
});
