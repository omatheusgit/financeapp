import { expect, test } from '../fixtures.ts';
import { open, signUp } from './app.ts';
import { type Page } from '@playwright/test';

// The first-run wizard, skipped step by step: what a new user in a hurry does.
async function skipWizard(page: Page): Promise<void> {
    const wizard = page.getByRole('dialog').filter({ hasText: 'Passo' });
    const skip = wizard.getByRole('button', { name: 'Pular' });

    await expect(skip).toBeVisible();

    while (await skip.isVisible()) {
        await skip.click();
        await page.waitForTimeout(300);
    }
}

test('a new user takes the tour once and can take it again', async ({ page }) => {
    await signUp(page);
    await skipWizard(page);
    await page.getByRole('button', { name: 'Fazer o tour' }).click();

    const card = page.locator('.guided-tour__card');
    await expect(card).toContainText('quanto sobra no mês');
    await expect(card).toContainText('1 de 5');
    await card.getByRole('button', { name: 'Próximo' }).click();
    await expect(card).toContainText('Anote cada gasto');
    await card.getByRole('button', { name: 'Voltar' }).click();
    await expect(card).toContainText('1 de 5');

    for (let step = 0; step < 5; step++) {
        await card.getByRole('button', { name: 'Próximo' }).click();

        if (step === 3) {
            await expect(card).toContainText('Em Metas ficam também suas conquistas.');
        }
    }

    await expect(card).toContainText('Pronto!');
    const saved = page.waitForResponse(response => response.url().includes('/finance/tour/save.json'));
    await card.getByRole('button', { name: 'Concluir' }).click();
    await expect(card).toBeHidden();
    expect((await (await saved).json()).result).toMatchObject({ seen: true, outcome: 'completed' });

    // the server remembers it: the wizard runs again on a clean browser and no offer follows
    await page.evaluate(() => Object.keys(localStorage).filter(key => key.startsWith('financeapp_onboarding')).forEach(key => localStorage.removeItem(key)));
    const status = page.waitForResponse(response => response.url().includes('/finance/tour/get.json'));
    await page.reload();
    await skipWizard(page);
    expect((await (await status).json()).result.seen).toBe(true);
    await expect(page.locator('.guided-tour-offer')).toBeHidden();

    // from the avatar menu, out of the home; Esc leaves it
    await open(page, 'finance/goals');
    await page.locator('.app-top-bar .v-avatar').click();
    await page.getByText('Fazer o tour').click();
    await expect(card).toContainText('1 de 5');
    await page.keyboard.press('Escape');
    await expect(card).toBeHidden();

    // and from the foot of an "i"
    await open(page, 'finance/goals');
    await page.getByRole('button', { name: 'Como funciona: Metas' }).click();
    await page.getByRole('note').getByRole('button', { name: 'Fazer o tour' }).click();
    await expect(card).toContainText('1 de 5');
});
