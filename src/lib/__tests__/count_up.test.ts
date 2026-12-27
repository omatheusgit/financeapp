import { describe, expect, test } from 'vitest';

import { getCountUpValue } from '../count_up.ts';

describe('getCountUpValue', () => {
    test('starts at the previous value and ends at the new one', () => {
        expect(getCountUpValue(555141, 550641, 0, 700)).toBe(555141);
        expect(getCountUpValue(555141, 550641, 700, 700)).toBe(550641);
        expect(getCountUpValue(555141, 550641, 5000, 700)).toBe(550641);
    });

    test('moves towards the target in whole cents', () => {
        const value = getCountUpValue(1000, 0, 350, 700);

        expect(Number.isInteger(value)).toBe(true);
        expect(value).toBeLessThan(500);
        expect(value).toBeGreaterThan(0);
    });
});
