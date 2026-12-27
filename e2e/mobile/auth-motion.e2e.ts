import type { Locator } from '@playwright/test';
import { expect, test } from '../fixtures.ts';
import { onboard, signUp } from './app.ts';

const runningAnimations = (element: Locator) => element.evaluate(node => node.getAnimations({ subtree: true }).length);

test('phone: login and unlock show the five assistants standing still and take typing at once', async ({ page, context }) => {
    await page.goto('/mobile');
    const login = page.locator('.page-current');
    await expect(login.locator('.auth-crew .fa-pet')).toHaveCount(5);
    expect(await runningAnimations(login.locator('.auth-crew'))).toBe(0);
    await login.getByPlaceholder('Sua senha').fill('abc');
    await expect(login.getByPlaceholder('Sua senha')).toBeFocused();

    await signUp(page);
    await onboard(page, 'Banco de teste', '1000');
    await page.locator('.page-current .main-tabbar').getByRole('link', { name: 'Menu', exact: true }).tap();
    await page.locator('.page-current a[href="/settings/app"]').click();
    await page.locator('.page-current').getByRole('link', { name: 'Bloqueio de Aplicativo' }).click();
    await page.locator('.page-current').getByText('Habilitar', { exact: true }).click();
    await page.locator('.sheet-modal.modal-in input').first().pressSequentially('135790');
    await page.locator('.sheet-modal.modal-in').getByText('Continuar', { exact: true }).click();
    await expect(page.locator('.page-current').getByText('Desabilitar', { exact: true })).toBeVisible();

    const reopened = await context.newPage();
    await reopened.goto('/mobile');
    const unlock = reopened.locator('.page-current.unlock-page');
    await expect(unlock.locator('.auth-crew .fa-pet')).toHaveCount(5);
    expect(await runningAnimations(unlock.locator('.auth-crew'))).toBe(0);
    await unlock.locator('input').first().pressSequentially('135790');
    await expect(reopened.locator('.page-current.unlock-page')).toHaveCount(0);
    await expect(reopened.locator('.page-current .main-tabbar')).toBeVisible();
});
