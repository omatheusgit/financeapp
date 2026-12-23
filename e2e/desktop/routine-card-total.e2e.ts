import { expect, money, test } from '../fixtures.ts';
import { addAccount, addMovement, onboard, open, setCardDays, signUp } from './app.ts';

const CARD = 'Cartão de teste';

test('a card with old debt: inform only the statement total', async ({ page }) => {
    const main = page.locator('main');

    await test.step('first use, a card and its days', async () => {
        await signUp(page);
        await onboard(page, { accountName: 'Banco de teste', openingBalance: '5000' });
        await addAccount(page, CARD, 'Cartão de Crédito');
        await setCardDays(page, '25', '5');
    });

    // Closing on 25 and due on 5: today is in next month's statement, or the one after from the 26th.
    const openCurrentStatement = async (): Promise<void> => {
        const day = Number(new Intl.DateTimeFormat('en', { day: 'numeric', timeZone: 'America/Sao_Paulo' }).format(new Date()));
        await open(page, 'finance/bills');

        for (let month = 0; month < (day > 25 ? 2 : 1); month++) {
            await main.getByRole('button', { name: 'Próximo mês' }).click();
        }
    };

    const informTotal = async (value: string): Promise<void> => {
        await main.getByRole('button', { name: 'Informar total' }).click();
        const dialog = page.getByRole('dialog');
        const field = dialog.getByRole('textbox', { name: 'Total da fatura' });
        await field.fill(value);
        await field.press('Tab');
        await dialog.getByRole('button', { name: 'Salvar' }).click();
        await expect(dialog).toBeHidden();
    };

    await test.step('inform the total of the statement that is open', async () => {
        await openCurrentStatement();
        await informTotal('1234,56');
        await expect(main.getByText(/Total informado: R\$\s1\.234,56/)).toBeVisible();
        await page.screenshot({ path: 'test-results/card-total-desktop.png' });
    });

    await test.step('it shows on the home screen as spending in its own category', async () => {
        await open(page, '');
        await expect(page.getByText(money('1.234,56')).first()).toBeVisible();
        await open(page, 'transaction/list');
        await expect(main.getByText('Fatura sem detalhes').first()).toBeVisible();
    });

    await test.step('a purchase detailed later comes out of the total', async () => {
        await addMovement(page, { type: 'Saída', amount: '200', description: 'Compra detalhada', newCategory: 'Mercado teste', account: CARD });
        await open(page, 'transaction/list');
        await expect(main.getByText(money('1.034,56')).first()).toBeVisible();
    });

    await test.step('remove the total', async () => {
        await openCurrentStatement();
        await informTotal('0');
        await expect(main.getByText(/Total informado/)).toBeHidden();
    });
});
