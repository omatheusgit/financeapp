import { expect, test } from '../fixtures.ts';
import { onboard, openPlanned, signUp } from './app.ts';

test('phone: a trip fills its bar once and editing does not fill it again', async ({ page }) => {
    const current = page.locator('.page-current');
    const popup = page.locator('.popup.modal-in');
    const list = current.locator('.trips-grown');

    await signUp(page);
    await onboard(page, 'Banco de teste', '1000');
    await openPlanned(page, 'Viagens');

    await current.getByRole('link', { name: 'Nova viagem' }).click();
    await popup.locator('input[type=text]').nth(0).fill('Praia');
    await popup.locator('input[type=date]').nth(0).fill('2030-01-05');
    await popup.locator('input[type=date]').nth(1).fill('2030-01-12');
    await popup.locator('input[type=text]').nth(1).fill('2000');
    await popup.getByRole('link', { name: 'Salvar' }).click();
    await expect(popup).toBeHidden();

    await expect(list).toContainText('Praia');
    await list.getByText('Praia').click();
    await popup.getByText('Editar viagem').click();
    await popup.locator('input[type=text]').nth(0).fill('Praia em janeiro');
    await popup.getByRole('link', { name: 'Salvar' }).click();
    await expect(popup).toBeHidden();
    await expect(list).toContainText('Praia em janeiro');

    const filling = await list.evaluate(element => element
        .getAnimations({ subtree: true }).filter(a => (a as CSSAnimation).animationName === 'ebk-fill').length);
    expect(filling).toBe(0);
});
