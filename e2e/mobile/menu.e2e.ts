import type { Page } from '@playwright/test';
import { expect, test } from '../fixtures.ts';
import { addExpense, onboard, openMenu, openPlanned, signUp } from './app.ts';

const current = (page: Page) => page.locator('.page-current');

// Nothing wider than the screen, and every row of the Menu big enough for a finger.
async function expectFits(page: Page): Promise<void> {
    const problems = await current(page).evaluate(screen => {
        const found: string[] = [];

        for (const element of screen.querySelectorAll<HTMLElement>('.menu-list .item-title, .menu-list .item-footer, .menu-status, .menu-square span, .navbar .title, .destination-title, .tabbar-label')) {
            if (element.scrollWidth > element.clientWidth + 1 && getComputedStyle(element).display !== 'inline' || element.getBoundingClientRect().right > window.innerWidth) {
                found.push(`cut: ${element.textContent?.trim()}`);
            }
        }

        for (const element of screen.querySelectorAll<HTMLElement>('.menu-list > ul > li, .menu-square, .main-tabbar .link')) {
            if (element.getBoundingClientRect().height < 44) {
                found.push(`small: ${element.textContent?.trim()}`);
            }
        }

        return found;
    });

    expect(problems).toEqual([]);
}

test('phone: every destination and setting is reachable from the Menu at 360px', async ({ page }) => {
    await page.setViewportSize({ width: 360, height: 780 });
    await signUp(page);
    await onboard(page, 'Banco de teste', '1000');
    await openMenu(page);
    await expectFits(page);

    for (const address of ['/account/list', '/finance/bills', '/finance/limits', '/finance/goals', '/finance/investments', '/finance/achievements', '/finance/reports']) {
        await expect(current(page).locator(`a[href="${address}"]`)).toHaveCount(1);
    }

    // group -> what it holds
    const groups: [string, string[]][] = [
        ['/settings/organize', ['/category/all', '/tag/list', '/template/list']],
        ['/settings/app', ['/settings/textsize', '/app_lock', '/exchange_rates', '/settings/preferences', '/statistic/settings', '/settings/sync', '/settings/browser_caches', '/about']],
        ['/settings/account', ['/user/profile', '/user/2fa', '/user/sessions', '/user/data/management']]
    ];

    for (const [group, addresses] of groups) {
        await current(page).locator(`a[href="${group}"]`).click();
        await expect(current(page).locator('.main-tabbar .tab-link-active')).toContainText('Menu');

        for (const address of addresses) {
            await expect(current(page).locator(`a[href="${address}"]`)).toHaveCount(1);
        }

        await expectFits(page);
        await current(page).locator('.navbar a.back').click();
        await expect(current(page).locator(`a[href="${group}"]`)).toBeVisible();
    }

    for (const label of ['Tema', 'Fuso horário', 'Mudar para a versão desktop']) {
        await current(page).locator('a[href="/settings/app"]').click();
        await expect(current(page).getByText(label).first()).toBeVisible();
        await current(page).locator('.navbar a.back').click();
    }

    await expect(current(page).getByRole('link', { name: 'Ver o tour completo' })).toBeVisible();
    await expect(current(page).getByRole('link', { name: 'Sair' })).toBeVisible();
    await current(page).getByRole('button', { name: 'Como funciona: Menu' }).click();
    await expect(page.locator('.explain-tip-sheet.modal-in')).toContainText('Tudo do app');
});

test('phone: the Menu tells a limit that is over, and the old planning address opens it', async ({ page }) => {
    const popup = page.locator('.popup.modal-in');

    await signUp(page);
    await onboard(page, 'Banco de teste', '1000');
    await openMenu(page);
    await expect(current(page).locator('.menu-status')).toHaveCount(0);

    await addExpense(page, '80', 'Mercado de teste');
    await openPlanned(page, 'Limites');
    await current(page).getByRole('link', { name: 'Novo limite' }).click();
    await popup.locator('select').selectOption({ label: 'Alimentação' });
    await popup.locator('input[type=text]').fill('1');
    await popup.getByRole('link', { name: 'Salvar' }).click();
    await expect(popup).toBeHidden();
    await openMenu(page);
    await expect(current(page).locator('.menu-status')).toHaveText('1 estourado');

    await page.goto('/mobile#!/finance');
    await expect(current(page).locator('.menu-list')).toHaveCount(4);
    await expect(current(page).locator('.main-tabbar .tab-link-active')).toContainText('Menu');
});
