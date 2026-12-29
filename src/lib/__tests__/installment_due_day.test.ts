import { describe, expect, test } from 'vitest';

import { DEFAULT_INSTALLMENT_DUE_DAY, getDefaultInstallmentDueDay } from '@/lib/finance/installments.ts';

const cards = [
    { accountId: '1', configured: true, dueDay: 12 },
    { accountId: '2', configured: false, dueDay: 0 }
];

describe('getDefaultInstallmentDueDay', () => {
    test('uses the due day of the chosen card', () => {
        expect(getDefaultInstallmentDueDay('1', cards)).toBe(12);
    });

    test('falls back for a card without days, another account or no account', () => {
        for (const accountId of ['2', '3', '']) {
            expect(getDefaultInstallmentDueDay(accountId, cards)).toBe(DEFAULT_INSTALLMENT_DUE_DAY);
        }
    });
});
