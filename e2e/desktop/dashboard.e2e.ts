// The dashboard of the computer: the grid always closes, nothing is cut and Personalizar keeps
// what was chosen. Each block is added, moved and removed the way a person does it.
import type { Page } from '@playwright/test';
import { expect, test } from '../fixtures.ts';
import { onboard, open, signUp } from './app.ts';

test.use({ viewport: { width: 1366, height: 768 } });

// Every row of the grid fills the whole width and no block has more content than room.
async function expectClosedGrid(page: Page): Promise<void> {
    await expect(page.locator('.overview-dashboard .v-card').first()).toBeVisible();
    await expect.poll(() => page.evaluate(() => {
        const grid = document.querySelector('.overview-dashboard')!;
        const cards = [...grid.querySelectorAll(':scope > * > .v-card')];
        const right = grid.getBoundingClientRect().right;
        const rows = new Map<number, number>();

        for (const card of cards) {
            const box = card.getBoundingClientRect();
            rows.set(Math.round(box.top), Math.max(rows.get(Math.round(box.top)) ?? 0, box.right));
        }

        const holes = [...rows.values()].filter(edge => right - edge > 2).length;
        const cut = cards.filter(card => {
            const body = card.querySelector('.v-card-text');
            return card.scrollHeight - card.clientHeight > 1 || (!!body && body.scrollHeight - body.clientHeight > 1);
        }).map(card => card.className);

        return { holes, cut };
    })).toEqual({ holes: 0, cut: [] });
}

const blocks = (page: Page) => page.locator('.layout-editor-block');

async function types(page: Page): Promise<(string | null)[]> {
    return blocks(page).evaluateAll(items => items.map(item => item.getAttribute('data-type')));
}

test('every block can be added, moved and removed', async ({ page }) => {
    test.slow();
    await signUp(page);
    await onboard(page, { accountName: 'Conta do banco', openingBalance: '1000' });
    await open(page, '');
    await expectClosedGrid(page);

    await page.locator('.customize-home-button').click();
    const palette = page.locator('.layout-editor-palette .v-list-item[data-type]');
    await expect(blocks(page).first()).toBeVisible();
    const initial = await types(page);

    // Add all the blocks left, one by one.
    for (let left = await palette.count(); left > 0; left--) {
        await palette.first().click();
        await expect(palette).toHaveCount(left - 1);
    }

    const all = await types(page);
    expect(all.length).toBeGreaterThan(initial.length);
    expect(new Set(all).size).toBe(all.length);

    // The last one goes to the front with the keyboard.
    const last = all[all.length - 1]!;
    const handle = blocks(page).last().locator('.layout-editor-handle');
    await handle.focus();

    for (let i = 1; i < all.length; i++) {
        await page.keyboard.press('ArrowLeft');
    }

    expect((await types(page))[0]).toBe(last);

    await page.getByRole('button', { name: 'Salvar' }).click();
    await expectClosedGrid(page);

    // What was saved comes back after reloading.
    await page.reload();
    await page.locator('.customize-home-button').click();
    await expect(blocks(page)).toHaveCount(all.length);

    // Remove them one at a time: the grid stays closed all the way down to one block.
    while (await blocks(page).count() > 1) {
        const count = await blocks(page).count();
        await blocks(page).first().getByRole('button', { name: /^Remover / }).click();
        await expect(blocks(page)).toHaveCount(count - 1);

        if (count % 3 === 2) {
            await page.getByRole('button', { name: 'Salvar' }).click();
            await expectClosedGrid(page);
            await page.locator('.customize-home-button').click();
        }
    }
});
