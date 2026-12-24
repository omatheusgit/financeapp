import { expect, money, test } from '../fixtures.ts';
import { addAccount, addMovement, onboard, open, select, signUp, typeAmount } from './app.ts';

const CARD = 'Cartão de teste';

test('a card with old debt: inform only the statement total', async ({ page }) => {
    const main = page.locator('main');

    await test.step('first use, a card and its days', async () => {
        await signUp(page);
        await onboard(page, { accountName: 'Banco de teste', openingBalance: '5000' });
        await addAccount(page, CARD, 'Cartão de Crédito');
    });

    await test.step('"Informar total" asks for the card days first', async () => {
        await open(page, 'finance/bills');
        await main.getByRole('button', { name: 'Informar total' }).click();
        const days = page.getByRole('dialog');
        await expect(days.getByText('primeiro diga os dias')).toBeVisible();
        await days.getByRole('spinbutton', { name: 'Dia do fechamento' }).fill('25');
        await days.getByRole('spinbutton', { name: 'Dia do vencimento' }).fill('5');
        await days.getByRole('button', { name: 'Salvar' }).click();
        const total = page.getByRole('dialog').filter({ hasText: 'Total da fatura' });
        await expect(total).toBeVisible();
        await total.getByRole('button', { name: 'Cancelar' }).click();
        await expect(total).toBeHidden();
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
        // The reloads that follow find nothing new the second time, which is not a failure.
        await page.waitForLoadState('networkidle');
        await expect(page.getByText('Não foi possível atualizar a fatura')).toHaveCount(0);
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

    await test.step('a card created already owing is warned about, and the balance can be cleared', async () => {
        await open(page, 'account/list');
        await page.getByRole('button', { name: 'Nova conta', exact: true }).click();
        const form = page.getByRole('dialog');
        await form.getByRole('textbox', { name: 'Nome da Conta' }).fill('Cartão antigo');
        await select(page, form, 'Categoria da Conta', 'Cartão de Crédito');
        await typeAmount(form.getByRole('textbox', { name: /Valor devido|Saldo/ }).first(), '700');
        await form.getByRole('button', { name: 'Adicionar' }).click();
        await expect(form).toBeHidden();

        await openCurrentStatement();
        const card = main.locator('.bills-card').filter({ hasText: 'Cartão antigo' });
        await card.getByRole('button', { name: 'Informar total' }).click();
        const days = page.getByRole('dialog');
        // The days start empty, so nothing wrong can be saved by just confirming.
        await expect(days.getByRole('button', { name: 'Salvar' })).toBeDisabled();
        await days.getByRole('spinbutton', { name: 'Dia do fechamento' }).fill('25');
        await days.getByRole('spinbutton', { name: 'Dia do vencimento' }).fill('5');
        await days.getByRole('button', { name: 'Salvar' }).click();
        const total = page.getByRole('dialog').filter({ hasText: 'Total da fatura' });
        await expect(total.getByText(/já devendo R\$\s700,00/)).toBeVisible();
        await total.getByRole('button', { name: 'Zerar saldo inicial' }).click();
        await expect(total.getByText(/já devendo/)).toBeHidden();
    });

    await test.step('inform every card in one screen, one of them still without days', async () => {
        await page.getByRole('dialog').getByRole('button', { name: 'Cancelar' }).click();
        await expect(page.getByRole('dialog')).toBeHidden();
        await addAccount(page, 'Cartão novo', 'Cartão de Crédito');
        await openCurrentStatement();
        await main.getByRole('button', { name: 'Total de todos os cartões' }).click();
        const dialog = page.getByRole('dialog');
        const fill = async (name: string, value: string): Promise<void> => {
            const field = dialog.getByRole('textbox', { name, exact: true });
            await field.fill(value);
            await field.press('Tab');
        };
        await fill(CARD, '321,09');
        await fill('Cartão novo', '45,67');
        await expect(dialog.getByRole('button', { name: 'Salvar' })).toBeDisabled();
        await dialog.getByRole('spinbutton', { name: 'Dia do fechamento' }).fill('25');
        await dialog.getByRole('spinbutton', { name: 'Dia do vencimento' }).fill('5');
        await page.waitForTimeout(600); // the labels finish floating
        await page.screenshot({ path: 'test-results/card-totals-desktop.png' });
        await dialog.getByRole('button', { name: 'Salvar' }).click();
        await expect(dialog).toBeHidden();
        await expect(main.getByText(/Total informado: R\$\s321,09/)).toBeVisible();
        await expect(main.getByText(/Total informado: R\$\s45,67/)).toBeVisible();
        await expect(page.getByText('Não foi possível atualizar a fatura')).toBeHidden();
    });
});
