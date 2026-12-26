import { describe, expect, test } from 'vitest';
import { sumByCurrency, withLinkedAccount } from '@/lib/finance/linked.ts';

describe('withLinkedAccount', () => {
    const shown = { id: '1' };
    const hidden = { id: '2' };
    const all = { '1': shown, '2': hidden };

    test('adds the linked account that is not listed', () => {
        expect(withLinkedAccount([shown], '2', all)).toEqual([shown, hidden]);
    });

    test('keeps the list otherwise', () => {
        expect(withLinkedAccount([shown], '1', all)).toEqual([shown]);
        expect(withLinkedAccount([shown], null, all)).toEqual([shown]);
        expect(withLinkedAccount([shown], '9', all)).toEqual([shown]);
    });
});

describe('sumByCurrency', () => {
    test('never adds different currencies together', () => {
        expect(sumByCurrency([{ currency: 'BRL', amount: 50000 }, { currency: 'USD', amount: 10000 }, { currency: 'BRL', amount: 100 }]))
            .toEqual([{ currency: 'BRL', amount: 50100 }, { currency: 'USD', amount: 10000 }]);
    });
});
