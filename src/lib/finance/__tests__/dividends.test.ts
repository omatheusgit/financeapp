import { describe, expect, test } from 'vitest';

import {
    type DividendFields,
    canSaveDividend,
    dividendDeleteKey,
    dividendErrorKey,
    dividendFieldError,
    dividendNoteKey,
    toDividendAgenda,
    toDividendBars
} from '../dividends.ts';
import type { InvestmentDividend } from '@/models/finance_investment.ts';
import en from '@/locales/en.json';
import ptBR from '@/locales/pt_BR.json';

function dividend(id: string, date: string, status: InvestmentDividend['status']): InvestmentDividend {
    return {
        id, date, status, accountId: '1', holdingName: 'Fundo exemplo', holdingDeleted: false,
        currency: 'BRL', amount: 1000, toAccountId: '0', transactionId: '0'
    };
}

const fields: DividendFields = { accountId: '1', amountText: '10,00', date: '2030-05-10', toAccountId: '0', status: 'received' };

describe('toDividendAgenda', () => {
    test('puts the expected ones soonest first and groups the received by month, newest first', () => {
        const agenda = toDividendAgenda([
            dividend('a', '2030-03-02', 'received'),
            dividend('b', '2030-07-01', 'expected'),
            dividend('c', '2030-05-20', 'received'),
            dividend('d', '2030-06-01', 'expected'),
            dividend('e', '2030-05-03', 'received')
        ]);

        expect(agenda.expected.map(item => item.id)).toEqual(['d', 'b']);
        expect(agenda.received.map(group => [group.month, group.dividends.map(item => item.id)]))
            .toEqual([['2030-05', ['c', 'e']], ['2030-03', ['a']]]);
    });
});

describe('toDividendBars', () => {
    test('measures each month against the highest and names every third one', () => {
        const { highest, bars } = toDividendBars([
            { year: 2029, month: 12, total: 500 }, { year: 2030, month: 1, total: 0 },
            { year: 2030, month: 2, total: 2000 }, { year: 2030, month: 3, total: 1000 }
        ]);

        expect(highest).toBe(2000);
        expect(bars.map(bar => bar.height)).toEqual([25, 0, 100, 50]);
        expect(bars.filter(bar => bar.labelled).map(bar => bar.month)).toEqual(['2029-12', '2030-03']);
    });

    test('draws nothing when nothing was received', () => {
        expect(toDividendBars([{ year: 2030, month: 1, total: 0 }]).bars[0]?.height).toBe(0);
    });
});

describe('dividend form', () => {
    test('needs a holding, an amount, a date and a destination', () => {
        expect(canSaveDividend(fields, '2030-05-10')).toBe(true);

        for (const missing of [{ accountId: '' }, { amountText: '' }, { amountText: '0,00' }, { amountText: 'abc' }, { date: '' }, { toAccountId: '' }]) {
            expect(canSaveDividend({ ...fields, ...missing }, '2030-05-10')).toBe(false);
        }
    });

    test('refuses a received dividend dated in the future, not an expected one', () => {
        expect(dividendFieldError(fields, '2030-05-09')).toBe('investments.dividends.futureDate');
        expect(canSaveDividend(fields, '2030-05-09')).toBe(false);
        expect(canSaveDividend({ ...fields, status: 'expected' }, '2030-05-09')).toBe(true);
    });

    test('says what happens to the money', () => {
        expect(dividendNoteKey('received', '7')).toBe('investments.dividends.noteIncome');
        expect(dividendNoteKey('received', '0')).toBe('investments.dividends.noteOutside');
        expect(dividendNoteKey('expected', '7')).toBe('investments.dividends.noteExpected');
        expect(dividendDeleteKey({ status: 'received', transactionId: '9' })).toBe('investments.dividends.deleteIncome');
        expect(dividendDeleteKey({ status: 'received', transactionId: '0' })).toBe('investments.dividends.deleteNothing');
        expect(dividendDeleteKey({ status: 'expected', transactionId: '0' })).toBe('investments.dividends.deleteNothing');
    });

    test('explains the refusals of the server in plain words', () => {
        expect(dividendErrorKey('choose an income category for the yield')).toBe('investments.dividends.noCategory');
        expect(dividendErrorKey('cannot add transaction before balance modification transaction')).toBe('investments.dividends.beforeOpening');
        expect(dividendErrorKey('dividend not found')).toBe('');
        expect(dividendErrorKey(undefined)).toBe('');

        for (const locale of [en, ptBR]) {
            expect(locale.investments.dividends.noCategory).toContain('Rendimentos');
            expect(locale.investments.dividends.beforeOpening).toContain('{name}');
        }
    });
});
