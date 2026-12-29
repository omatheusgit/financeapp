import { describe, expect, test } from 'vitest';

import { getCardDaysNotice, getInitialCardDays, getStatementDate, shouldSaveCardDays } from '@/lib/finance_card_days.ts';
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

    const none = { closingDay: 0, dueDay: 0 };

    test('a new card may have no days, with a warning, but never only one', () => {
        expect(getCardDaysNotice(none, none, false).level).toBe('warning');
        expect(getCardDaysNotice({ closingDay: 25, dueDay: 0 }, none, false)).toEqual({ key: 'cardDaysNeedDueHint', level: 'error' });
        expect(getCardDaysNotice({ closingDay: 0, dueDay: 5 }, none, false)).toEqual({ key: 'cardDaysNeedClosingHint', level: 'error' });
        expect(getCardDaysNotice({ closingDay: 25, dueDay: 5 }, none, false).level).toBe('info');
    });

    test('an old card stays editable while its days are not touched', () => {
        const old = { closingDay: 10, dueDay: 0 };
        expect(getCardDaysNotice(old, old, false).level).toBe('warning');
        expect(getCardDaysNotice(none, old, false).level).toBe('warning');
        expect(getCardDaysNotice({ closingDay: 12, dueDay: 0 }, old, false).level).toBe('error');
    });

    test('saved days are not cleared from the form', () => {
        const saved = { closingDay: 25, dueDay: 5 };
        expect(getCardDaysNotice(none, saved, true)).toEqual({ key: 'cardDaysKeepBothHint', level: 'error' });
    });

    test('refuses equal or impossible days', () => {
        expect(getCardDaysNotice({ closingDay: 5, dueDay: 5 }, none, false).key).toBe('Closing day and due day must be different');
        expect(getCardDaysNotice({ closingDay: 32, dueDay: 5 }, none, false).key).toBe('Closing and due days go from 1 to 31');
    });
});
