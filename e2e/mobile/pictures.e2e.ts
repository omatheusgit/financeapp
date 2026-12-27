// The tests open the app at 127.0.0.1 while its "root_url" says localhost, as happens over Tailscale.
import { expect, test } from '../fixtures.ts';
import { onboard, saveMovement, signUp, typeOnPad } from './app.ts';

test('phone: add a picture from the menu and save the movement', async ({ page }) => {
    await signUp(page);
    await onboard(page, 'Conta do banco', '1000');
    await page.locator('.page-current').getByRole('link', { name: 'Nova movimentação' }).click();
    const form = page.locator('.page-current');
    await typeOnPad(page, '1200');
    await form.locator('.quick-entry-category').filter({ hasText: 'Mercado' }).first().click();

    await form.getByRole('link', { name: 'Mais', exact: true }).click();
    await page.locator('.actions-modal.modal-in').getByText('Adicionar Imagem').click();
    const add = form.locator('.transaction-picture-add');
    await expect(add).toBeInViewport();

    const chooser = page.waitForEvent('filechooser');
    await add.click();
    const photo = await page.screenshot();
    await (await chooser).setFiles({ name: 'photo.png', mimeType: 'image/png', buffer: photo });
    await expect.poll(() => form.locator('.transaction-picture img')
        .evaluate((image: HTMLImageElement) => image.complete && image.naturalWidth > 0)).toBe(true);

    await form.locator('.quick-details-header').getByText('Concluído').click();
    await saveMovement(page);
});
