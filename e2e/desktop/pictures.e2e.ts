// The tests open the app at 127.0.0.1 while its "root_url" says localhost, as happens over Tailscale.
import { expect, money, test } from '../fixtures.ts';
import { onboard, open, signUp, typeAmount } from './app.ts';

test('add a picture, keep using the entry and save it', async ({ page }) => {
    await signUp(page);
    await onboard(page, { accountName: 'Conta do banco', openingBalance: '1000' });
    await open(page, 'transaction/list');

    await page.getByRole('button', { name: 'Adicionar', exact: true }).first().click();
    const dialog = page.getByRole('dialog').filter({ hasText: 'movimentação' }).first();
    await typeAmount(dialog.getByRole('textbox', { name: 'Valor da Saída' }), '12');

    // A large photo, drawn here so the repository holds no image.
    const photo = await page.evaluate(() => {
        const canvas = document.createElement('canvas');
        canvas.width = 3000;
        canvas.height = 4000;
        canvas.getContext('2d')!.fillRect(0, 0, 1500, 4000);
        return canvas.toDataURL('image/jpeg').split(',')[1]!;
    });
    const loaded = () => dialog.locator('.transaction-picture img')
        .evaluate((image: HTMLImageElement) => image.complete && image.naturalWidth > 0);
    const addPhoto = async () => {
        const chooser = page.waitForEvent('filechooser');
        await dialog.locator('.transaction-picture-add').click();
        await (await chooser).setFiles({ name: 'photo.jpg', mimeType: 'image/jpeg', buffer: Buffer.from(photo, 'base64') });
        await expect.poll(loaded).toBe(true);
    };

    await dialog.getByRole('tab', { name: 'Imagens' }).click();
    await addPhoto();

    // Remove it and add it again.
    await dialog.locator('.transaction-picture').first().click();
    await page.getByRole('button', { name: 'OK' }).click();
    await expect(dialog.locator('.transaction-picture img')).toHaveCount(0);
    await addPhoto();

    // The type buttons lead back to the fields too, the selected one included.
    const description = dialog.getByRole('textbox', { name: 'Descrição' });

    for (const type of ['Entrada', 'Saída', 'Saída']) {
        await dialog.getByRole('tab', { name: 'Imagens' }).click();
        await expect(description).toBeHidden();
        await dialog.getByRole('tab', { name: type, exact: true }).click();
        await expect(description).toBeVisible();
    }

    await dialog.getByRole('tab', { name: 'Imagens' }).click();
    await dialog.getByRole('tab', { name: 'Informações Básicas' }).click();
    await dialog.getByRole('textbox', { name: 'Descrição' }).fill('Com foto');
    await dialog.getByRole('tab', { name: 'Imagens' }).click();
    await expect.poll(loaded).toBe(true);
    await dialog.getByRole('button', { name: 'Adicionar', exact: true }).click();
    await expect(dialog).toBeHidden();
    await expect(page.getByText(money('12,00')).first()).toBeVisible();
});
