import { expect, test } from '../fixtures.ts';
import { addMovement, onboard, open, signUp } from './app.ts';

test('the movements flash what was just saved, once, and move no other row', async ({ page }) => {
    await signUp(page);
    await onboard(page, { accountName: 'Conta do banco', openingBalance: '1000' });
    await addMovement(page, { type: 'Saída', amount: '10', description: 'primeiro', newCategory: 'Mercado' });

    // Saved on the home, it flashes when the list shows up for the first time.
    const menu = page.getByRole('navigation', { name: 'Menu principal' });
    await menu.getByRole('link', { name: 'Movimentações', exact: true }).click();
    const flashing = page.locator('.transaction-table-row-saved');
    await expect(flashing).toContainText('primeiro');
    await expect(flashing).toHaveCount(0);

    await addMovement(page, { type: 'Saída', amount: '20', description: 'segundo' });
    await open(page, 'transaction/list?pageType=0&dateType=7');
    await expect(flashing).toHaveCount(1);
    await expect(flashing).toContainText('segundo');
    await expect(flashing).toHaveCount(0);

    // Searching brings the rows back without moving any of them.
    const search = page.getByPlaceholder('Pesquisar descrição da movimentação');
    await search.fill('primeiro');
    await search.press('Enter');
    const row = page.locator('.transaction-table-row-data');
    await expect(row).toHaveCount(1);
    await expect(flashing).toHaveCount(0);
    expect(await row.evaluate(element => getComputedStyle(element).animationName)).toBe('none');
});
