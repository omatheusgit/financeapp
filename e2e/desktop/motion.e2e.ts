import { type Page } from '@playwright/test';
import { expect, test } from '../fixtures.ts';
import { onboard, open, signUp } from './app.ts';

// Names of the animations of the first card and of the block under the tabs.
function animations(page: Page): Promise<{ card: string, content: string }> {
    return page.evaluate(() => ({
        card: getComputedStyle(document.querySelector('.v-main .v-card--variant-elevated')!).animationName,
        content: getComputedStyle(document.querySelector('.page-content-container > :not(.section-bar)')!).animationName
    }));
}

test('a screen rises from the menu, slides between tabs and stays still afterwards', async ({ page }) => {
    await signUp(page);
    await onboard(page, { accountName: 'Conta do banco', openingBalance: '1000' });
    const menu = page.getByRole('navigation', { name: 'Menu principal' });
    const tabs = page.getByRole('main');
    const arrival = page.locator('html');

    await menu.getByRole('link', { name: 'Contas a pagar', exact: true }).click();
    await expect(arrival).toHaveAttribute('data-ebk-nav', 'enter');
    await expect.poll(async () => (await animations(page)).card).toBe('ebk-rise');
    await expect(arrival).toHaveAttribute('data-ebk-nav', 'settled');
    expect((await animations(page)).card).toBe('none');

    await tabs.getByRole('link', { name: 'Parcelas', exact: true }).click();
    await expect(arrival).toHaveAttribute('data-ebk-nav', 'next');
    await expect.poll(() => animations(page)).toEqual({ card: 'none', content: 'ebk-slide-next' });

    await tabs.getByRole('link', { name: 'Do mês', exact: true }).click();
    await expect(arrival).toHaveAttribute('data-ebk-nav', 'prev');
});

test('nothing moves with reduced motion', async ({ page }) => {
    await page.emulateMedia({ reducedMotion: 'reduce' });
    await signUp(page);
    await onboard(page, { accountName: 'Conta do banco', openingBalance: '1000' });
    await open(page, 'finance/bills');

    await expect(page.getByRole('main').getByRole('link', { name: 'Parcelas', exact: true })).toBeVisible();
    await expect.poll(() => animations(page)).toEqual({ card: 'none', content: 'none' });
});
