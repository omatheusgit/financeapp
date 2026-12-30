// "Fiado" on the phone: money lent and sales on credit (ADR-0037, ADR-0038).
import type { Locator, Page } from '@playwright/test';
import { copiedBy, expect, money, test } from '../fixtures.ts';
import { addExpense, onboard, openPlanned, saveMovement, signUp, typeOnPad } from './app.ts';

const current = (page: Page) => page.locator('.page-current');
const popup = (page: Page) => page.locator('.popup.modal-in');
const field = (page: Page, label: string) => popup(page).locator('li').filter({ hasText: label }).locator('input, textarea, select').first();

// every button a finger has to hit, by its layout size: a popup still closing scales the page behind
async function expectTappable(buttons: Locator): Promise<void> {
    for (const button of await buttons.filter({ visible: true }).all()) {
        const size = await button.evaluate(el => ({ width: (el as HTMLElement).offsetWidth, height: (el as HTMLElement).offsetHeight }));
        expect(size.height, await button.innerText()).toBeGreaterThanOrEqual(44);
        expect(size.width, await button.innerText()).toBeGreaterThanOrEqual(44);
    }
}

async function closed(page: Page): Promise<void> {
    await expect(popup(page)).toHaveCount(0);
}

// The day in the time zone of the tests (playwright.config.ts).
function today(): { year: number, month: number, day: number } {
    const [year, month, day] = new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Sao_Paulo' }).format(new Date()).split('-').map(Number);
    return { year: year!, month: month!, day: day! };
}

// As <input type="month"> takes it.
function monthBefore(months: number): string {
    const { year, month } = today();
    return new Date(Date.UTC(year, month - 1 - months, 1)).toISOString().slice(0, 7);
}

test('phone: money lent is followed until it comes back', async ({ page }) => {
    await signUp(page);
    await onboard(page, 'Banco de teste', '1000');
    await openPlanned(page, 'Fiado');
    await expect(current(page)).toContainText('Fiado - agiotagem');
    await expect(current(page)).toContainText('Empréstimos a conhecidos');
    await expect(current(page)).toContainText('Ninguém te deve');
    // the narrowest phones keep "Novo" on screen
    const size = page.viewportSize()!;
    await page.setViewportSize({ width: 360, height: size.height });
    await expect(current(page).locator('.save-new')).toBeInViewport({ ratio: 1 });
    await page.setViewportSize(size);

    await current(page).getByRole('button', { name: 'Novo' }).click();
    await field(page, 'Quem te deve').fill('Amigo Teste');
    await field(page, 'Descrição').fill('Viagem');
    await field(page, 'Valor inicial').fill('300');
    await field(page, 'Parcelas').fill('3');
    await field(page, 'Juros').selectOption({ label: '% ao mês' });
    await field(page, 'Taxa').fill('10');
    await expect(popup(page)).toContainText(/Total R\$\s390,00 \(juros R\$\s90,00\), 3x de R\$\s130,00/);
    await popup(page).locator('.navbar').getByText('Salvar').click();
    await closed(page);

    const card = current(page).locator('.fiado-card');
    await expect(card).toContainText('Emprestei · Viagem');
    await expect(card).toContainText('Em dia');
    await expect(card).toContainText(money('390,00'));
    await expect(current(page).locator('.fiado-total')).toContainText(money('390,00'));
    await expectTappable(card.getByRole('button'));
    await expectTappable(current(page).locator('.fiado-tab, .save-new'));

    await card.getByRole('button', { name: 'Cobrar' }).click();
    await expect(field(page, 'Mensagem')).toHaveValue(/Oi, Amigo Teste! Passando pra lembrar da parcela 1 de 3 \(R\$\s130,00\)\./);
    expect(await copiedBy(page, popup(page).getByRole('button', { name: 'Copiar' })))
        .toMatch(/^Oi, Amigo Teste!.*parcela 1 de 3 \(R\$\s130,00\)/);
    await closed(page);

    await card.getByRole('button', { name: 'Recebi' }).click();
    await expect(popup(page)).toContainText(/Depois ficam faltando R\$\s260,00/);
    await expectTappable(popup(page).getByRole('button'));
    await popup(page).locator('.navbar').getByText('Salvar').click();
    await closed(page);
    await expect(card).toContainText(/R\$\s130,00 recebidos · faltam R\$\s260,00/);
    await expect(card).toContainText('Parcela 2 de 3');

    await card.getByRole('button', { name: 'Mais juros' }).click();
    await popup(page).getByRole('button', { name: '+10% do que falta' }).click();
    await expect(popup(page)).toContainText(money('416,00'));
    await popup(page).locator('.navbar').getByText('Salvar').click();
    await closed(page);
    await expect(card).toContainText(money('416,00'));

    await card.getByRole('button', { name: 'Histórico' }).click();
    await expect(popup(page)).toContainText('Pagamento recebido');
    await expect(popup(page)).toContainText('Juros somados');
    await popup(page).locator('.navbar').getByText('Fechar').click();
    await closed(page);

    await card.getByRole('button', { name: 'Calote' }).click();
    await expect(popup(page)).toContainText(/Os R\$\s170,00 que você emprestou/);
    await popup(page).getByRole('button', { name: 'Desistir' }).click();
    await closed(page);
    await expect(current(page)).toContainText('Nada em aberto');
    await current(page).getByRole('tab', { name: 'Encerrados' }).click();
    await expect(card).toContainText('Calote');
});

test('phone: a sale on credit is edited, paid whole and deleted', async ({ page }) => {
    await signUp(page);
    await onboard(page, 'Banco de teste', '1000');
    await openPlanned(page, 'Fiado');

    await current(page).getByRole('button', { name: 'Novo' }).click();
    await popup(page).getByRole('button', { name: 'Vendi fiado' }).click();
    await field(page, 'Valor inicial').fill('50');
    await popup(page).locator('.navbar').getByText('Salvar').click();
    await closed(page);

    const card = current(page).locator('.fiado-card');
    await expect(card).toContainText('Sem nome');
    await card.getByRole('button', { name: /^Completar/ }).click();
    await field(page, 'Quem te deve').fill('Cliente Teste');
    await field(page, 'Dia de cobrar').fill('10');
    await popup(page).locator('.navbar').getByText('Salvar').click();
    await closed(page);
    await expect(card).toContainText('Cliente Teste');

    await card.getByRole('button', { name: 'Receber de Cliente Teste' }).click();
    await popup(page).locator('.navbar').getByText('Salvar').click();
    await closed(page);
    await current(page).getByRole('tab', { name: 'Encerrados' }).click();
    await expect(card).toContainText('Pago');

    // cancelling the deletion keeps the record and raises nothing (#603)
    await card.getByRole('button', { name: 'Editar' }).click();
    await popup(page).getByRole('button', { name: 'Apagar' }).click();
    await page.locator('.dialog.modal-in').getByText('Cancelar').click();
    await popup(page).getByRole('button', { name: 'Apagar' }).click();
    await page.locator('.dialog.modal-in').getByText('OK').click();
    await closed(page);
    await expect(current(page)).toContainText('Ninguém te deve');
});

test('phone: a tagged expense is turned into a loan', async ({ page }) => {
    await signUp(page);
    await onboard(page, 'Banco de teste', '1000');
    await openPlanned(page, 'Fiado');
    await current(page).getByRole('button', { name: 'Criar a tag "De terceiros"' }).click();
    await expect(current(page).getByRole('button', { name: 'Criar a tag "De terceiros"' })).toHaveCount(0);

    await current(page).getByRole('link', { name: 'Nova movimentação' }).click();
    await typeOnPad(page, '80');
    await current(page).locator('.quick-entry-category').filter({ hasText: 'Mercado' }).first().click();
    await current(page).getByRole('textbox', { name: /descrição/i }).fill('Passagem do amigo');
    await current(page).locator('.quick-entry-tags').click();
    const tags = page.locator('.sheet-modal.modal-in');
    await tags.getByText('De terceiros').click();
    await tags.locator('.toolbar .right .button').click();
    await saveMovement(page);

    await openPlanned(page, 'Fiado');
    const unlinked = current(page).locator('.fiado-unlinked');
    await expect(unlinked).toContainText('Passagem do amigo');
    await unlinked.getByRole('button', { name: 'Transformar em fiado' }).click();
    await expect(field(page, 'Valor inicial')).toHaveValue('80,00');
    await field(page, 'Quem te deve').fill('Amigo Teste');
    await popup(page).locator('.navbar').getByText('Salvar').click();
    await closed(page);
    await expect(current(page).locator('.fiado-card')).toContainText(money('80,00'));
    await expect(unlinked).toHaveCount(0);
});

test('phone: an expense and an installment purchase are marked "É fiado" where they are recorded', async ({ page, context }) => {
    await signUp(page);
    await onboard(page, 'Banco de teste', '1000');
    const mark = current(page).locator('.fiado-mark');
    const who = current(page).getByRole('textbox', { name: 'Quem? (pode deixar em branco)' });

    await current(page).getByRole('link', { name: 'Nova movimentação' }).click();
    // only a new expense can be someone else's, and only with the server at hand
    await expect(mark).toBeVisible();
    await current(page).locator('.quick-entry-type').getByText('Entrada', { exact: true }).click();
    await expect(mark).toHaveCount(0);
    await current(page).locator('.quick-entry-type').getByText('Saída', { exact: true }).click();
    await context.setOffline(true);
    await expect(mark).toHaveCount(0);
    await context.setOffline(false);

    await typeOnPad(page, '80');
    await current(page).locator('.quick-entry-category').filter({ hasText: 'Mercado' }).first().click();
    await current(page).getByRole('textbox', { name: /descrição/i }).fill('Passagem do amigo');
    await mark.locator('.toggle').click();
    await expect(mark).toContainText('Dia de cobrar, parcelas e juros você completa em Fiado.');
    await who.fill('Amigo Teste');
    // the screen behind reloads once the form closes: it stays until the fiado is recorded
    let release = () => {};
    const held = new Promise<void>(resolve => release = resolve);
    await page.route('**/finance/loans/add.json', async route => {
        await held;
        await route.continue();
    });
    const requested = page.waitForRequest('**/finance/loans/add.json');
    const recorded = page.waitForResponse(response => response.url().includes('finance/loans/add.json'));
    await current(page).locator('.quick-entry-save').click();
    await requested;
    await expect(page).toHaveURL(/transaction\/add/);
    await expect(current(page).locator('.quick-entry-save')).toHaveClass(/disabled/);
    release();
    expect((await recorded).ok()).toBe(true);
    await expect(page).not.toHaveURL(/transaction\/add/);

    // the next entry starts unmarked
    await page.locator('.finance-celebration, .quick-entry-toast').getByText('Lançar outro').click();
    await expect(mark).toBeVisible();
    await expect(who).toHaveCount(0);

    // the expense is saved even when the record of who owes it is not
    await page.route('**/finance/loans/add.json', route => route.abort());
    await typeOnPad(page, '12');
    await current(page).locator('.quick-entry-category').filter({ hasText: 'Mercado' }).first().click();
    await mark.locator('.toggle').click();
    await saveMovement(page);
    const warning = page.locator('.dialog.modal-in');
    await expect(warning).toContainText('O gasto foi salvo, mas o fiado não foi criado.');
    await warning.getByText('OK').click();
    await page.unroute('**/finance/loans/add.json');

    // connection gone after marking: the expense waits on the device and the person is told
    await page.goto('/mobile');
    await current(page).getByRole('link', { name: 'Nova movimentação' }).click();
    await typeOnPad(page, '7');
    await current(page).locator('.quick-entry-category').filter({ hasText: 'Mercado' }).first().click();
    await mark.locator('.toggle').click();
    await context.setOffline(true);
    let asked = 0;
    const count = (request: { url(): string }) => { if (request.url().includes('finance/loans/add.json')) asked++; };
    page.on('request', count);
    await current(page).locator('.quick-entry-save').click();
    await expect(warning).toContainText('O gasto foi salvo, mas o fiado não foi criado.');
    await warning.getByText('OK').click();
    await expect(page.locator('.offline-queue-chip')).toContainText('1');
    expect(asked).toBe(0);
    page.off('request', count);
    await context.setOffline(false);
    await page.goto('/mobile');

    await openPlanned(page, 'Parcelas');
    await page.getByRole('link', { name: 'Nova compra parcelada' }).click();
    await field(page, 'O que você comprou?').fill('Geladeira de teste');
    await field(page, 'Valor total').fill('1200');
    await field(page, 'Cartão ou conta').selectOption({ label: 'Banco de teste' });
    await popup(page).locator('li').filter({ hasText: 'Categoria' }).getByText('Nenhum').click();
    const picker = page.locator('.sheet-modal.modal-in, .popover.modal-in').last();
    await picker.getByText('Moradia', { exact: true }).click();
    await picker.getByText('Manutenção', { exact: true }).click();
    await expect(picker).toBeHidden();
    await popup(page).locator('.fiado-mark .toggle').click();
    const linked = page.waitForResponse(response => response.url().includes('finance/loans/add.json'));
    await popup(page).locator('.navbar').getByText('Salvar').click();
    expect((await linked).ok()).toBe(true);
    await closed(page);

    await current(page).locator('.section-tabs').getByRole('link', { name: 'Fiado', exact: true }).click();
    const cards = current(page).locator('.fiado-card');
    await expect(cards).toHaveCount(2);
    await expect(cards.filter({ hasText: 'Amigo Teste' })).toContainText(money('80,00'));
    await expect(cards.filter({ hasText: 'Geladeira de teste' })).toContainText(money('1.200,00'));
});

test('phone: money lent and returned stays out of the Home and Reports totals', async ({ page }) => {
    await signUp(page);
    await onboard(page, 'Banco de teste', '1000');
    await addExpense(page, '50', 'Padaria');

    await openPlanned(page, 'Fiado');
    await current(page).getByRole('button', { name: 'Novo' }).click();
    await field(page, 'Quem te deve').fill('Amigo Teste');
    await field(page, 'Valor inicial').fill('300');
    await field(page, 'Juros').selectOption({ label: '% ao mês' });
    await field(page, 'Taxa').fill('10');
    await expect(popup(page)).toContainText(/Total R\$\s330,00/);
    await popup(page).locator('.navbar').getByText('Salvar').click();
    await closed(page);
    await expect(current(page).locator('.fiado-card')).toContainText(money('330,00'));

    const spent = current(page).locator('.home-month-amount');
    const totals = current(page).locator('.reports-totals');
    const owed = totals.locator('.reports-owed');
    await page.goto('/mobile');
    await expect(spent).toHaveText(money('50,00'));

    await openPlanned(page, 'Relatórios');
    await expect(totals).toContainText(/Saídas\s*R\$\s50,00/);
    await expect(owed).toContainText('Em aberto hoje, de qualquer mês');
    await expect(owed).toContainText(money('330,00'));
    await owed.click();
    await expect(current(page)).toContainText('Fiado - agiotagem');

    await current(page).locator('.fiado-card').getByRole('button', { name: 'Recebi' }).click();
    await popup(page).locator('.navbar').getByText('Salvar').click();
    await closed(page);

    // what was lent coming back is not income; the interest is
    await page.goto('/mobile');
    await expect(spent).toHaveText(money('50,00'));
    const summary = page.waitForResponse(response => response.url().includes('finance/loans/summary.json'));
    await openPlanned(page, 'Relatórios');
    await summary;
    await expect(totals).toContainText(/Entradas\s*R\$\s30,00\s*Saídas\s*R\$\s50,00/);
    await expect(owed).toHaveCount(0);
});

// The home reminder: one sale on credit late and one due today, both relative to today.
async function addSale(page: Page, person: string, amount: string, monthsAgo: number, day: number): Promise<void> {
    await current(page).getByRole('button', { name: 'Novo' }).click();
    await popup(page).getByRole('button', { name: 'Vendi fiado' }).click();
    await field(page, 'Quem te deve').fill(person);
    await field(page, 'Valor inicial').fill(amount);
    await field(page, 'Dia de cobrar').fill(String(day));
    await field(page, 'Primeiro mês').fill(monthBefore(monthsAgo));
    await popup(page).locator('.navbar').getByText('Salvar').click();
    await closed(page);
}

test('phone: the Home reminds of a fiado due, until it is received', async ({ page }) => {
    await signUp(page);
    await onboard(page, 'Banco de teste', '1000');
    const reminder = current(page).locator('.fiado-reminder');
    const spent = current(page).locator('.home-month-amount');
    await expect(spent).toBeVisible();
    await expect(reminder).toHaveCount(0);

    await openPlanned(page, 'Fiado');
    await addSale(page, 'Amiga Teste', '50', 0, today().day);
    await addSale(page, 'Cliente Teste', '70', 2, 1);
    await expect(current(page).locator('.fiado-card')).toHaveCount(2);

    await page.goto('/mobile');
    const late = reminder.locator('.fiado-reminder-item').first();
    const dueToday = reminder.locator('.fiado-reminder-item').last();
    await expect(late).toContainText(/Pagamento de Cliente Teste atrasado desde \d/);
    await expect(late).toContainText(money('70,00'));
    await expect(dueToday).toContainText('Hoje é dia de Amiga Teste te pagar');
    await expect(reminder.getByRole('link', { name: 'ver todos' })).toBeVisible();
    await expectTappable(reminder.getByRole('button'));

    await late.getByRole('button', { name: 'Cobrar' }).click();
    await expect(field(page, 'Mensagem')).toHaveValue(/Oi, Cliente Teste!.*R\$\s70,00/);
    expect(await copiedBy(page, popup(page).getByRole('button', { name: 'Copiar' }))).toMatch(/^Oi, Cliente Teste!.*R\$\s70,00/);
    await closed(page);

    for (const amount of ['70,00', '50,00']) {
        await reminder.locator('.fiado-reminder-item').first().getByRole('button', { name: 'Recebi' }).click();
        await expect(popup(page)).toContainText(money(amount));
        const paid = page.waitForResponse(response => response.url().includes('finance/loans/payments/add.json'));
        const reloaded = page.waitForResponse(response => response.url().includes('finance/loans/summary.json'));
        await popup(page).locator('.navbar').getByText('Salvar').click();
        expect((await paid).ok()).toBe(true);
        await reloaded;
        await closed(page);
        await expect(reminder.getByText(money(amount))).toHaveCount(0);
    }

    await expect(reminder).toHaveCount(0);

    await page.route('**/finance/loans/summary.json', route => route.abort());
    await page.reload();
    await expect(spent).toBeVisible();
    await expect(reminder).toHaveCount(0);
});

test('phone: a purchase marked "É fiado" cannot be lowered below what was lent', async ({ page }) => {
    await signUp(page);
    await onboard(page, 'Banco de teste', '1000');
    await openPlanned(page, 'Parcelas');

    const plan = current(page).locator('li.finance-progress-item');
    const actions = page.locator('.actions-modal.modal-in');
    const alert = page.locator('.dialog.modal-in');
    const total = popup(page).locator('input[inputmode=decimal]');
    const save = () => popup(page).locator('.navbar').getByText('Salvar').click();

    async function buy(value: string): Promise<void> {
        await page.getByRole('link', { name: 'Nova compra parcelada' }).click();
        await field(page, 'O que você comprou?').fill('Geladeira de teste');
        await total.fill(value);
        await field(page, 'Cartão ou conta').selectOption({ label: 'Banco de teste' });
        await popup(page).locator('li').filter({ hasText: 'Categoria' }).getByText('Nenhum').click();
        const picker = page.locator('.sheet-modal.modal-in, .popover.modal-in').last();
        await picker.getByText('Moradia', { exact: true }).click();
        await picker.getByText('Manutenção', { exact: true }).click();
        await expect(picker).toBeHidden();
        await popup(page).locator('.fiado-mark .toggle').click();
        const linked = page.waitForResponse(response => response.url().includes('finance/loans/add.json'));
        await save();
        expect((await linked).ok()).toBe(true);
        await closed(page);
    }

    async function changeTotal(value: string): Promise<void> {
        await plan.locator('a.item-link').click();
        await actions.getByText('Editar', { exact: true }).click();
        await total.fill(value);
        await save();
    }

    await buy('1200');
    await changeTotal('900');
    await expect(alert).toContainText(/O valor emprestado em Fiado é R\$\s1\.200,00\..*apague o registro em Fiado e esta compra parcelada/);
    await alert.getByText('OK').click();
    // equal to what was lent is allowed, and above it too
    await total.fill('1200');
    await save();
    await closed(page);
    await changeTotal('1500');
    await closed(page);
    await expect(plan).toContainText(money('1.500,00'));

    // the advice of the message
    await page.goto('/mobile');
    await openPlanned(page, 'Fiado');
    await current(page).locator('.fiado-card').getByRole('button', { name: 'Editar' }).click();
    await popup(page).getByRole('button', { name: 'Apagar' }).click();
    await alert.getByText('OK').click();
    await closed(page);
    await expect(current(page)).toContainText('Ninguém te deve');

    await page.goto('/mobile');
    await openPlanned(page, 'Parcelas');
    await plan.locator('a.item-link').click();
    await actions.getByText('Excluir', { exact: true }).click();
    await alert.getByText('OK').click();
    await expect(plan).toHaveCount(0);
    await buy('900');

    await page.goto('/mobile');
    await openPlanned(page, 'Fiado');
    await expect(current(page).locator('.fiado-card')).toHaveCount(1);
    await expect(current(page).locator('.fiado-card')).toContainText(money('900,00'));
});
