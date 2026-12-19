import { describe, expect, test } from 'vitest';

import { getInstallmentSplit } from '@/lib/finance/installments.ts';

describe('getInstallmentSplit', () => {
    test('fridge: 3.599,00 in 18 installments matches the server split', () => {
        const parts = getInstallmentSplit(359900, 18);
        expect(parts.length).toBe(18);
        expect(parts.reduce((a, b) => a + b, 0)).toBe(359900);
        expect(parts[0]).toBe(19995);
        expect(parts[10]).toBe(19994);
        expect(parts[17]).toBe(19994);
    });

    test('even split', () => {
        expect(getInstallmentSplit(1200, 12)).toEqual(new Array(12).fill(100));
    });

    test('invalid input returns no parts', () => {
        expect(getInstallmentSplit(0, 3)).toEqual([]);
        expect(getInstallmentSplit(100, 0)).toEqual([]);
        expect(getInstallmentSplit(100, 361)).toEqual([]);
        expect(getInstallmentSplit(10.5, 2)).toEqual([]);
    });
});
