// "Fiado": money lent and sales on credit (ADR-0037, ADR-0038).
import { expect, money, test } from '../fixtures.ts';
import { addMovement, onboard, open, select, selectCategory, signUp, typeAmount } from './app.ts';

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

test('an expense and an installment purchase are marked "É fiado" where they are recorded', async ({ page, context }) => {
    await signUp(page);
    await onboard(page, { accountName: 'Conta do banco', openingBalance: '1000' });
    await open(page, '');
    await page.getByRole('button', { name: 'Adicionar gasto' }).click();
    const form = page.getByRole('dialog');
    const amount = form.getByRole('textbox', { name: 'Valor da Saída' });
    const mark = form.getByRole('checkbox', { name: 'É fiado' });
    const who = form.getByRole('textbox', { name: 'Quem? (pode deixar em branco)' });

    // only a new expense can be someone else's, and only with the server at hand
    await form.getByRole('tab', { name: 'Entrada' }).click();
    await expect(mark).toBeHidden();
    await form.getByRole('tab', { name: 'Saída' }).click();
    await context.setOffline(true);
    await expect(mark).toBeHidden();
    await context.setOffline(false);

    await typeAmount(amount, '80');
    await form.getByRole('textbox', { name: 'Descrição' }).fill('Passagem do amigo');
    await mark.check();
    await expect(form).toContainText('Dia de cobrar, parcelas e juros você completa em Fiado.');
    await who.fill('Amigo Teste');
    // the screen behind reloads once the form closes: it stays busy until the fiado is recorded
    let release = () => {};
    const held = new Promise<void>(resolve => release = resolve);
    await page.route('**/finance/loans/add.json', async route => {
        await held;
        await route.continue();
    });
    const requested = page.waitForRequest('**/finance/loans/add.json');
    const recorded = page.waitForResponse(response => response.url().includes('finance/loans/add.json'));
    const saveAndNew = form.getByRole('button', { name: 'Salvar e novo' });
    await saveAndNew.click();
    await requested;
    await expect(saveAndNew).toBeDisabled();
    release();
    expect((await recorded).ok()).toBe(true);
    // the next entry starts unmarked
    await expect(mark).not.toBeChecked();
    await expect(who).toBeHidden();

    // the expense is saved even when the record of who owes it is not
    await page.route('**/finance/loans/add.json', route => route.abort());
    await typeAmount(amount, '12');
    await form.getByRole('textbox', { name: 'Descrição' }).fill('Lanche');
    await mark.check();
    await form.getByRole('button', { name: 'Adicionar', exact: true }).click();
    await expect(form).toBeHidden();
    await expect(page.getByText('O gasto foi salvo, mas o fiado não foi criado.')).toBeVisible();
    await page.unroute('**/finance/loans/add.json');

    await open(page, 'finance/installments');
    await page.getByRole('button', { name: 'Nova compra parcelada' }).click();
    const purchase = page.getByRole('dialog');
    await purchase.getByRole('textbox', { name: 'O que você comprou?' }).fill('Geladeira de teste');
    await typeAmount(purchase.getByRole('textbox', { name: 'Valor total' }), '1200');
    await select(page, purchase, 'Cartão ou conta', 'Conta do banco');
    await selectCategory(page, purchase, 'Categoria', 'Moradia', 'Manutenção');
    await purchase.getByRole('checkbox', { name: 'É fiado' }).check();
    const linked = page.waitForResponse(response => response.url().includes('finance/loans/add.json'));
    await purchase.getByRole('button', { name: 'Salvar' }).click();
    expect((await linked).ok()).toBe(true);

    await open(page, 'finance/third-party');
    const cards = page.locator('.fiado-card');
    await expect(cards).toHaveCount(2);
    await expect(cards.filter({ hasText: 'Amigo Teste' })).toContainText('Emprestei · Passagem do amigo');
    await expect(cards.filter({ hasText: 'Amigo Teste' })).toContainText(money('80,00'));
    await expect(cards.filter({ hasText: 'Geladeira de teste' })).toContainText(money('1.200,00'));
    await expect(page.getByRole('main').locator('.fiado-total')).toContainText(money('1.280,00'));
});

test('money lent and returned stays out of the Home and Reports totals', async ({ page }) => {
    await signUp(page);
    await onboard(page, { accountName: 'Conta do banco', openingBalance: '1000' });
    await addMovement(page, { type: 'Saída', amount: '50', description: 'Padaria' });

    await open(page, 'finance/third-party');
    await page.getByRole('button', { name: 'Novo', exact: true }).click();
    const form = page.getByRole('dialog');
    await expect(form.getByRole('textbox', { name: 'Quem te deve' })).toBeFocused();
    await form.getByRole('textbox', { name: 'Quem te deve' }).fill('Amigo Teste');
    await typeAmount(form.getByRole('textbox', { name: 'Valor inicial' }), '300');
    await select(page, form, 'Juros', '% ao mês');
    await form.getByRole('textbox', { name: 'Taxa' }).fill('10');
    await expect(form).toContainText(/Total R\$\s330,00/);
    await form.getByRole('button', { name: 'Salvar' }).click();
    await expect(form).toBeHidden();

    // the money did leave the account: the list still has it
    await open(page, 'transaction/list');
    await expect(page.getByRole('main')).toContainText(money('300,00'));

    const month = page.locator('.overview-dashboard .month-widget');
    const totals = page.locator('.reports-totals');
    const owed = totals.getByRole('link', { name: /A receber/ });
    await open(page, '');
    await expect(month.locator('.month-widget__amount')).toHaveText(money('50,00'));

    await open(page, 'finance/reports');
    await expect(totals).toContainText(/Saídas\s*R\$\s50,00/);
    await expect(owed).toContainText('Em aberto hoje, de qualquer mês');
    await expect(owed).toContainText(money('330,00'));
    await owed.click();
    await expect(page).toHaveURL(/finance\/third-party/);

    await page.locator('.fiado-card').getByRole('button', { name: 'Recebi' }).click();
    const receive = page.getByRole('dialog');
    await receive.getByRole('button', { name: 'Salvar' }).click();
    await expect(receive).toBeHidden();

    // what was lent coming back is not income; the interest is
    await open(page, '');
    await expect(month.locator('.month-widget__line').filter({ hasText: money('30,00') }).first()).toBeVisible();
    await expect(month.locator('.month-widget__amount')).toHaveText(money('50,00'));
    await expect(month).not.toContainText(money('330,00'));

    const summary = page.waitForResponse(response => response.url().includes('finance/loans/summary.json'));
    await open(page, 'finance/reports');
    await summary;
    await expect(totals).toContainText(/Entradas\s*R\$\s30,00\s*Saídas\s*R\$\s50,00/);
    await expect(owed).toHaveCount(0);
});
