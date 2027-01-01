import { describe, expect, it } from 'vitest';

import type { InvestmentResponse } from '@/models/finance_investment.ts';
import {
    canRedeem,
    INVESTMENT_TYPES,
    averagePrice,
    emptyInvestmentFields,
    fieldsOfHolding,
    formatQuantityMicro,
    getBrotoLines,
    investmentUnixTime,
    isWithdrawable,
    largestHoldings,
    parseInvestmentAmount,
    parseQuantityMicro,
    quotaTotal,
    typedQuotaTotal,
    summarizeInvestments,
    toInvestmentCreateRequest,
    toInvestmentDetails
} from '@/lib/finance/investments.ts';
import en from '@/locales/en.json';
import ptBR from '@/locales/pt_BR.json';

function holding(fields: Partial<InvestmentResponse>): InvestmentResponse {
    return {
        accountId: '1', type: 'cdb', institution: '', indexer: 'none', rateBp: 0, maturityDate: '', liquidity: 'unknown',
        quantityMicro: 0, averagePrice: 0, investedKnown: true, createdUnixTime: 0, name: 'CDB exemplo', currency: 'BRL',
        invested: 0, value: 0, result: 0, valueUnixTime: 0, ...fields
    };
}

const TODAY = '2026-06-15';
const opening = { amountText: '', date: TODAY, fromAccountId: '0', valueText: '' };

describe('isWithdrawable', () => {
    it('follows the server rule', () => {
        expect(isWithdrawable(holding({ liquidity: 'daily' }), TODAY)).toBe(true);
        expect(isWithdrawable(holding({ liquidity: 'unknown' }), TODAY)).toBe(false);
        expect(isWithdrawable(holding({ liquidity: 'at_maturity', maturityDate: TODAY }), TODAY)).toBe(true);
        expect(isWithdrawable(holding({ liquidity: 'at_maturity', maturityDate: '2026-06-16' }), TODAY)).toBe(false);
        expect(isWithdrawable(holding({ type: 'fii', liquidity: 'daily' }), TODAY)).toBe(false);
        expect(isWithdrawable(holding({ type: 'etf', maturityDate: '2000-01-01' }), TODAY)).toBe(false);
    });
});

describe('summarizeInvestments', () => {
    const holdings = [
        holding({ invested: 100000, value: 110000, liquidity: 'daily', valueUnixTime: 10 }),
        holding({ type: 'fii', invested: 50000, value: 30000, valueUnixTime: 20 }),
        holding({ currency: 'USD', invested: 999, value: 999 })
    ];

    it('adds the default currency and splits it', () => {
        expect(summarizeInvestments(holdings, 'BRL', TODAY)).toEqual({
            value: 140000, invested: 150000, result: -10000, available: 110000, locked: 30000, lastValueUnixTime: 20, otherCurrencies: 1,
            byType: [{ type: 'cdb', value: 110000, percent: 79 }, { type: 'fii', value: 30000, percent: 21 }]
        });
    });

    it('is all zero without holdings, and leaves an emptied type out of the split', () => {
        expect(summarizeInvestments([], 'BRL', TODAY)).toMatchObject({ value: 0, result: 0, byType: [] });
        expect(summarizeInvestments([holding({ invested: 0, value: 0 })], 'BRL', TODAY).byType).toEqual([]);
    });

    it('orders by value only', () => {
        expect(largestHoldings(holdings.slice(0, 2), 1, 'BRL')[0]?.value).toBe(110000);
        expect(largestHoldings(holdings.slice(0, 2), 1, 'USD')).toEqual([]);
    });
});

describe('quantity', () => {
    it('reads Brazilian numbers into millionths and back', () => {
        expect(parseQuantityMicro('10')).toBe(10_000_000);
        expect(parseQuantityMicro('2,5')).toBe(2_500_000);
        expect(parseQuantityMicro('1.234,000001')).toBe(1_234_000_001);
        expect(parseQuantityMicro('')).toBe(0);
        expect(parseQuantityMicro('2.5')).toBeNull();
        expect(parseQuantityMicro('-1')).toBeNull();
        expect(parseQuantityMicro('1,0000001')).toBeNull();
        expect(formatQuantityMicro(2_500_000)).toBe('2,5');
        expect(formatQuantityMicro(0)).toBe('');
        expect(averagePrice(100000, 10_000_000)).toBe(10000);
        expect(averagePrice(100000, 0)).toBeNull();
    });
});

describe('toInvestmentDetails', () => {
    it('keeps only what the type asks', () => {
        const fields = { ...emptyInvestmentFields('fii'), indexer: 'cdi_percent' as const, rate: '100', maturityDate: TODAY, liquidity: 'daily' as const, quantity: '3' };

        expect(toInvestmentDetails(fields)).toMatchObject({ indexer: 'none', rateBp: 0, maturityDate: '', liquidity: 'unknown', quantityMicro: 3_000_000 });
        expect(toInvestmentDetails({ ...fields, type: 'cdb' })).toMatchObject({ indexer: 'cdi_percent', rateBp: 10000, maturityDate: TODAY, liquidity: 'daily', quantityMicro: 0 });
    });

    it('treats the rate as optional and refuses a wrong one', () => {
        const cdb = emptyInvestmentFields('cdb');

        expect(toInvestmentDetails(cdb)).toMatchObject({ indexer: 'none', rateBp: 0 });
        expect(toInvestmentDetails({ ...cdb, indexer: 'ipca_plus', rate: '' })).toMatchObject({ indexer: 'ipca_plus', rateBp: 0 });
        expect(toInvestmentDetails({ ...cdb, rate: '102,5%' })).toMatchObject({ rateBp: 10250 });
        expect(toInvestmentDetails({ ...cdb, rate: 'abc' })).toBeNull();
        expect(toInvestmentDetails({ ...cdb, rate: '2000' })).toBeNull();
    });

    it('round-trips a holding to be edited', () => {
        const stored = holding({ indexer: 'cdi_percent', rateBp: 11000, liquidity: 'daily', institution: 'Banco Exemplo' });

        expect(toInvestmentDetails(fieldsOfHolding(stored))).toMatchObject({ indexer: 'cdi_percent', rateBp: 11000, liquidity: 'daily', institution: 'Banco Exemplo' });
    });
});

describe('toInvestmentCreateRequest', () => {
    const fields = { ...emptyInvestmentFields(), name: ' CDB exemplo ' };

    it('sends the amount and day, with the optional value of today', () => {
        const request = toInvestmentCreateRequest('amount', fields, { ...opening, amountText: '1.000,00', date: '2026-06-01', fromAccountId: '7', valueText: '1.010,00' }, 'BRL', TODAY);

        expect(request).toMatchObject({ name: 'CDB exemplo', currency: 'BRL', amount: 100000, currentValue: 101000, fromAccountId: '7' });
        expect(request?.unixTime).toBe(investmentUnixTime('2026-06-01', TODAY));
    });

    it('sends a transfer just after the opening balance of the same day', () => {
        const external = toInvestmentCreateRequest('amount', fields, { ...opening, amountText: '10', date: '2026-06-01', fromAccountId: '0' }, 'BRL', TODAY);

        expect(investmentUnixTime('2026-06-01', TODAY)).toBe(external!.unixTime! + 1);
    });

    it('sends only the value of today in the other way', () => {
        expect(toInvestmentCreateRequest('value', fields, { ...opening, amountText: '50', fromAccountId: '7', valueText: '200' }, 'BRL', TODAY))
            .toMatchObject({ amount: 0, unixTime: 0, fromAccountId: '0', currentValue: 20000 });
    });

    it('is null while something is missing or wrong', () => {
        expect(toInvestmentCreateRequest('amount', fields, opening, 'BRL', TODAY)).toBeNull();
        expect(toInvestmentCreateRequest('value', fields, opening, 'BRL', TODAY)).toBeNull();
        expect(toInvestmentCreateRequest('value', { ...fields, name: ' ' }, { ...opening, valueText: '1' }, 'BRL', TODAY)).toBeNull();
        expect(toInvestmentCreateRequest('amount', fields, { ...opening, amountText: '1', date: '2026-07-01' }, 'BRL', TODAY)).toBeNull();
        expect(toInvestmentCreateRequest('amount', fields, { ...opening, amountText: '1', valueText: 'x' }, 'BRL', TODAY)).toBeNull();
    });
});

describe('amounts and days', () => {
    it('reads amounts', () => {
        expect(parseInvestmentAmount('')).toBe(0);
        expect(parseInvestmentAmount('10,5')).toBe(1050);
        expect(parseInvestmentAmount('-1')).toBeNull();
    });

    it('sends today as now', () => {
        expect(investmentUnixTime(TODAY, TODAY)).toBe(0);
        expect(investmentUnixTime('', TODAY)).toBe(0);
        expect(investmentUnixTime('2026-01-01', TODAY)).toBeGreaterThan(0);
    });
});

describe('types', () => {
    it('have a name, a hint and a tip in both languages', () => {
        for (const locale of [en, ptBR]) {
            for (const info of INVESTMENT_TYPES) {
                for (const key of [info.name, info.hint, info.tip]) {
                    const value = key.split('.').reduce<unknown>((node, part) => (node as Record<string, unknown> | undefined)?.[part], locale);
                    expect(value, key).toBeTypeOf('string');
                }
            }
        }
    });
});

describe('getBrotoLines', () => {
    const holdings = [holding({ value: 100000000, liquidity: 'daily', valueUnixTime: 1750000000 })];
    const summary = summarizeInvestments(holdings, 'BRL', TODAY);

    it('invites to note the first one', () => {
        expect(getBrotoLines(summarizeInvestments([], 'BRL', TODAY), 0, true)).toEqual([{ key: 'investments.broto.empty' }]);
    });

    it('tells only what the screen shows, without amounts when the values are hidden', () => {
        expect(getBrotoLines(summary, 1, true)).toContainEqual({ key: 'investments.broto.available', amount: 100000000 });
        expect(getBrotoLines(summary, 1, false).filter(line => line.amount !== undefined)).toEqual([]);
        expect(getBrotoLines(summary, 2, false)[0]).toEqual({ key: 'investments.broto.many', count: 2 });
    });

    it('fits the balloon in Portuguese', () => {
        for (const line of getBrotoLines(summary, 1, true).concat(getBrotoLines(summary, 25, true), { key: 'investments.broto.empty' })) {
            const text = (ptBR.investments.broto as Record<string, string>)[line.key.split('.')[2]!]!
                .replace('{count}', '25').replace('{amount}', 'R$ 1.000.000,00').replace('{date}', '31/12/2026');

            expect(text.length, text).toBeLessThanOrEqual(60);
        }
    });
});

describe('quotaTotal', () => {
    it('multiplies with integers, rounding half up', () => {
        expect(quotaTotal(10000000, 980)).toBe(9800);
        expect(quotaTotal(1500000, 1)).toBe(2);
        expect(quotaTotal(1234567, 100)).toBe(123);
        expect(quotaTotal(1000000000 * 1000000, 999999999)).toBeNull();
    });

    it('needs both fields', () => {
        expect(typedQuotaTotal('2', '10,50')).toBe(2100);
        expect(typedQuotaTotal('', '10')).toBeNull();
        expect(typedQuotaTotal('2', '')).toBeNull();
        expect(typedQuotaTotal('1.5', '10')).toBeNull();
    });
});

describe('canRedeem', () => {
    it('money or quotas can be redeemed, even quotas noted as worth nothing', () => {
        expect(canRedeem({ value: 100, quantityMicro: 0 })).toBe(true);
        expect(canRedeem({ value: 0, quantityMicro: 2000000 })).toBe(true);
        expect(canRedeem({ value: 0, quantityMicro: 0 })).toBe(false);
    });
});
