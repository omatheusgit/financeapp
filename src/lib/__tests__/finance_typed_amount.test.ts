import { describe, expect, test } from 'vitest';

import { getTypedAmount, getTypedAmountDigits } from '@/lib/finance_typed_amount.ts';

describe('amount typed on the device keyboard', () => {
    test('digits fill the cents first', () => {
        expect(getTypedAmount('3500', 2, 999999)).toBe(3500);
        expect(getTypedAmount('5', 2, 999999)).toBe(5);
        expect(getTypedAmount('', 2, 999999)).toBe(0);
    });

    test('currencies with fewer decimals', () => {
        expect(getTypedAmount('35', 0, 999999)).toBe(3500);
        expect(getTypedAmount('35', 1, 999999)).toBe(350);
    });

    test('anything that is not a digit is ignored', () => {
        expect(getTypedAmount('1.2,3-', 2, 999999)).toBe(123);
    });

    test('past the largest amount', () => {
        expect(getTypedAmount('1000000', 2, 999999)).toBeUndefined();
    });

    test('the digits of an amount already set', () => {
        expect(getTypedAmountDigits(3500, 2)).toBe('3500');
        expect(getTypedAmountDigits(3500, 0)).toBe('35');
        expect(getTypedAmountDigits(0, 2)).toBe('');
    });
});

describe('editing a negative amount', () => {
    test('keeps the minus sign, which the keyboard cannot type', () => {
        expect(getTypedAmount('500', 2, 999999, -5000)).toBe(-500);
        expect(getTypedAmount('500000', 2, 999999, -5000)).toBe(-500000);
        expect(getTypedAmount('', 2, 999999, -5000)).toBe(0);
        expect(getTypedAmount('500', 2, 999999, 5000)).toBe(500);
    });
});
