import { describe, expect, test } from 'vitest';

import type { ComparisonResponse, OfferResponse } from '@/models/finance_market.ts';
import {
    compareVerdict,
    emptyCompareFields,
    formatMonth,
    formatRatePercent,
    parseCdiPercent,
    parseCompareAmount,
    parseCompareDays,
    toCompareRequest
} from '../market.ts';

const offer = (total: number): OfferResponse => ({ gross: 0, iof: 0, ir: 0, irRateBp: 0, iofPercent: 0, yield: 0, total });
const comparison = (cdb: number, lci: number): ComparisonResponse =>
    ({ cdiYearE8: 0, cdiDate: '2027-01-04', issueDate: '2027-01-04', cdb: offer(cdb), lci: offer(lci) });

describe('the net yield calculator', () => {
    test('asks for all four numbers', () => {
        expect(toCompareRequest(emptyCompareFields())).toBeNull();
        expect(toCompareRequest({ amountText: '10.000', daysText: '365', cdbText: '110%', lciText: '92,5' }))
            .toStrictEqual({ amount: 1000000, days: 365, cdbBp: 11000, lciBp: 9250 });
        expect(toCompareRequest({ amountText: '10', daysText: '365', cdbText: '110', lciText: '' })).toBeNull();
    });

    test('keeps the limits of the server', () => {
        expect(parseCompareAmount('10.000.000.000')).toBe(1000000000000);
        expect(parseCompareAmount('10.000.000.000,01')).toBeNull();
        expect(parseCompareDays('3650')).toBe(3650);
        expect(parseCompareDays('3651')).toBeNull();
        expect(parseCompareDays('0')).toBeNull();
        expect(parseCompareDays('1,5')).toBeNull();
        expect(parseCdiPercent('300')).toBe(30000);
        expect(parseCdiPercent('301')).toBeNull();
        expect(parseCdiPercent('abc')).toBeNull();
    });

    test('says which of the typed offers leaves more', () => {
        expect(compareVerdict(comparison(200, 100))).toStrictEqual({ winner: 'cdb', difference: 100 });
        expect(compareVerdict(comparison(100, 150))).toStrictEqual({ winner: 'lci', difference: 50 });
        expect(compareVerdict(comparison(100, 100))).toStrictEqual({ winner: 'tie', difference: 0 });
    });

    test('shows a rate with two decimals', () => {
        expect(formatMonth('2026-11-01')).toBe('11/2026');
        expect(formatRatePercent(1364987000)).toBe('13,65');
        expect(formatRatePercent(67000000)).toBe('0,67');
    });
});
