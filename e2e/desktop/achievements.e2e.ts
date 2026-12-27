// Conquistas: what was reached and what is closest, on the third tab of "Metas e caixinhas".
import { expect, money, test } from '../fixtures.ts';
import { addAccount, onboard, open, select, selectCategory, signUp, typeAmount } from './app.ts';

test('a reached goal becomes an achievement, next to what is still in progress', async ({ page }) => {
    await signUp(page);
    await onboard(page, { accountName: 'Conta do banco', openingBalance: '1000', goal: { name: 'Viagem de teste', amount: '300' } });
    const main = page.getByRole('main');

    await open(page, 'finance/goals');
    await page.getByRole('link', { name: 'Conquistas' }).click();
    await expect(main).toContainText('Sua primeira conquista aparece aqui');
    // the screen has its own sleeping piggy, so the loose one steps aside
    await expect(page.locator('.finance-companion')).toBeHidden();

    await open(page, 'finance/installments');
    await page.getByRole('button', { name: 'Nova compra parcelada' }).click();
    const plan = page.getByRole('dialog');
    await plan.getByRole('textbox', { name: 'O que você comprou?' }).fill('Geladeira de teste');
    await typeAmount(plan.getByRole('textbox', { name: 'Valor total' }), '1200');
    await select(page, plan, 'Cartão ou conta', 'Conta do banco');
    await selectCategory(page, plan, 'Categoria', 'Moradia', 'Manutenção');
    await plan.getByRole('button', { name: 'Salvar' }).click();
    await expect(plan).toBeHidden();

    await open(page, 'finance/goals');
    await page.getByRole('button', { name: 'Guardar dinheiro' }).click();
    const contribution = page.getByRole('dialog');
    await typeAmount(contribution.getByRole('textbox', { name: 'Valor' }), '300');
    await select(page, contribution, 'Onde está o dinheiro?', 'Conta do banco');
    await contribution.getByRole('button', { name: 'Salvar' }).click();
    await expect(contribution).toBeHidden();

    await open(page, 'finance/achievements');
    await expect(main).toContainText('Conquistadas · 1');
    await expect(main).toContainText('Em andamento');
    await expect(main).toContainText('0 de 12 parcelas');
    await expect(page.locator('.finance-companion')).toBeVisible({ timeout: 15_000 });

    await main.getByRole('button', { name: /Meta alcançada.*Viagem de teste/ }).click();
    const detail = page.getByRole('dialog');
    await expect(detail).toContainText(/Conquistada em \p{Ll}+ de \d{4}/u);
    await expect(detail).toContainText(money('300,00'));
    await detail.getByRole('button', { name: 'Fechar' }).click();
    await expect(detail).toBeHidden();

    // the eye of the top bar hides the money here too
    await page.getByRole('button', { name: 'Ocultar valores' }).click();
    await main.getByRole('button', { name: /Viagem de teste/ }).click();
    await expect(detail).toContainText('alvo de');
    await expect(detail).not.toContainText(money('300,00'));
    // not Escape: the dialog ignores it while it is still opening, and stayed over the top bar in CI
    await detail.getByRole('button', { name: 'Fechar' }).click();
    await expect(detail).toBeHidden();

    // the "i" of the screen is in the top bar (ADR-0019)
    await page.getByRole('button', { name: 'Como funciona: Conquistas' }).click();
    await expect(page.getByRole('note')).toContainText('Gastar não gera conquista.');
});

test('paying the statement that finishes a purchase celebrates it, once', async ({ page }) => {
    const card = 'Cartão de teste';
    const main = page.getByRole('main');
    await signUp(page);
    await onboard(page, { accountName: 'Banco de teste', openingBalance: '5000' });
    await addAccount(page, card, 'Cartão de Crédito');

    // bought yesterday: an installment posts at noon of its day. With the card closing on 25 and due
    // on 5, it is in next month's statement, or in the one after when bought from the 26th this month.
    const inSaoPaulo = (time: number): string => new Intl.DateTimeFormat('sv', { timeZone: 'America/Sao_Paulo' }).format(time);
    const bought = inSaoPaulo(Date.now() - 86400000);
    const day = Number(bought.slice(8));
    const monthsAhead = day > 25 && bought.slice(0, 7) === inSaoPaulo(Date.now()).slice(0, 7) ? 2 : 1;

    await open(page, 'finance/installments');
    await page.getByRole('button', { name: 'Nova compra parcelada' }).click();
    const plan = page.getByRole('dialog');
    await plan.getByRole('textbox', { name: 'O que você comprou?' }).fill('Sofá de teste');
    await typeAmount(plan.getByRole('textbox', { name: 'Valor total' }), '150');
    await plan.getByRole('spinbutton', { name: 'Parcelas' }).fill('1');
    await select(page, plan, 'Cartão ou conta', card);
    await selectCategory(page, plan, 'Categoria', 'Moradia', 'Manutenção');
    await plan.getByLabel('Próximo vencimento').fill(bought.slice(0, 7));
    await plan.getByRole('spinbutton', { name: 'Dia do vencimento' }).fill(String(day));
    await plan.getByRole('button', { name: 'Salvar' }).click();
    await expect(plan).toBeHidden();
    await page.getByRole('button', { name: 'Lançar parcelas vencidas agora' }).click();
    await expect(main).toContainText('1/1');

    await open(page, 'finance/bills');

    for (let month = 0; month < monthsAhead; month++) {
        await main.getByRole('button', { name: 'Próximo mês' }).click();
    }

    await main.getByRole('button', { name: 'Definir dias' }).click();
    const days = page.getByRole('dialog');
    await days.getByRole('spinbutton', { name: 'Dia do fechamento' }).fill('25');
    await days.getByRole('spinbutton', { name: 'Dia do vencimento' }).fill('5');
    await days.getByRole('button', { name: 'Salvar' }).click();
    await expect(days).toBeHidden();

    // the month chosen stays
    await expect(main.locator('.bills-card').filter({ hasText: card })).toContainText(/150,00/);
    await main.locator('.bills-card').filter({ hasText: card }).getByRole('checkbox').click();
    const payment = page.getByRole('dialog');
    await payment.getByRole('button', { name: 'Marcar como paga' }).click();
    await expect(payment).toBeHidden();

    const party = page.locator('.finance-celebration');
    await expect(party).toContainText('Compra quitada!');
    await expect(party).toContainText(/Sofá de teste: tudo pago\. R\$\s150,00 por mês deixam de pesar\./);
    await expect(party).toBeHidden();

    await open(page, 'finance/achievements');
    await expect(main).toContainText('Compra quitada: Sofá de teste');
    await expect(main).toContainText('Nova');
    // the loose assistant has nothing new left to tell
    await expect(page.locator('.finance-companion__balloon')).toHaveCount(0);
});
