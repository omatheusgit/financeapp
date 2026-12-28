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

const screens = 17;

test('a new user sees every screen once and can leave and replay it', async ({ page }) => {
    await signUp(page);
    await skipWizard(page);
    await page.getByRole('button', { name: 'Ver tudo agora' }).click();

    const card = page.locator('.guided-tour__card');
    await expect(card).toContainText('quanto sobra no mês');
    await expect(card).toContainText(`Tela 1 de ${screens}`);
    await card.getByRole('button', { name: 'Próximo' }).click();
    await expect(card).toContainText('Anote cada gasto');
    await card.getByRole('button', { name: 'Voltar' }).click();
    await expect(card).toContainText('quanto sobra no mês');

    // every screen shows something to point at, in the order of the menu
    const visited = new Set<string>();
    const saved = page.waitForResponse(response => response.url().includes('/finance/tour/save.json'));

    for (let step = 0; step < 60 && !(await card.getByRole('button', { name: 'Concluir' }).isVisible()); step++) {
        await expect(card).toContainText(/Tela \d+ de/);
        const text = await card.innerText();
        visited.add(/Tela (\d+) de/.exec(text)![1]!);
        await card.getByRole('button', { name: 'Próximo' }).click();
        await expect(card).not.toHaveText(text, { useInnerText: true });
    }

    expect([...visited].map(Number)).toEqual(Array.from({ length: screens }, (_, i) => i + 1));
    await expect(card).toContainText('Pronto!');
    const remembered = page.waitForResponse(async response => response.url().includes('/finance/tour/seen.json') &&
        (await response.json()).result.pages.length === screens);
    await card.getByRole('button', { name: 'Concluir' }).click();
    await expect(card).toBeHidden();
    expect((await (await saved).json()).result).toMatchObject({ seen: true, outcome: 'completed', mode: 'auto' });
    await remembered;

    // the server remembers it: no offer and no screen explains itself again
    await page.evaluate(() => Object.keys(localStorage).filter(key => key.startsWith('financeapp_onboarding')).forEach(key => localStorage.removeItem(key)));
    await open(page, '');
    await page.reload();
    await skipWizard(page);
    await open(page, 'finance/goals');
    await page.waitForTimeout(2000);
    await expect(card).toBeHidden();
    await expect(page.locator('.guided-tour-offer')).toBeHidden();

    // only this screen, from the foot of its "i"
    await page.getByRole('button', { name: 'Como funciona: Guardar' }).click();
    await page.getByRole('note').getByRole('button', { name: 'Explicar esta tela' }).click();
    await expect(card).toContainText('você cria uma meta ou uma caixinha');
    await card.getByRole('button', { name: 'Entendi' }).click();
    await expect(card).toBeHidden();

    // the whole tour again from the avatar menu; Esc leaves it
    await page.locator('.app-top-bar .v-avatar').click();
    await page.getByText('Ver o tour completo').click();
    await expect(card).toContainText(`Tela 1 de ${screens}`);
    await page.keyboard.press('Escape');
    await expect(card).toBeHidden();
});

test('page by page: each screen explains itself on the first visit', async ({ page }) => {
    await signUp(page);
    await skipWizard(page);
    await page.getByRole('button', { name: 'Aos poucos' }).click();

    const card = page.locator('.guided-tour__card');

    for (let step = 0; step < 6; step++) {
        await card.getByRole('button', { name: 'Próximo' }).click();
    }

    await card.getByRole('button', { name: 'Concluir' }).click();

    await open(page, 'finance/goals');
    await expect(card).toContainText('você cria uma meta ou uma caixinha');
    await card.getByRole('button', { name: 'Entendi' }).click();
    await open(page, 'finance/trips');
    await expect(card).toContainText('Cada viagem');

    // enough: no screen explains itself after that
    const saved = page.waitForResponse(response => response.url().includes('/finance/tour/save.json'));
    await card.getByRole('button', { name: 'Não mostrar mais' }).click();
    expect((await (await saved).json()).result).toMatchObject({ mode: 'off' });
    await open(page, 'finance/savings');
    await page.waitForTimeout(2000);
    await expect(card).toBeHidden();
});
