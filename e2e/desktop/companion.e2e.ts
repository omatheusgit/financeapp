import { expect, test } from '../fixtures.ts';
import { onboard, open, signUp } from './app.ts';

test('computer: the assistant has no strip behind it and stays where it is dragged', async ({ page }) => {
    await signUp(page);
    await onboard(page, { accountName: 'Banco de teste', openingBalance: '1000' });
    await open(page, 'account/list');

    const pet = page.locator('.finance-companion__pet');
    await expect(pet).toBeVisible({ timeout: 15_000 });
    expect(await page.evaluate(() => getComputedStyle(document.querySelector('.v-main')!, '::after').height)).not.toBe('90px');

    const start = (await pet.boundingBox())!;
    await page.mouse.move(start.x + start.width / 2, start.y + start.height / 2);
    await page.mouse.down();
    await page.mouse.move(700, 300, { steps: 8 });
    await page.mouse.up();

    const dropped = (await pet.boundingBox())!;
    expect(Math.abs(dropped.x + dropped.width / 2 - 700)).toBeLessThan(40);
    expect(Math.abs(dropped.y + dropped.height / 2 - 300)).toBeLessThan(40);
    expect(await page.evaluate(() => localStorage.getItem('ebk_companion_spot'))).not.toBeNull();
});
