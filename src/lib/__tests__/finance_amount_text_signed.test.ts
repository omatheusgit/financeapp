import { describe, expect, it } from 'vitest';

import { parseSignedAmountTextToCents } from '@/lib/finance_amount_text.ts';

describe('parseSignedAmountTextToCents', () => {
    it('reads positive and negative balances', () => {
        expect(parseSignedAmountTextToCents('1.234,56')).toBe(123456);
        expect(parseSignedAmountTextToCents('-50')).toBe(-5000);
        expect(parseSignedAmountTextToCents('-0')).toBe(0);
    });

    it('rejects what is not an amount', () => {
        expect(parseSignedAmountTextToCents('')).toBeNull();
        expect(parseSignedAmountTextToCents('--5')).toBeNull();
        expect(parseSignedAmountTextToCents('abc')).toBeNull();
    });
});
