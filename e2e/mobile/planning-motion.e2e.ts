import { expect, test } from '../fixtures.ts';
import { onboard, signUp } from './app.ts';

test('phone: the planning cards rise one after the other from the bar, and not again on the way back', async ({ page }) => {
    const current = page.locator('.page-current');
    const cards = current.locator('.planning-card');
    // The animation each card runs right now, and how long it waits for its turn.
    const motion = () => cards.evaluateAll(elements => elements.map(element => {
        const style = getComputedStyle(element);
        return `${style.animationName} ${style.animationDelay}`;
    }));

    await signUp(page);
    await onboard(page, 'Banco de teste', '1000');

    // Read while the page is still coming in: the marks that start the motion go away after 450ms.
    await current.locator('.main-tabbar').getByRole('link', { name: 'Planejar', exact: true }).tap();
    await expect.poll(motion, { intervals: [20] }).toEqual(['ebk-rise 0.03s', 'ebk-rise 0.06s', 'ebk-rise 0.09s']);
    await expect(current).toHaveAttribute('data-ebk-entered', '');

    await current.locator('a[href="/finance/limits"]').tap();
    await expect(page).toHaveURL(/finance\/limits/);
    await current.locator('.navbar .back').tap();
    await expect(cards).toHaveCount(3);
    expect((await motion()).map(value => value.split(' ')[0])).toEqual(['none', 'none', 'none']);
});
