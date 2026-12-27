import { describe, expect, test } from 'vitest';

import { buildContributionRequest, buildTransactionGoalContribution, canSubmitContribution, groupContributionsByMonth, targetDateToUnixTime, unixTimeToTargetDate, completesGoal } from '@/lib/finance/goals.ts';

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

describe('goal contribution request', () => {
    test('deposit sends the account only', () => {
        expect(buildContributionRequest({ goalId: '1', amount: 2500, withdraw: false, accountId: '9' }))
            .toEqual({ goalId: '1', amount: 2500, accountId: '9' });
    });

    test('withdrawal to an account is negative', () => {
        expect(buildContributionRequest({ goalId: '1', amount: 2500, withdraw: true, accountId: '9' }))
            .toEqual({ goalId: '1', amount: -2500, accountId: '9' });
    });

    test('withdrawal linked to a transaction sends the transaction', () => {
        expect(buildContributionRequest({ goalId: '1', amount: 100, withdraw: true, transactionId: '77', accountId: '9' }))
            .toEqual({ goalId: '1', amount: -100, transactionId: '77' });
    });

    test('empty and zero ids are not sent', () => {
        expect(buildContributionRequest({ goalId: '1', amount: 100, withdraw: false, accountId: '0', transactionId: '' }))
            .toEqual({ goalId: '1', amount: 100 });
    });

    test.each([
        [{ amount: 100, accountId: '9', maxAmount: 1000 }, true],
        [{ amount: 100, accountId: null, maxAmount: 1000 }, false],
        [{ amount: 0, accountId: '9', maxAmount: 1000 }, false],
        [{ amount: 1001, accountId: '9', maxAmount: 1000 }, false],
        [{ amount: 1.5, accountId: '9', maxAmount: 1000 }, false],
        [{ amount: 500, transactionId: '7', maxAmount: 1000, transactionMaxAmount: 500 }, true],
        [{ amount: 501, transactionId: '7', maxAmount: 1000, transactionMaxAmount: 500 }, false]
    ])('can submit %j -> %s', (input, expected) => {
        expect(canSubmitContribution(input)).toBe(expected);
    });
});

describe('transaction goal contribution', () => {
    test('links the new transaction with a positive amount in centavos', () => {
        expect(buildTransactionGoalContribution('5', '99', 12345)).toEqual({ goalId: '5', amount: 12345, transactionId: '99' });
        expect(buildTransactionGoalContribution('5', '99', -12345)).toEqual({ goalId: '5', amount: 12345, transactionId: '99' });
    });

    test.each([
        ['', '99', 100],
        ['0', '99', 100],
        ['5', '', 100],
        ['5', '0', 100],
        ['5', '99', 0],
        ['5', '99', 10.5]
    ])('returns null for goal %j transaction %j amount %j', (goalId, transactionId, amount) => {
        expect(buildTransactionGoalContribution(goalId, transactionId, amount)).toBeNull();
    });
});

describe('groupContributionsByMonth', () => {
    const at = (date: string) => targetDateToUnixTime(date);

    test('sums by month, newest first, withdrawals subtract', () => {
        const result = groupContributionsByMonth([
            { amount: 17486, createdUnixTime: at('2027-03-01'), transactionTime: at('2027-02-10'), transactionFound: true },
            { amount: 17486, createdUnixTime: at('2027-03-01'), transactionTime: at('2027-02-20'), transactionFound: true },
            { amount: 50000, createdUnixTime: at('2027-04-05'), transactionTime: 0, transactionFound: false },
            { amount: -10000, createdUnixTime: at('2027-04-20'), transactionTime: 0, transactionFound: false }
        ]);

        expect(result).toEqual([
            { month: '2027-04', total: 40000 },
            { month: '2027-02', total: 34972 }
        ]);
    });

    test('no contributions', () => {
        expect(groupContributionsByMonth([])).toEqual([]);
    });
});

describe('completesGoal', () => {
    const progress = { saved: 1600, remaining: 400, percent: 80, reached: false, hasTargetDate: false, monthsLeft: 0, monthlyNeeded: 0, overdue: false, onTrack: true, source: 'noted' as const, noted: 1600, netValue: 0, missingAfterTax: 0, shortfall: 0 };

    test('is the deposit that covers what was missing', () => {
        expect(completesGoal(progress, 400)).toBe(true);
        expect(completesGoal(progress, 500)).toBe(true);
        expect(completesGoal(progress, 399)).toBe(false);
    });

    test('is not a goal already reached or without progress', () => {
        expect(completesGoal({ ...progress, remaining: 0, reached: true }, 100)).toBe(false);
        expect(completesGoal(undefined, 100)).toBe(false);
    });
});
