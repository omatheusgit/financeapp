import { describe, expect, it } from 'vitest';

import { getDefaultOpeningBalanceTime } from '@/lib/finance/opening_balance.ts';

describe('getDefaultOpeningBalanceTime', () => {
    it('is the first day of the previous month, also across a year', () => {
        expect(getDefaultOpeningBalanceTime(new Date(2026, 11, 22, 9))).toBe(new Date(2026, 10, 1, 12).getTime() / 1000);
        expect(getDefaultOpeningBalanceTime(new Date(2027, 0, 1, 0))).toBe(new Date(2026, 11, 1, 12).getTime() / 1000);
    });
});
