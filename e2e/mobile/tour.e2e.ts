import { expect, test } from '../fixtures.ts';
import { signUp } from './app.ts';
import { type Page } from '@playwright/test';

async function skipWizard(page: Page): Promise<void> {
    const skip = page.getByRole('link', { name: 'Pular' });
    const last = page.getByText('Um limite e uma meta').first();

    // account and categories lead to the last step
    for (let step = 0; step < 2 && !await last.isVisible(); step++) {
        await skip.click();
        await page.waitForTimeout(500);
    }

    await skip.click();
    await expect(last).toBeHidden();
}

test('a new user takes the tour on the phone without the card covering what it shows', async ({ page }) => {
    await page.setViewportSize({ width: 360, height: 780 });
    await signUp(page);
    await skipWizard(page);
    await page.getByRole('button', { name: 'Fazer o tour' }).click();

    const card = page.locator('.guided-tour__card');
    const hole = page.locator('.guided-tour__hole');

    for (let step = 1; step <= 5; step++) {
        await expect(card).toContainText(`${step} de 5`);
        // the card and the highlighted element never overlap
        await expect.poll(async () => {
            const [a, b] = [await card.boundingBox(), await hole.boundingBox()];
            return !!a && !!b && (a.y + a.height <= b.y + 6 || b.y + b.height <= a.y + 6);
        }).toBe(true);
        await card.getByRole('button', { name: 'Próximo' }).click();
    }

    await expect(card).toContainText('Toque no "i"');
    const saved = page.waitForResponse(response => response.url().includes('/finance/tour/save.json'));
    await card.getByRole('button', { name: 'Concluir' }).click();
    expect((await (await saved).json()).result).toMatchObject({ seen: true, outcome: 'completed' });

    // again from the Menu, which goes back home first
    await page.locator('.page-current').getByRole('link', { name: 'Menu', exact: true }).click();
    await page.locator('.page-current').getByRole('link', { name: 'Fazer o tour' }).click();
    await expect(card).toContainText('1 de 5');
    await card.getByRole('button', { name: 'Pular tour' }).click();
    await expect(card).toBeHidden();
});
