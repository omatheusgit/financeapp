import { expect, test } from '../fixtures.ts';
import { onboard, open, selectCategory, signUp, typeAmount } from './app.ts';

test('a paid bill lights up and moves under the paid ones after the server confirms', async ({ page }) => {
    await signUp(page);
    await onboard(page, { accountName: 'Conta do banco', openingBalance: '1000' });
    await open(page, 'finance/bills');

    for (const [name, amount] of [['Primeira', '100'], ['Segunda', '50']]) {
        await page.getByRole('button', { name: 'Nova conta fixa' }).click();
        const form = page.getByRole('dialog');
        await form.getByRole('textbox', { name: 'Nome' }).fill(name!);
        await typeAmount(form.getByRole('textbox', { name: 'Valor previsto' }), amount!);
        await form.getByRole('button', { name: 'Salvar' }).click();
        await expect(form).toBeHidden();
    }

    const rows = page.getByRole('main').locator('tbody').first().getByRole('row');
    await expect(rows).toHaveText([/Primeira|Segunda/, /Primeira|Segunda/]);
    const first = (await rows.first().innerText()).includes('Primeira') ? 'Primeira' : 'Segunda';

    await rows.first().getByRole('checkbox', { name: /Pago/ }).click();
    const payment = page.getByRole('dialog');
    await selectCategory(page, payment, 'Categoria', 'Contas da casa', 'Internet');
    await expect(page.locator('.bills-just-paid')).toHaveCount(0);
    await payment.getByRole('button', { name: 'Marcar como paga' }).click();

    await expect(page.locator('.bills-just-paid')).toContainText(first);
    await expect(rows).toHaveCount(3);
    await expect(rows.nth(1)).toHaveText('Pagas');
    await expect(rows.nth(2)).toContainText(first);
    await expect(page.locator('.bills-just-paid')).toHaveCount(0);

    await rows.nth(2).getByRole('checkbox', { name: /Pago/ }).click();
    await expect(rows).toHaveCount(2);
});
