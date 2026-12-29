// "Fiado": money lent and sales on credit (ADR-0037, ADR-0038).
import { expect, money, test } from '../fixtures.ts';
import { onboard, open, select, signUp, typeAmount } from './app.ts';

test('money lent is followed until it comes back', async ({ page }) => {
    await signUp(page);
    await onboard(page, { accountName: 'Conta do banco', openingBalance: '1000' });
    await open(page, 'finance/third-party');
    const main = page.getByRole('main');
    await expect(main).toContainText('Ninguém te deve');

    await page.getByRole('button', { name: 'Novo', exact: true }).click();
    const form = page.getByRole('dialog');
    // the dialog focuses the name once it has opened; typing earlier gets the focus stolen mid-field
    await expect(form.getByRole('textbox', { name: 'Quem te deve' })).toBeFocused();
    await form.getByRole('textbox', { name: 'Quem te deve' }).fill('Amigo Teste');
    await form.getByRole('textbox', { name: 'Descrição' }).fill('Viagem');
    await typeAmount(form.getByRole('textbox', { name: 'Valor inicial' }), '300');
    await form.getByRole('spinbutton', { name: 'Parcelas' }).fill('3');
    await select(page, form, 'Juros', '% ao mês');
    await form.getByRole('textbox', { name: 'Taxa' }).fill('10');
    await expect(form).toContainText(/Total R\$\s390,00 \(juros R\$\s90,00\), 3x de R\$\s130,00/);
    // Enter saves, as in the other forms of the computer
    await form.getByRole('textbox', { name: 'Taxa' }).press('Enter');
    await expect(form).toBeHidden();

    const card = page.locator('.fiado-card');
    await expect(card).toContainText('Emprestei · Viagem');
    await expect(card).toContainText('Em dia');
    await expect(card).toContainText(money('390,00'));
    await expect(main.locator('.fiado-total')).toContainText(money('390,00'));

    await card.getByRole('button', { name: 'Cobrar' }).click();
    const charge = page.getByRole('dialog');
    await expect(charge.getByRole('textbox', { name: 'Mensagem' })).toHaveValue(/Oi, Amigo Teste! Passando pra lembrar da parcela 1 de 3 \(R\$\s130,00\)\./);
    await page.context().grantPermissions(['clipboard-read', 'clipboard-write']);
    await charge.getByRole('button', { name: 'Copiar' }).click();
    await expect(charge).toBeHidden();
    expect(await page.evaluate(() => navigator.clipboard.readText())).toContain('Oi, Amigo Teste!');

    await card.getByRole('button', { name: 'Recebi' }).click();
    const receive = page.getByRole('dialog');
    await expect(receive).toContainText(/Depois ficam faltando R\$\s260,00/);
    await receive.getByRole('button', { name: 'Salvar' }).click();
    await expect(receive).toBeHidden();
    await expect(card).toContainText(/R\$\s130,00 recebidos · faltam R\$\s260,00/);
    await expect(card).toContainText('Parcela 2 de 3');

    await card.getByRole('button', { name: 'Mais juros' }).click();
    const interest = page.getByRole('dialog');
    await interest.getByRole('button', { name: '+10% do que falta' }).click();
    await expect(interest).toContainText(money('416,00'));
    await interest.getByRole('button', { name: 'Salvar' }).click();
    await expect(interest).toBeHidden();
    await expect(card).toContainText(money('416,00'));

    await card.getByRole('button', { name: 'Histórico' }).click();
    const history = page.getByRole('dialog');
    await expect(history).toContainText('Pagamento recebido');
    await expect(history).toContainText('Juros somados');
    await history.getByRole('button', { name: 'Fechar' }).click();
    await expect(history).toBeHidden();

    // giving up: what was lent and did not come back becomes spending
    await card.getByRole('button', { name: 'Calote' }).click();
    const writeOff = page.getByRole('dialog');
    await expect(writeOff).toContainText(/Os R\$\s170,00 que você emprestou/);
    await writeOff.getByRole('button', { name: 'Desistir' }).click();
    await expect(writeOff).toBeHidden();
    await expect(main).toContainText('Nada em aberto');
    await page.getByRole('tab', { name: 'Encerrados' }).click();
    await expect(card).toContainText('Calote');
});

test('a sale on credit is edited, paid whole and deleted', async ({ page }) => {
    await signUp(page);
    await onboard(page, { accountName: 'Conta do banco', openingBalance: '1000' });
    await open(page, 'finance/third-party');

    await page.getByRole('button', { name: 'Novo', exact: true }).click();
    const form = page.getByRole('dialog');
    await expect(form.getByRole('textbox', { name: 'Quem te deve' })).toBeFocused();
    await form.getByText('Vendi fiado', { exact: true }).click();
    await typeAmount(form.getByRole('textbox', { name: 'Valor inicial' }), '50');
    await form.getByRole('button', { name: 'Salvar' }).click();
    await expect(form).toBeHidden();

    const card = page.locator('.fiado-card');
    await expect(card).toContainText('Sem nome');
    await card.getByRole('button', { name: /^Completar/ }).click();
    const edit = page.getByRole('dialog');
    await edit.getByRole('textbox', { name: 'Quem te deve' }).fill('Cliente Teste');
    await edit.getByRole('spinbutton', { name: 'Dia de cobrar (opcional)' }).fill('10');
    await edit.getByRole('button', { name: 'Salvar' }).click();
    await expect(edit).toBeHidden();
    await expect(card).toContainText('Cliente Teste');

    await card.getByRole('button', { name: 'Receber de Cliente Teste' }).click();
    const receive = page.getByRole('dialog');
    await receive.getByRole('button', { name: 'Salvar' }).click();
    await expect(receive).toBeHidden();
    await page.getByRole('tab', { name: 'Encerrados' }).click();
    await expect(card).toContainText('Pago');

    await card.getByRole('button', { name: 'Editar' }).click();
    await page.getByRole('dialog').getByRole('button', { name: 'Apagar' }).click();
    await page.getByRole('dialog').filter({ hasText: 'Apagar este registro?' }).getByRole('button', { name: 'OK' }).click();
    await expect(page.getByRole('main')).toContainText('Ninguém te deve');
});
