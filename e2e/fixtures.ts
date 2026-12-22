import { test as base, expect } from '@playwright/test';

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

// "R$ 1.000,00" is rendered with a non-breaking space.
export function money(value: string): RegExp {
    return new RegExp(`R\\$\\s${value.replace(/[.]/g, '\\.')}`);
}
