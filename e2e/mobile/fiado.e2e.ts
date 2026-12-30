// "Fiado" on the phone: money lent and sales on credit (ADR-0037, ADR-0038).
import type { Locator, Page } from '@playwright/test';
import { expect, money, test } from '../fixtures.ts';
import { onboard, openPlanned, saveMovement, signUp, typeOnPad } from './app.ts';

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
    await page.context().grantPermissions(['clipboard-read', 'clipboard-write']);
    await page.evaluate(() => navigator.clipboard.writeText(''));
    await popup(page).getByRole('button', { name: 'Copiar' }).click();
    await closed(page);
    expect(await page.evaluate(() => navigator.clipboard.readText())).toContain('Oi, Amigo Teste!');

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
