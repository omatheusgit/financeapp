import { describe, expect, test } from 'vitest';

import { getEntryTimeForDay, getNextEntryUrl, isSameEntryDay } from '@/lib/entry_date.ts';

const BRASILIA = -180;

function at(text: string): number {
    return Date.parse(`${text}-03:00`) / 1000;
}

describe('getEntryTimeForDay', () => {
    const now = at('2026-12-29T02:50:00');

    test.each([
        ['a past day', '2026-12-27T02:50:00', '2026-12-27T12:00:01'],
        ['late in a past day', '2026-12-27T23:59:59', '2026-12-27T12:00:01'],
        ['a future day', '2027-01-05T00:00:00', '2027-01-05T12:00:01']
    ])('%s is stored just after noon', (_, picked, expected) => {
        expect(getEntryTimeForDay(at(picked), BRASILIA, now)).toBe(at(expected));
    });

    test('today keeps the current time', () => {
        expect(getEntryTimeForDay(at('2026-12-29T23:00:00'), BRASILIA, now)).toBe(now);
    });
});

describe('isSameEntryDay', () => {
    test('uses the day of the entry time zone, not the UTC day', () => {
        expect(isSameEntryDay(at('2026-12-27T01:00:00'), at('2026-12-27T23:00:00'), BRASILIA)).toBe(true);
        expect(isSameEntryDay(at('2026-12-27T23:00:00'), at('2026-12-28T00:30:00'), BRASILIA)).toBe(false);
    });
});

describe('getNextEntryUrl', () => {
    test('carries a past day, not today', () => {
        const now = at('2026-12-29T02:50:00');
        const past = at('2026-12-27T12:00:01');

        expect(getNextEntryUrl(past, BRASILIA, now)).toBe(`/transaction/add?time=${past}`);
        expect(getNextEntryUrl(at('2026-12-29T01:00:00'), BRASILIA, now)).toBe('/transaction/add');
    });
});
