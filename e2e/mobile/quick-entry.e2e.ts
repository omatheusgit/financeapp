// The quick entry says where the money comes from, and keeps tags and the extra details close (#509).
import { expect, test } from '../fixtures.ts';
import { onboard, signUp } from './app.ts';

test('account, tags and details of a new movement', async ({ page }) => {
    await signUp(page);
    await onboard(page, 'Conta de teste', '500,00');
    const current = page.locator('.page-current');
    await current.getByRole('link', { name: 'Nova movimentação' }).click();
    const account = current.locator('.quick-entry-field');

    await expect(account).toContainText('Saiu deConta de teste');
    await expect(account).toContainText(/R\$\s500,00/);
    await current.locator('.quick-entry-type').getByText('Entrada', { exact: true }).click();
    await expect(account).toContainText('Entrou emConta de teste');
    await account.click();
    const picker = page.locator('.account-picker.modal-in');
    await expect(picker).toContainText('Entrou em');
    await picker.locator('li').filter({ hasText: 'Conta de teste' }).click();
    await expect(picker).toBeHidden();

    await current.locator('.quick-entry-tags').click();
    await expect(page.locator('.sheet-modal.modal-in').getByText('Adicionar nova tag')).toBeVisible();
    await page.locator('.sheet-modal.modal-in .sheet-close').click();
    await expect(page.locator('.sheet-modal.modal-in')).toBeHidden();

    await current.locator('.quick-entry-button').filter({ hasText: 'Detalhes' }).click();
    const details = current.locator('.quick-details');
    await expect(details.getByText('Localização Geográfica')).toBeHidden();
    await details.getByRole('link', { name: 'Mais: fuso horário e localização' }).click();
    await expect(details.getByText('Localização Geográfica')).toBeVisible();
    await expect(details.getByText('Fuso Horário da Movimentação').first()).toBeVisible();
});
