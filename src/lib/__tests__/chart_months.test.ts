import { describe, expect, test } from 'vitest';

import { getValueAxisCap, getVisibleMonthStart } from '@/lib/chart_months.ts';

const empty = { income: 0, expense: 0 };
const used = { income: 100, expense: 50 };

describe('getVisibleMonthStart', () => {
    test('drops the leading months without entries', () => {
        expect(getVisibleMonthStart([empty, empty, used, empty, used], 800)).toBe(2);
    });

    test('keeps the most recent months that fit', () => {
        expect(getVisibleMonthStart(Array(12).fill(used), 170)).toBe(7);
    });

    test('keeps everything before the width is known', () => {
        expect(getVisibleMonthStart([used, used], 0)).toBe(0);
    });
});

describe('getValueAxisCap', () => {
    test('caps a value far above the others', () => {
        expect(getValueAxisCap([1000, 100, 90])).toBeCloseTo(115);
    });

    test('leaves similar values alone', () => {
        expect(getValueAxisCap([250, 100])).toBeUndefined();
        expect(getValueAxisCap([250])).toBeUndefined();
        expect(getValueAxisCap([])).toBeUndefined();
    });
});
