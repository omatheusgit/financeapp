import { describe, expect, test } from 'vitest';

import { targetDateToUnixTime, unixTimeToTargetDate } from '@/lib/finance/goals.ts';

describe('goal target date', () => {
    test.each([
        '2027-12-31',
        '2027-02-28',
        '2028-02-29',
        '2030-01-01'
    ])('round trip %s', date => {
        const unixTime = targetDateToUnixTime(date);
        expect(unixTime).toBeGreaterThan(0);
        expect(unixTimeToTargetDate(unixTime)).toBe(date);
    });

    test('noon in the local time zone', () => {
        const value = new Date(targetDateToUnixTime('2027-06-15') * 1000);
        expect(value.getHours()).toBe(12);
    });

    test.each([
        '',
        '2027-13-01',
        '2027-02-30',
        '1999-12-31',
        '15/06/2027'
    ])('invalid date %s means no target date', date => {
        expect(targetDateToUnixTime(date)).toBe(0);
    });

    test('no target date', () => {
        expect(unixTimeToTargetDate(0)).toBe('');
    });
});
