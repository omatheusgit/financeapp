import { describe, expect, test } from 'vitest';

import {
    formatRateBp, getAmountUpTo, getInstallmentAmount, getLoanInterest, getNextInstallment, getNextMonth,
    getPaymentTime, getReminderItems, getTodayDate, getUnlinkedValue, parseMonth, parseRateToBp, refreshUnlinkedPrincipal, sortLoans
} from '../loans.ts';
import type { Loan, LoanInstallment } from '@/models/finance_loans.ts';

function installment(number: number, amount: number, paidAmount: number, dueDate = ''): LoanInstallment {
    return { number, amount, paidAmount, dueDate, state: 'upcoming' };
}

describe('loan preview', () => {
    test('interest is simple and rounds half up, like the server', () => {
        expect(getLoanInterest('monthly', 100000, 1000, 0, 2)).toBe(20000);
        expect(getLoanInterest('yearly', 100000, 10000, 0, 6)).toBe(50000);
        expect(getLoanInterest('monthly', 5, 1000, 0, 1)).toBe(1);
        expect(getLoanInterest('total', 100000, 0, 130000, 3)).toBe(30000);
        expect(getLoanInterest('total', 100000, 0, 90000, 3)).toBe(0);
        expect(getLoanInterest('none', 100000, 1000, 0, 3)).toBe(0);
        expect(getLoanInterest('monthly', 99999999999, 100000, 0, 60)).toBe(59999999999400);
    });

    test('leftover centavos go to the first installments', () => {
        expect(getInstallmentAmount(10000, 3)).toBe(3334);
        expect(getInstallmentAmount(10000, 0)).toBe(10000);
    });

    test('reads a percent as typed', () => {
        expect(parseRateToBp('10')).toBe(1000);
        expect(parseRateToBp('2,5')).toBe(250);
        expect(parseRateToBp('0.75')).toBe(75);
        expect(parseRateToBp('2000')).toBeUndefined();
        expect(parseRateToBp('abc')).toBeUndefined();
        expect(formatRateBp(250)).toBe('2,5');
    });

    test('the first month defaults to the next one', () => {
        expect(getNextMonth(new Date(2027, 11, 31))).toBe('2028-01');
        expect(parseMonth('2028-01')).toEqual({ year: 2028, month: 1 });
        expect(parseMonth('')).toBeUndefined();
    });
});

describe('loan lists', () => {
    const installments = [installment(1, 100, 100), installment(2, 100, 40), installment(3, 100, 0)];

    test('paying up to an installment takes what is still missing', () => {
        expect(getNextInstallment({ installments })?.number).toBe(2);
        expect(getAmountUpTo({ installments }, 2)).toBe(60);
        expect(getAmountUpTo({ installments }, 3)).toBe(160);
    });

    test('late ones come first, then the nearest date', () => {
        const loan = (id: string, state: Loan['state'], dueDate: string) =>
            ({ id, state, createdUnixTime: 0, installments: [installment(1, 100, 0, dueDate)] }) as unknown as Loan;
        const sorted = sortLoans([loan('none', 'open', ''), loan('soon', 'open', '2027-02-01'), loan('late', 'late', '2027-01-01')]);

        expect(sorted.map(item => item.id)).toEqual(['late', 'soon', 'none']);
    });

    test('a purchase in installments counts whole', () => {
        const entry = { transactionId: '1', planId: '7', time: 0, amount: 100, comment: '' };

        expect(getUnlinkedValue(entry, [{ id: '7', totalAmount: 1000 }])).toBe(1000);
        expect(getUnlinkedValue({ ...entry, planId: '0' }, [{ id: '7', totalAmount: 1000 }])).toBe(100);
    });
});

describe('loan dates', () => {
    const now = Date.UTC(2026, 11, 29, 15) / 1000;

    test('today asks the server for the current time, another day is stored after noon', () => {
        const today = getTodayDate(now);

        expect(getPaymentTime(today, now)).toBe(0);
        expect(getTodayDate(getPaymentTime('2026-12-20', now))).toBe('2026-12-20');
        expect(getPaymentTime('not a date', now)).toBe(0);
    });
});

describe('expense turned into a loan', () => {
    const entry = { transactionId: '1', time: 0, amount: 10000, comment: '', planId: '7' };
    const plans = [{ id: '7', totalAmount: 30000 }];

    test('plans that arrive late replace only the value filled in by itself', () => {
        expect(refreshUnlinkedPrincipal(10000, 10000, entry, plans)).toBe(30000);
        expect(refreshUnlinkedPrincipal(5000, 10000, entry, plans)).toBe(5000);
    });
});

describe('home reminder', () => {
    const loans = [{ id: '1' }, { id: '2' }] as Loan[];
    const due = (loanId: string, number: number, dueDate: string, state: 'late' | 'due_today' = 'late') =>
        ({ loanId, person: 'Pessoa Teste', description: '', number, count: 3, dueDate, amount: 100, state });

    test('one line per loan, with its oldest installment, the most urgent loan first', () => {
        const items = getReminderItems(loans, [due('2', 1, '2026-12-30', 'due_today'), due('1', 2, '2026-11-10'), due('1', 1, '2026-10-10')]);

        expect(items.map(item => [item.loan.id, item.number, item.state])).toEqual([['1', 1, 'late'], ['2', 1, 'due_today']]);
    });

    test('a reminder without its loan is left out', () => {
        expect(getReminderItems(loans, [due('9', 1, '2026-10-10')])).toEqual([]);
    });
});
