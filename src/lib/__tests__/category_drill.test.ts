import { describe, expect, it } from 'vitest';

import {
    buildCategoryListRoute,
    convertToDefaultCurrency,
    resolveCurrency,
    getMonthDeltaOfKey,
    getMonthDeltaOfSwipe,
    getSharePercent,
    pickTopEntries,
    shiftMonthWithin,
    summarizeDrill
} from '@/lib/category_drill.ts';
import { DateRange } from '@/core/datetime.ts';

const entry = (id: string, cents: number, time = 100) => ({ id, time, description: id, cents });

describe('pickTopEntries', () => {
    it('keeps the five biggest, biggest first', () => {
        const entries = [ 10, 500, 30, 400, 20, 300, 200, 100 ].map((cents, index) => entry(`e${index}`, cents));
        expect(pickTopEntries(entries).map(item => item.cents)).toEqual([ 500, 400, 300, 200, 100 ]);
    });

    it('breaks ties by most recent and does not change the input', () => {
        const entries = [ entry('a', 100, 1), entry('b', 100, 9) ];
        expect(pickTopEntries(entries).map(item => item.id)).toEqual([ 'b', 'a' ]);
        expect(entries.map(item => item.id)).toEqual([ 'a', 'b' ]);
    });

    it('drops refunds and zero amounts, and handles empty input', () => {
        expect(pickTopEntries([ entry('a', 0), entry('b', -5) ])).toEqual([]);
        expect(pickTopEntries([])).toEqual([]);
    });
});

describe('getSharePercent', () => {
    it('goes above 100 when the limit was exceeded', () => {
        expect(getSharePercent(750, 500)).toBe(150);
    });


    it('rounds to one decimal', () => {
        expect(getSharePercent(1, 3)).toBe(33.3);
        expect(getSharePercent(2, 3)).toBe(66.7);
    });

    it('is 0 without a total', () => {
        expect(getSharePercent(5, 0)).toBe(0);
        expect(getSharePercent(0, 100)).toBe(0);
            });
});

describe('summarizeDrill', () => {
    it('counts all entries but lists the top ones', () => {
        const summary = summarizeDrill([ entry('a', 100), entry('b', 300) ], 400, 1600, 1);
        expect(summary.count).toBe(2);
        expect(summary.entries.map(item => item.id)).toEqual([ 'b' ]);
        expect(summary.sharePercent).toBe(25);
    });
});

describe('buildCategoryListRoute', () => {
    it('uses the contract of the transaction list', () => {
        expect(buildCategoryListRoute([ '1', '2' ], 10, 20)).toBe(`/transaction/list?type=3&categoryIds=1,2&dateType=${DateRange.Custom.type}&minTime=10&maxTime=20`);
    });
});

describe('shiftMonthWithin', () => {
    it('moves across years', () => {
        expect(shiftMonthWithin('2026-01', -1, '2025-01', '2026-12')).toBe('2025-12');
        expect(shiftMonthWithin('2026-11', 1, '2025-01', '2026-12')).toBe('2026-12');
    });

    it('stops at both ends', () => {
        expect(shiftMonthWithin('2026-12', 1, '2025-01', '2026-12')).toBeNull();
        expect(shiftMonthWithin('2025-01', -1, '2025-01', '2026-12')).toBeNull();
    });
});

describe('swipe and key mapping', () => {
    it('maps a right swipe to the previous month', () => {
        expect(getMonthDeltaOfSwipe('confirm')).toBe(-1);
        expect(getMonthDeltaOfSwipe('edit')).toBe(1);
    });

    it('maps only the horizontal arrows', () => {
        expect(getMonthDeltaOfKey('ArrowLeft')).toBe(-1);
        expect(getMonthDeltaOfKey('ArrowRight')).toBe(1);
        expect(getMonthDeltaOfKey('ArrowUp')).toBe(0);
    });
});

describe('currency resolution', () => {
    it('prefers the embedded currency and falls back to the account one', () => {
        expect(resolveCurrency('USD', 'BRL')).toBe('USD');
        expect(resolveCurrency(undefined, 'USD')).toBe('USD');
        expect(resolveCurrency(undefined, undefined)).toBeUndefined();
    });

    it('converts only foreign currencies and fails without a rate', () => {
        const convert = (amount: number, from: string) => from === 'USD' ? amount * 5 : null;
        expect(convertToDefaultCurrency(100, 'USD', 'BRL', convert)).toBe(500);
        expect(convertToDefaultCurrency(100, 'BRL', 'BRL', convert)).toBe(100);
        expect(convertToDefaultCurrency(100, undefined, 'BRL', convert)).toBe(100);
        expect(convertToDefaultCurrency(100, 'EUR', 'BRL', convert)).toBeNull();
    });
});
