import { expect, test } from '../fixtures.ts';
import { onboard, open, signUp } from './app.ts';

// Menu entry -> text only that screen shows.
const screens: [string, string, RegExp][] = [
    ['Movimentações', 'transaction/list', /Intervalo de Datas/],
    ['Contas', 'account/list', /Lista de Contas/],
    ['Parcelas', 'finance/installments', /Nova compra parcelada/],
    ['Contas e faturas', 'finance/bills', /Nova conta fixa/],
    ['Assinaturas', 'finance/subscriptions', /Assinaturas/],
    ['A receber', 'finance/third-party', /receber/i],
    ['Limites', 'finance/limits', /Novo limite/],
    ['Metas', 'finance/goals', /Nova meta/],
    ['Caixinhas', 'finance/savings', /Nova caixinha/],
    ['Projeção', 'finance/projection', /Projeção/],
    ['Patrimônio', 'finance/net-worth', /Patrimônio/],
    ['Estatísticas', 'statistics/transaction', /Estatísticas/],
    ['Explorador', 'insights/explorer', /Explorador/],
    ['Configurações', 'settings/preferences', /Preferências/]
];

// These two screens render without the menu (bug), so they are checked apart.
for (const [name, route] of [['Revisar', 'finance/review'], ['Relatórios', 'finance/reports']] as const) {
    test(`${name} keeps the menu on screen`, async ({ page }) => {
        await signUp(page);
        await onboard(page, { accountName: 'Conta do banco', openingBalance: '1000' });
        const menu = page.getByRole('navigation', { name: 'Menu principal' });
        await menu.getByRole('link', { name, exact: true }).click();
        await expect(page).toHaveURL(new RegExp(`#/${route}`));
        await expect(menu).toBeVisible();
    });
}

test('every menu entry opens its screen and the back button returns', async ({ page }) => {
    await signUp(page);
    await onboard(page, { accountName: 'Conta do banco', openingBalance: '1000' });
    const menu = page.getByRole('navigation', { name: 'Menu principal' });

    for (const [name, route, content] of screens) {
        await test.step(name, async () => {
            await menu.getByRole('link', { name, exact: true }).click();
            await expect(page).toHaveURL(new RegExp(`#/${route}`));
            await expect(page.getByText(content).filter({ visible: true }).first()).toBeVisible();
        });
    }

    for (const [, route] of screens.slice(0, -1).reverse()) {
        await page.goBack();
        await expect(page).toHaveURL(new RegExp(`#/${route}`));
    }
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
    await page.getByRole('button', { name: 'Criar a tag "De terceiros"' }).click();
    await expect(page.getByText('Nada a receber')).toBeVisible();
});
