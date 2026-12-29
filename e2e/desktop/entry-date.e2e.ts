import { expect, money, test } from '../fixtures.ts';
import { onboard, open, signUp } from './app.ts';

test('a week of spending: only the day is asked, and it stays for the next entry', async ({ page }) => {
    await signUp(page);
    await onboard(page, { accountName: 'Conta do banco', openingBalance: '1000' });
    await open(page, '');

    const sent: number[] = [];
    page.on('request', request => {
        if (/transactions\/add\.json/.test(request.url())) {
            sent.push((request.postDataJSON() as { time: number }).time);
        }
    });

    await page.getByRole('button', { name: 'Adicionar gasto' }).click();
    const form = page.getByRole('dialog');
    const date = form.locator('.v-select').filter({ hasText: 'Data' }).first();
    await expect(date).not.toContainText(/\d{2}:\d{2}/);
    await date.click();
    await page.getByRole('button', { name: 'Ontem', exact: true }).click();
    await expect(page.locator('.date-time-select-menu')).toBeHidden();
    const shown = date.locator('.text-truncate');
    const chosen = await shown.innerText();
    expect(chosen).toMatch(/^\S+, \d+ de /);

    const amount = form.getByRole('textbox', { name: 'Valor da Saída' });
    const another = form.getByRole('button', { name: 'Salvar e Novo' });

    for (const value of ['10', '20']) {
        await amount.fill(value);
        await amount.press('Tab');
        await another.click();
        await expect.poll(() => sent.length).toBe(value === '10' ? 1 : 2);
        await expect(amount).toHaveValue(/^0|R\$\s*0|^$/);
        await expect(shown).toHaveText(chosen);
    }

    // Both are stored just after noon of yesterday in the browser's time zone.
    expect(sent[0]).toBe(sent[1]);
    expect(new Date(sent[0]! * 1000).toLocaleTimeString('pt-BR', { timeZone: 'America/Sao_Paulo' })).toBe('12:00:01');
    await page.screenshot({ path: 'test-results/entry-date.png' });
    await page.reload();
    await open(page, 'transaction/list');
    await expect(page.locator('.transaction-table-column-time').last()).not.toContainText(/\d{2}:\d{2}/);
    await page.screenshot({ path: 'test-results/entry-date-list.png' });
    await open(page, '');
    await expect(page.getByRole('link', { name: /Conta do banco/ })).toContainText(money('970,00'));
});
