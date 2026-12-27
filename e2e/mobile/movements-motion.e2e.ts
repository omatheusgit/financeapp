import { expect, test } from '../fixtures.ts';
import { addExpense, onboard, signUp } from './app.ts';

test('phone: the movements flash what was just saved, once, and bring in only the top of the screen', async ({ page }) => {
    const current = page.locator('.page-current');
    const flashing = current.locator('li.transaction-saved');

    await signUp(page);
    await onboard(page, 'Banco de teste', '1000');
    await addExpense(page, '10', 'primeiro');

    // Saved on the home, it flashes when the list shows up.
    await current.locator('.main-tabbar').getByRole('link', { name: 'Movimentações', exact: true }).tap();
    await expect(flashing).toContainText('primeiro');
    await expect(flashing).toHaveCount(0);

    await addExpense(page, '20', 'segundo');
    await expect(flashing).toHaveCount(1);
    await expect(flashing).toContainText('segundo');
    await expect(flashing).toHaveCount(0);

    // Opened from the home, the top of the screen comes in; the list itself is not one big entrance.
    await current.locator('.main-tabbar').getByRole('link', { name: 'Início', exact: true }).tap();
    await page.evaluate(() => {
        const started: string[] = [];
        (window as unknown as { started: string[] }).started = started;
        document.addEventListener('animationstart', event => {
            const target = event.target as HTMLElement;

            if (target.closest('.movements-page')) {
                started.push(`${event.animationName} ${target.className}`);
            }
        });
    });
    await current.getByRole('link', { name: 'Calendário' }).first().tap();
    const started = () => page.evaluate(() => (window as unknown as { started: string[] }).started.join('\n'));
    await expect.poll(started).toMatch(/movements-rise month-summary/);
    await expect(page.locator('.movements-page[data-ebk-entered]')).toHaveCount(1);
    expect(await started()).not.toContain('ebk-rise');
});
