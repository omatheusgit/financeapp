import { expect, test } from '../fixtures.ts';
import { onboard, signUp } from './app.ts';

test('phone: the assistant is loose and stays where it is dragged', async ({ page }) => {
    await page.setViewportSize({ width: 390, height: 844 });
    await signUp(page);
    await onboard(page, 'Banco de teste', '1000');

    const pet = page.locator('.finance-companion__pet');
    await expect(pet).toBeVisible({ timeout: 15_000 });
    await expect(page.locator('.finance-companion-corridor')).toHaveCount(0);

    const start = (await pet.boundingBox())!;
    await page.mouse.move(start.x + start.width / 2, start.y + start.height / 2);
    await page.mouse.down();
    await page.mouse.move(250, 300, { steps: 8 });
    await page.mouse.up();

    const spot = () => page.evaluate(() => localStorage.getItem('ebk_companion_spot'));
    const saved = await spot();
    expect(saved).not.toBeNull();

    const dropped = (await pet.boundingBox())!;
    expect(Math.abs(dropped.x + dropped.width / 2 - 250)).toBeLessThan(30);
    expect(Math.abs(dropped.y + dropped.height / 2 - 300)).toBeLessThan(30);

    await page.reload();
    await expect(pet).toBeVisible({ timeout: 15_000 });
    expect(await spot()).toBe(saved);
    await expect.poll(async () => Math.abs((await pet.boundingBox())!.y - dropped.y)).toBeLessThan(5);
});

test('phone: a tap draws a reaction', async ({ page }) => {
    await signUp(page);
    await onboard(page, 'Banco de teste', '1000');

    const pet = page.locator('.finance-companion__pet');
    await expect(pet).toBeVisible({ timeout: 15_000 });
    await pet.click();

    // only reactions run through the Web Animations API, so CSS idle motion is left out
    await expect.poll(() => pet.evaluate(element => element.getAnimations({ subtree: true })
        .filter(animation => !(animation instanceof CSSAnimation) && !(animation instanceof CSSTransition)).length)).toBeGreaterThan(0);
});
