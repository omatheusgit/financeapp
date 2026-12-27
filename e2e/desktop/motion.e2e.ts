import { type Page } from '@playwright/test';
import { expect, test } from '../fixtures.ts';
import { onboard, open, signUp, typeAmount } from './app.ts';

// Animations that started since the page loaded, other than the drawings of the assistants.
function started(page: Page): Promise<string[]> {
    return page.evaluate(() => (window as unknown as { started: string[] }).started.splice(0));
}

test('screens, tabs and the entry dialog open at once on the computer', async ({ page }) => {
    await page.addInitScript(() => {
        const names: string[] = [];
        (window as unknown as { started: string[] }).started = names;
        document.addEventListener('animationstart', event => {
            if (/^(ebk-rise|ebk-slide|ebk-grow|transaction-list-rise|app-splash)/.test(event.animationName)) {
                names.push(event.animationName);
            }
        });
    });
    await signUp(page);
    await onboard(page, { accountName: 'Conta do banco', openingBalance: '1000' });
    await page.reload();
    const menu = page.getByRole('navigation', { name: 'Menu principal' });

    await menu.getByRole('link', { name: 'Contas a pagar', exact: true }).click();
    await page.getByRole('main').getByRole('link', { name: 'Parcelas', exact: true }).click();
    await menu.getByRole('link', { name: 'Início', exact: true }).click();
    await expect(page.locator('.app-splash')).toHaveCount(0);

    await page.getByRole('button', { name: 'Adicionar gasto' }).click();
    const form = page.getByRole('dialog');
    await typeAmount(form.getByRole('textbox', { name: 'Valor da Saída' }), '12,50');
    await form.getByRole('tab', { name: 'Entrada' }).click();
    await expect(form.getByRole('textbox', { name: 'Valor da Entrada' })).toHaveValue(/12,50/);

    expect(await started(page)).toEqual([]);
});

test('a button still gives in while it is pressed', async ({ page }) => {
    await signUp(page);
    await onboard(page, { accountName: 'Conta do banco', openingBalance: '1000' });
    await open(page, '');

    const button = page.getByRole('button', { name: 'Adicionar gasto' });
    await button.hover();
    await page.mouse.down();
    await expect.poll(() => button.evaluate(element => getComputedStyle(element).transform)).toContain('0.94');
    await page.mouse.up();
});
