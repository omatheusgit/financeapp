import { describe, expect, test } from 'vitest';

import { getReserveCoverage, getReserveSettings, getReserveStep } from '@/lib/finance_reserve.ts';
import type { ReserveResponse } from '@/models/finance_reserve.ts';

const reserve = (total: number, monthlyCost: number, months = 0): ReserveResponse =>
    ({ total, monthlyCost, months, confirmed: false, estimated: true, suggestedCost: monthlyCost, ownerCost: false, greenMonths: 6, fullMonths: 12 });

describe('getReserveCoverage', () => {
    test('keeps the server numbers and fills the bar towards the green step, rounded down', () => {
        expect(getReserveCoverage(reserve(599999, 200000, 2.9))).toEqual({ ...reserve(599999, 200000, 2.9), stage: 'building', target: 6, progress: 49, needsCost: false });
    });

    test('after the green step the bar goes to the full one', () => {
        expect(getReserveCoverage(reserve(900000, 100000, 9))).toMatchObject({ stage: 'green', target: 12, progress: 75 });
        expect(getReserveCoverage(reserve(600000, 100000, 6))).toMatchObject({ stage: 'green' });
        expect(getReserveCoverage(reserve(599999, 100000, 5.9))).toMatchObject({ stage: 'building' });
    });

    test('is full at the full step and caps the bar', () => {
        expect(getReserveCoverage(reserve(2000000, 100000, 20))).toMatchObject({ stage: 'full', target: 12, progress: 100 });
        expect(getReserveCoverage(reserve(1200000, 100000, 12))).toMatchObject({ stage: 'full' });
    });

    test('follows the steps of the owner', () => {
        expect(getReserveCoverage({ ...reserve(400000, 100000, 4), greenMonths: 3, fullMonths: 4 })).toMatchObject({ stage: 'full' });
    });

    test('keeps the card without a monthly cost, so the owner can inform it', () => {
        expect(getReserveCoverage(reserve(1000, 0))).toMatchObject({ needsCost: true, progress: 0, total: 1000 });
    });

    test('is empty without an answer or a reserve', () => {
        expect(getReserveCoverage(null)).toBeNull();
        expect(getReserveCoverage(reserve(0, 100000))).toBeNull();
    });
});

describe('getReserveSettings', () => {
    test('accepts a cost and steps from 1 to 60, green not after full', () => {
        expect(getReserveSettings(250000, '6', '12')).toEqual({ monthlyCost: 250000, greenMonths: 6, fullMonths: 12 });
        expect(getReserveSettings(0, '1', ' 60 ')).toEqual({ monthlyCost: 0, greenMonths: 1, fullMonths: 60 });
        expect(getReserveSettings(100, '12', '12')).not.toBeNull();
    });

    test('refuses what the server would refuse', () => {
        expect(getReserveSettings(null, '6', '12')).toBeNull();
        expect(getReserveSettings(-1, '6', '12')).toBeNull();
        expect(getReserveSettings(10000000000001, '6', '12')).toBeNull();
        expect(getReserveSettings(100, '0', '12')).toBeNull();
        expect(getReserveSettings(100, '6', '61')).toBeNull();
        expect(getReserveSettings(100, '13', '12')).toBeNull();
        expect(getReserveSettings(100, '6,5', '12')).toBeNull();
        expect(getReserveSettings(100, '', '12')).toBeNull();
    });
});

describe('getReserveStep', () => {
    test('names 6 and 12 months only while they are the steps', () => {
        const steps = { greenMonths: 6, fullMonths: 12 };

        expect(getReserveStep(6, steps)).toBe('green');
        expect(getReserveStep(12, steps)).toBe('full');
        expect(getReserveStep(3, steps)).toBeUndefined();
        expect(getReserveStep(6, { greenMonths: 9, fullMonths: 12 })).toBeUndefined();
        expect(getReserveStep(12, { greenMonths: 6, fullMonths: 24 })).toBeUndefined();
    });
});
