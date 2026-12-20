import { describe, expect, test } from 'vitest';

import { parseAmountTextToCents } from '@/lib/finance_amount_text.ts';

describe('parseAmountTextToCents', () => {
    test.each([
        ['1200', 120000],
        ['1200,5', 120050],
        ['1200,50', 120050],
        ['1200.50', 120050],
        ['1.234,56', 123456],
        ['1,234.56', 123456],
        ['0,99', 99],
        [' 80 ', 8000],
        ['1.000', 100000]
    ])('%s is %i centavos', (text, cents) => {
        expect(parseAmountTextToCents(text)).toBe(cents);
    });

    test.each(['', 'abc', '-5', '12,345,6x', '1,2,3,', '0,500', '0.123', '1.234,567', '1.234.56,7', '1,234,56', '1.234.567,890'])('%s is invalid', text => {
        expect(parseAmountTextToCents(text)).toBeNull();
    });
});
