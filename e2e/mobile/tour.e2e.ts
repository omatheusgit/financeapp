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

const screens = 16;

// The card and the highlighted element never overlap.
async function expectUncovered(page: Page): Promise<void> {
    const card = page.locator('.guided-tour__card');
    const hole = page.locator('.guided-tour__hole');

    await expect.poll(async () => {
        const [a, b] = [await card.boundingBox(), await hole.boundingBox()];
        return !!a && !!b && (a.y + a.height <= b.y + 6 || b.y + b.height <= a.y + 6);
    }).toBe(true);
}

test('a new user sees every screen on the phone without the card covering what it shows', async ({ page }) => {
    await page.setViewportSize({ width: 360, height: 780 });
    await signUp(page);
    await skipWizard(page);
    await page.getByRole('button', { name: 'Ver tudo agora' }).click();

    const card = page.locator('.guided-tour__card');
    await expect(card).toContainText('quanto sobra no mês');

    const visited = new Set<string>();

    for (let step = 0; step < 60 && !(await card.getByRole('button', { name: 'Concluir' }).isVisible()); step++) {
        await expect(card).toContainText(/Tela \d+ de/);
        await expectUncovered(page);
        const text = await card.innerText();
        visited.add(/Tela (\d+) de/.exec(text)![1]!);
        await card.getByRole('button', { name: 'Próximo' }).click();
        await expect(card).not.toHaveText(text, { useInnerText: true });
    }

    expect([...visited].map(Number)).toEqual(Array.from({ length: screens }, (_, i) => i + 1));
    await expect(card).toContainText('Toque no "i"');
    const saved = page.waitForResponse(response => response.url().includes('/finance/tour/save.json'));
    await card.getByRole('button', { name: 'Concluir' }).click();
    expect((await (await saved).json()).result).toMatchObject({ seen: true, outcome: 'completed' });

    // again from the Menu, the last screen of the tour
    await page.locator('.page-current').getByRole('link', { name: 'Ver o tour completo' }).click();
    await expect(card).toContainText(`Tela 1 de ${screens}`);
    await card.getByRole('button', { name: 'Sair do tour' }).click();
    await expect(card).toBeHidden();
});

test('page by page on the phone: each screen explains itself on the first visit', async ({ page }) => {
    await page.setViewportSize({ width: 360, height: 780 });
    await signUp(page);
    await skipWizard(page);
    await page.getByRole('button', { name: 'Aos poucos' }).click();

    const card = page.locator('.guided-tour__card');

    for (let step = 0; step < 5; step++) {
        await card.getByRole('button', { name: 'Próximo' }).click();
    }

    await card.getByRole('button', { name: 'Concluir' }).click();

    await page.locator('.page-current').getByRole('link', { name: 'Menu', exact: true }).click();
    await expect(card).toContainText('categorias');
    await card.getByRole('button', { name: 'Entendi' }).click();
    await page.locator('.page-current').getByRole('link', { name: 'Limites de gasto' }).click();
    await expect(card).toContainText('por categoria');
    await card.getByRole('button', { name: 'Não mostrar mais' }).click();
    await expect(card).toBeHidden();
});
