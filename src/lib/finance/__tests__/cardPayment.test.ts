import { describe, expect, test } from 'vitest';

import {
    getCardPaymentSourceAccounts,
    getCardPaymentUnixTime,
    pickCardPaymentSourceAccount,
    toDateInputValue
} from '@/lib/finance/cardPayment.ts';

const accounts = [
    { id: '1', name: 'Conta corrente', category: 2, currency: 'BRL', hidden: false },
    { id: '2', name: 'Poupança', category: 8, currency: 'BRL', hidden: false },
    { id: '3', name: 'Conta em dólar', category: 2, currency: 'USD', hidden: false },
    { id: '4', name: 'Conta oculta', category: 2, currency: 'BRL', hidden: true },
    { id: '5', name: 'Cartão', category: 3, currency: 'BRL', hidden: false },
    { id: '6', name: 'Carteira', category: 1, currency: 'BRL', hidden: false }
];

describe('getCardPaymentSourceAccounts', () => {
    test.each([
        ['BRL', ['1', '2']],
        ['USD', ['3']],
        ['EUR', []]
    ])('%s card', (currency, want) => {
        expect(getCardPaymentSourceAccounts(accounts, currency).map(a => a.id)).toEqual(want);
    });
});

describe('pickCardPaymentSourceAccount', () => {
    const sources = getCardPaymentSourceAccounts(accounts, 'BRL');

    test.each([
        ['last used still valid', '2', '2'],
        ['no last used', null, '1'],
        ['last used is now hidden', '4', '1'],
        ['last used in another currency', '3', '1']
    ])('%s', (_name, lastUsed, want) => {
        expect(pickCardPaymentSourceAccount(sources, lastUsed)).toBe(want);
    });

    test('no source account', () => {
        expect(pickCardPaymentSourceAccount([], '1')).toBe('');
    });
});

describe('getCardPaymentUnixTime', () => {
    const now = new Date(2027, 0, 8, 9, 30, 15);

    test.each([
        ['today keeps the current time', toDateInputValue(now), Math.floor(now.getTime() / 1000)],
        ['another day is noon', '2027-01-05', Math.floor(new Date(2027, 0, 5, 12).getTime() / 1000)],
        ['empty', '', 0],
        ['invalid day', '2027-02-30', 0],
        ['wrong format', '05/01/2027', 0]
    ])('%s', (_name, value, want) => {
        expect(getCardPaymentUnixTime(value, now)).toBe(want);
    });
});
