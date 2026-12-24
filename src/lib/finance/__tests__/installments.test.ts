import { describe, expect, test } from 'vitest';

import { getInstallmentSplit, getPurchaseFromInstallment } from '@/lib/finance/installments.ts';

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

describe('getPurchaseFromInstallment', () => {
    test('6 of 12 at 200.00: five are paid and seven are left', () => {
        expect(getPurchaseFromInstallment(20000, 12, 6)).toEqual({ totalAmount: 240000, alreadyPaid: 5, remaining: 7 });
    });

    test('the split of the total gives back the same installment', () => {
        expect(getInstallmentSplit(3333 * 7, 7)).toEqual(new Array(7).fill(3333));
    });

    test('first and last installments', () => {
        expect(getPurchaseFromInstallment(100, 3, 1)).toEqual({ totalAmount: 300, alreadyPaid: 0, remaining: 3 });
        expect(getPurchaseFromInstallment(100, 3, 3)).toEqual({ totalAmount: 300, alreadyPaid: 2, remaining: 1 });
    });

    test('invalid input returns null', () => {
        expect(getPurchaseFromInstallment(0, 12, 1)).toBeNull();
        expect(getPurchaseFromInstallment(100, 12, 0)).toBeNull();
        expect(getPurchaseFromInstallment(100, 12, 13)).toBeNull();
        expect(getPurchaseFromInstallment(100, 361, 1)).toBeNull();
    });
});
