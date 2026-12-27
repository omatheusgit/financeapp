import { expect, test } from '../fixtures.ts';
import { onboard, openMenu, signUp } from './app.ts';

test('phone: the Menu rises group after group from the bar, and not again on the way back', async ({ page }) => {
    const current = page.locator('.page-current');
    const groups = current.locator('.menu-list');
    // The animation each group runs right now, and how long it waits for its turn.
    const motion = () => groups.evaluateAll(elements => elements.map(element => {
        const style = getComputedStyle(element);
        return `${style.animationName} ${style.animationDelay}`;
    }));

    await signUp(page);
    await onboard(page, 'Banco de teste', '1000');

    // Read while the page is still coming in: the marks that start the motion go away after 450ms.
    await openMenu(page);
    await expect.poll(async () => (await motion()).map(value => value.split(' ')[0]), { intervals: [20] })
        .toEqual(['ebk-slide', 'ebk-slide', 'ebk-slide', 'ebk-slide']);
    await expect(current).toHaveAttribute('data-ebk-entered', '');

    await current.locator('a[href="/finance/limits"]').tap();
    await expect(page).toHaveURL(/finance\/limits/);
    await current.locator('.navbar .back').tap();
    await expect(groups).toHaveCount(4);
    expect((await motion()).map(value => value.split(' ')[0])).toEqual(['none', 'none', 'none', 'none']);
});
