import { expect, test } from '../fixtures.ts';
import { onboard, open, signUp } from './app.ts';

test('the "i" explains a number by click and keyboard and closes with Escape or outside', async ({ page }) => {
    await signUp(page);
    await onboard(page, { accountName: 'Conta do banco', openingBalance: '1000' });
    await open(page, '');

    const tip = page.getByRole('button', { name: 'Como funciona: Quanto sobra no mês' });
    const card = page.getByRole('note');
    await tip.click();
    await expect(card).toContainText('Caixinhas e empresa ficam fora');
    await page.keyboard.press('Escape');
    await expect(card).toBeHidden();

    await tip.focus();
    await page.keyboard.press('Enter');
    await expect(card).toBeVisible();
    await page.mouse.click(5, 300);
    await expect(card).toBeHidden();

    const screens: [string, string[]][] = [
        ['finance/bills', ['Falta pagar no mês', 'Faturas dos cartões']],
        ['finance/limits', ['Limites do mês']],
        ['finance/goals', ['Metas']]
    ];

    for (const [route, topics] of screens) {
        await open(page, route);

        for (const topic of topics) {
            await page.getByRole('button', { name: `Como funciona: ${topic}` }).click();
            await expect(card).toContainText(topic);
            await page.keyboard.press('Escape');
            await expect(card).toBeHidden();
        }
    }
});
