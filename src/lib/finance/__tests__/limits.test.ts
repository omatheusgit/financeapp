import { describe, expect, test } from 'vitest';

import { getCurrentLimitYearMonth, getLimitLevelColor, getLimitProgressValue, shiftLimitYearMonth } from '@/lib/finance/limits.ts';

describe('shiftLimitYearMonth', () => {
    test.each([
        [{ year: 2026, month: 3 }, 1, { year: 2026, month: 4 }],
        [{ year: 2026, month: 12 }, 1, { year: 2027, month: 1 }],
        [{ year: 2026, month: 1 }, -1, { year: 2025, month: 12 }],
        [{ year: 2026, month: 5 }, -17, { year: 2024, month: 12 }],
        [{ year: 2026, month: 5 }, 0, { year: 2026, month: 5 }]
    ])('%o shifted by %i', (from, months, want) => {
        expect(shiftLimitYearMonth(from, months)).toEqual(want);
    });
});

describe('getCurrentLimitYearMonth', () => {
    test('uses a 1-based month', () => {
        expect(getCurrentLimitYearMonth(new Date(2026, 11, 18))).toEqual({ year: 2026, month: 12 });
    });
});

describe('getLimitLevelColor', () => {
    test.each([
        ['ok', 'success'],
        ['warning', 'warning'],
        ['over', 'error']
    ] as const)('%s is %s', (level, color) => {
        expect(getLimitLevelColor(level)).toBe(color);
    });
});

describe('getLimitProgressValue', () => {
    test.each([
        [0, 0],
        [79.9, 79.9],
        [100, 100],
        [140, 100],
        [-5, 0],
        [Number.NaN, 0]
    ])('%f shows as %f', (percent, want) => {
        expect(getLimitProgressValue(percent)).toBe(want);
    });
});
