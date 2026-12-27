// Conquistas: what was reached and what is closest, on the third tab of "Metas e caixinhas".
import { expect, money, test } from '../fixtures.ts';
import { onboard, open, select, selectCategory, signUp, typeAmount } from './app.ts';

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
