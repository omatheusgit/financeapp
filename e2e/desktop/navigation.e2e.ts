import { expect, test } from '../fixtures.ts';
import { onboard, open, signUp } from './app.ts';

// Menu entry, tab of the section (null for its first screen), route and text only that screen shows.
const screens: [string, string | null, string, RegExp][] = [
    ['Movimentações', null, 'transaction/list', /Todos os Tipos/],
    ['Movimentações', 'Calendário', 'transaction/list\\?pageType=1', /Todos os Tipos/],
    ['Movimentações', 'Comprovantes', 'transaction/list\\?pageType=2', /Todos os Tipos/],
    ['Movimentações', 'Revisar', 'finance/review', /Revisar/],
    ['Bancos e cartões', null, 'account/list', /Nova conta/],
    ['Bancos e cartões', 'Patrimônio', 'finance/net-worth', /Patrimônio/],
    ['Contas a pagar', null, 'finance/bills', /Nova conta fixa/],
    ['Contas a pagar', 'Parcelas', 'finance/installments', /Nova compra parcelada/],
    ['Contas a pagar', 'Assinaturas', 'finance/subscriptions', /Assinaturas/],
    ['Contas a pagar', 'Fiado', 'finance/third-party', /Empréstimos a conhecidos/],
    ['Limites', null, 'finance/limits', /Novo limite/],
    ['Limites', 'Viagens', 'finance/trips', /Nova viagem/],
    ['Guardar', null, 'finance/goals', /Metas e caixinhas/],
    ['Guardar', 'Conquistas', 'finance/achievements', /primeira conquista/],
    ['Investimentos', null, 'finance/investments', /Nenhum investimento anotado/],
    ['Investimentos', 'Carteira', 'finance/investments\\?pageType=1', /Nenhum investimento anotado/],
    ['Investimentos', 'Proventos', 'finance/investments\\?pageType=3', /Anote um investimento primeiro/],
    ['Relatórios', null, 'finance/reports', /Onde foi o dinheiro/],
    ['Relatórios', 'Projeção', 'finance/projection', /Projeção/],
    ['Relatórios', 'Gráficos', 'statistics/transaction', /Análise Categórica/],
    ['Configurações', null, 'settings/preferences', /Preferências/]
];

test('every screen opens from the menu and its tabs, and the back button returns', async ({ page }) => {
    await signUp(page);
    await onboard(page, { accountName: 'Conta do banco', openingBalance: '1000' });
    const menu = page.getByRole('navigation', { name: 'Menu principal' });

    for (const [entry, tab, route, content] of screens) {
        await test.step(tab ?? entry, async () => {
            await menu.getByRole('link', { name: entry, exact: true }).click();

            if (tab) {
                await page.getByRole('main').getByRole('link', { name: tab, exact: true }).click();
            }

            await expect(page).toHaveURL(new RegExp(`#/${route}`));
            await expect(menu).toBeVisible();
            await expect(page.getByText(content).filter({ visible: true }).first()).toBeVisible();
        });
    }

    await page.goBack();
    await expect(page).toHaveURL(/#\/statistics\/transaction/);
});

test('the explorer stays reachable from the settings', async ({ page }) => {
    await signUp(page);
    await onboard(page, { accountName: 'Conta do banco', openingBalance: '1000' });
    await open(page, 'settings/preferences');
    await page.locator('a[href="#/insights/explorer"]').click();
    await expect(page).toHaveURL(/#\/insights\/explorer/);
});

test('a new transfer does not start with the same account on both sides', async ({ page }) => {
    await signUp(page);
    await onboard(page, { accountName: 'Banco Principal', openingBalance: '1000' });
    await open(page, '');
    await page.getByRole('button', { name: 'Adicionar gasto' }).click();
    const form = page.getByRole('dialog');
    await form.getByRole('tab', { name: 'Transferência' }).click();
    await expect(form.getByRole('button', { name: 'Adicionar', exact: true })).toBeDisabled();
    await expect(form.getByText('Banco Principal')).toHaveCount(1);
});

test('the to-receive page creates the tag it asks for', async ({ page }) => {
    await signUp(page);
    await onboard(page, { accountName: 'Banco Principal', openingBalance: '1000' });
    await open(page, 'finance/third-party');
    const create = page.getByRole('button', { name: 'Criar a tag "De terceiros"' });
    await create.click();
    await expect(create).toBeHidden();
    await expect(page.getByText('Ninguém te deve')).toBeVisible();
});
