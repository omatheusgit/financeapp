import { expect, money, test } from '../fixtures.ts';
import { onboard, openPlanned, signUp } from './app.ts';

test('phone: a paid bill lights up under the paid ones after the server confirms and the total follows', async ({ page }) => {
    const current = page.locator('.page-current');
    const popup = page.locator('.popup.modal-in');
    const toPay = current.locator('.bills-total').first();

    await signUp(page);
    await onboard(page, 'Banco de teste', '1000');
    await openPlanned(page, 'Contas a pagar');

    for (const [name, amount] of [['Internet', '100'], ['Aluguel', '50']]) {
        await current.getByRole('link', { name: 'Nova conta fixa' }).click();
        await popup.locator('input[type=text]').nth(0).fill(name!);
        await popup.locator('input[type=text]').nth(1).fill(amount!);
        await popup.getByRole('link', { name: 'Salvar' }).click();
        await expect(popup).toBeHidden();
    }

    await expect(toPay).toContainText(money('150,00'));
    await current.getByRole('button', { name: 'Pagar Internet' }).click();
    await popup.locator('select').nth(1).selectOption({ label: 'Internet' });
    await expect(page.locator('.bills-just-paid')).toHaveCount(0);
    await popup.getByRole('link', { name: 'Salvar' }).click();

    await expect(current.locator('.bills-just-paid')).toContainText('Internet');
    await expect(toPay).toContainText(money('50,00'));
    await expect(current.locator('.bills-just-paid')).toHaveCount(0);

    await current.getByRole('link', { name: 'Mês anterior' }).click();
    await current.getByRole('link', { name: 'Próximo mês' }).click();
    await expect(toPay).toContainText(money('50,00'));
});
