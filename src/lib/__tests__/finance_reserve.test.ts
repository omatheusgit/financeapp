import { describe, expect, test } from 'vitest';

import { getReserveCoverage } from '@/lib/finance_reserve.ts';
import type { ReserveResponse } from '@/models/finance_reserve.ts';

const reserve = (total: number, monthlyCost: number, months = 0): ReserveResponse =>
    ({ total, monthlyCost, months, confirmed: false, estimated: true });

describe('getReserveCoverage', () => {
    test('keeps the server numbers and fills the bar towards 6 months, rounded down', () => {
        expect(getReserveCoverage(reserve(599999, 200000, 2.9))).toEqual({ total: 599999, monthlyCost: 200000, months: 2.9, confirmed: false, estimated: true, progress: 49 });
    });

    test('caps the bar at the target', () => {
        expect(getReserveCoverage(reserve(2000000, 100000, 20))?.progress).toBe(100);
    });

    test('is empty without an answer, a reserve or spending', () => {
        expect(getReserveCoverage(null)).toBeNull();
        expect(getReserveCoverage(reserve(0, 100000))).toBeNull();
        expect(getReserveCoverage(reserve(1000, 0))).toBeNull();
    });
});
