import { defineConfig, devices } from '@playwright/test';

const port = Number(process.env['E2E_PORT'] ?? 18090);

// Browser tests of the built app (e2e/README.md). Files are named *.e2e.ts so vitest does not pick them up.
export default defineConfig({
    testDir: './e2e',
    testMatch: '**/*.e2e.ts',
    timeout: 90_000,
    expect: { timeout: 10_000 },
    // One at a time: parallel users make SQLite answer "database table is locked" (HTTP 500).
    fullyParallel: false,
    workers: 1,
    forbidOnly: !!process.env['CI'],
    reporter: process.env['CI'] ? [['list'], ['html', { open: 'never' }]] : 'list',
    use: {
        baseURL: `http://127.0.0.1:${port}`,
        locale: 'pt-BR',
        timezoneId: 'America/Sao_Paulo',
        actionTimeout: 15_000,
        screenshot: 'only-on-failure',
        trace: 'off',
        serviceWorkers: 'block'
    },
    projects: [
        {
            name: 'desktop',
            testDir: './e2e/desktop',
            use: { ...devices['Desktop Chrome'], viewport: { width: 1366, height: 768 } }
        },
        {
            name: 'mobile',
            testDir: './e2e/mobile',
            use: { ...devices['Pixel 7'] }
        }
    ],
    webServer: {
        command: './e2e/server.sh',
        url: `http://127.0.0.1:${port}/desktop`,
        reuseExistingServer: false,
        timeout: 60_000
    }
});
