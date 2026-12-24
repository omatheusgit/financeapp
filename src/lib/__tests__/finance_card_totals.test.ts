import { describe, expect, it, vi } from 'vitest';

import { canSaveCardTotals, ignoreUpToDate, saveCardTotals, toCardTotalRows } from '@/lib/finance_card_totals.ts';
import type { CardResponse } from '@/models/finance_bills.ts';

function card(accountId: string, declaredTotal: number | null, status = 'open'): CardResponse {
    return {
        accountId, name: `Cartão ${accountId}`, currency: 'BRL', configured: declaredTotal !== null,
        closingDay: 25, dueDay: 5, openingDebt: 0, openingTransactionId: '0',
        statement: declaredTotal === null ? undefined : { declaredTotal, status, amount: declaredTotal } as CardResponse['statement']
    };
}

function fakeApi() {
    return { saveFinanceCardSettings: vi.fn().mockResolvedValue({}), setFinanceCardStatementTotal: vi.fn().mockResolvedValue({}) };
}

describe('totals of every card', () => {
    it('has nothing to save until something changes', () => {
        const rows = toCardTotalRows([card('1', 100), card('2', null)]);
        expect(canSaveCardTotals(rows)).toBe(false);
    });

    it('sends only the changed totals and never a paid statement', async () => {
        const rows = toCardTotalRows([card('1', 0), card('2', 500), card('3', 0, 'paid'), card('4', 700)]);
        rows[0]!.total = 12345;
        rows[2]!.total = 999;
        rows[3]!.total = 0;
        const api = fakeApi();
        await saveCardTotals(rows, 2027, 1, api);
        expect(api.setFinanceCardStatementTotal.mock.calls.map(call => call[0])).toEqual([
            { accountId: '1', year: 2027, month: 1, total: 12345 },
            { accountId: '4', year: 2027, month: 1, total: 0 }
        ]);
        expect(api.saveFinanceCardSettings).not.toHaveBeenCalled();
    });

    it('needs the days of a new card before its total, and saves them first', async () => {
        const rows = toCardTotalRows([card('1', null)]);
        rows[0]!.total = 5000;
        expect(canSaveCardTotals(rows)).toBe(false);
        rows[0]!.closingDay = 25;
        rows[0]!.dueDay = 5;
        expect(canSaveCardTotals(rows)).toBe(true);
        const api = fakeApi();
        await saveCardTotals(rows, 2027, 1, api);
        expect(api.saveFinanceCardSettings).toHaveBeenCalledWith({ accountId: '1', closingDay: 25, dueDay: 5 });
        expect(api.setFinanceCardStatementTotal).toHaveBeenCalledWith({ accountId: '1', year: 2027, month: 1, total: 5000 });
    });

    it('does not send a saved card again after another one fails', async () => {
        const rows = toCardTotalRows([card('1', 0), card('2', 0)]);
        rows[0]!.total = 100;
        rows[1]!.total = 200;
        const api = fakeApi();
        api.setFinanceCardStatementTotal.mockResolvedValueOnce({}).mockRejectedValueOnce(new Error('offline'));
        await expect(saveCardTotals(rows, 2027, 1, api)).rejects.toThrow('offline');
        await saveCardTotals(rows, 2027, 1, api);
        expect(api.setFinanceCardStatementTotal.mock.calls.map(call => call[0].accountId)).toEqual(['1', '2', '2']);
    });

    it('rejects an amount that is not valid', () => {
        const rows = toCardTotalRows([card('1', 0)]);
        rows[0]!.total = null;
        expect(canSaveCardTotals(rows)).toBe(false);
    });
});

describe('forced reload after a total', () => {
    it('only fails on a real error', async () => {
        await expect(ignoreUpToDate([Promise.reject({ isUpToDate: true }), Promise.resolve()])).resolves.toBeUndefined();
        await expect(ignoreUpToDate([Promise.reject(new Error('offline'))])).rejects.toThrow('offline');
    });
});
