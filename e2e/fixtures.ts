import { type Locator, type Page, test as base, expect } from '@playwright/test';

// Every test fails on an uncaught page error or a server error, even when its own checks pass.
export const test = base.extend<{ noAppErrors: undefined }>({
    noAppErrors: [async ({ page }, use) => {
        const errors: string[] = [];
        // Known noise: a "data is already up to date" answer is left as an unhandled rejection.
        await page.addInitScript(() => addEventListener('unhandledrejection', event => {
            if (event.reason?.isUpToDate) {
                event.preventDefault();
            }
        }));
        page.on('pageerror', error => errors.push(`page error: ${error.message}`));
        page.on('response', response => {
            if (response.status() >= 500) {
                errors.push(`HTTP ${response.status()} ${response.url()}`);
            }
        });
        await use(undefined);
        expect(errors, 'errors raised by the app during the test').toEqual([]);
    }, { auto: true }]
});

export { expect };

export const PASSWORD = 'senha-de-teste-1';

// Fictitious users only. A new one per test, so tests never share data.
export function newUsername(): string {
    return `teste${Date.now().toString(36)}${Math.floor(Math.random() * 1e6).toString(36)}`;
}

// What a "Copiar" button left on the clipboard. The button runs without navigator.clipboard, which
// does not exist when the app is opened over plain http on a local network address.
export async function copiedBy(page: Page, button: Locator): Promise<string> {
    await page.context().grantPermissions(['clipboard-read', 'clipboard-write']);
    await page.evaluate(() => navigator.clipboard.writeText(''));
    await page.evaluate(() => Object.defineProperty(navigator, 'clipboard', { configurable: true, value: undefined }));
    await button.click();
    await page.evaluate(() => Reflect.deleteProperty(navigator, 'clipboard'));
    return page.evaluate(() => navigator.clipboard.readText());
}

// "R$ 1.000,00" is rendered with a non-breaking space.
export function money(value: string): RegExp {
    return new RegExp(`R\\$\\s${value.replace(/[.]/g, '\\.')}`);
}

// Notes a fictitious investment locked until a far maturity. Investments have no screen yet, so it
// goes straight to the API with the session of the page.
export async function noteLockedInvestment(page: Page, name: string, value: number): Promise<void> {
    const token = await page.evaluate(() => localStorage.getItem('ebk_user_token'));
    const response = await page.request.post('/api/v1/finance/investments/create.json', {
        headers: { 'Authorization': `Bearer ${token}`, 'X-Timezone-Offset': '-180' },
        data: { name, currency: 'BRL', type: 'treasury', liquidity: 'at_maturity', maturityDate: '2099-01-01', currentValue: value }
    });
    expect(response.ok(), await response.text()).toBe(true);
}
