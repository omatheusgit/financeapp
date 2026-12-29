import { describe, expect, test } from 'vitest';

import { getCardDaysProblem, getInitialCardDays, getStatementDate, shouldSaveCardDays } from '@/lib/finance_card_days.ts';
import type { CardResponse } from '@/models/finance_bills.ts';

const card = { accountId: '1', configured: true, closingDay: 25, dueDay: 5 } as CardResponse;

describe('card days of the account form', () => {
    test('saved days win; without them the old statement date is kept as the closing day', () => {
        expect(getInitialCardDays(card, 10)).toEqual({ closingDay: 25, dueDay: 5 });
        expect(getInitialCardDays({ ...card, configured: false }, 10)).toEqual({ closingDay: 10, dueDay: 0 });
        expect(getInitialCardDays(undefined, undefined)).toEqual({ closingDay: 0, dueDay: 0 });
    });

    test('the statement date follows the closing day and is never lost', () => {
        expect(getStatementDate({ closingDay: 25, dueDay: 5 }, 10)).toBe(25);
        expect(getStatementDate({ closingDay: 30, dueDay: 5 }, 10)).toBe(0);
        expect(getStatementDate({ closingDay: 0, dueDay: 0 }, 10)).toBe(10);
    });

    test('only complete and new days are saved', () => {
        const days = { closingDay: 25, dueDay: 5 };
        expect(shouldSaveCardDays(days, days, false)).toBe(true);
        expect(shouldSaveCardDays(days, days, true)).toBe(false);
        expect(shouldSaveCardDays({ ...days, dueDay: 8 }, days, true)).toBe(true);
        expect(shouldSaveCardDays({ ...days, dueDay: 0 }, days, true)).toBe(false);
    });

    test('tells why the days cannot be saved', () => {
        expect(getCardDaysProblem({ closingDay: 5, dueDay: 5 })).toBe('Closing day and due day must be different');
        expect(getCardDaysProblem({ closingDay: 32, dueDay: 5 })).toBe('Closing and due days go from 1 to 31');
        expect(getCardDaysProblem({ closingDay: 25, dueDay: 0 })).toBe('');
    });
});
