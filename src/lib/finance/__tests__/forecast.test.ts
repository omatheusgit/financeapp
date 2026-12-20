import { describe, expect, test } from 'vitest';

import { getSafeToSpendSegments } from '@/lib/finance/forecast.ts';

describe('getSafeToSpendSegments', () => {
    test.each([
        ['money left over', { available: 10000, unpaidBills: 2000, unpaidStatements: 3000 }, { safe: 50, bills: 20, statements: 30, installments: 0 }],
        ['nothing to pay', { available: 10000, unpaidBills: 0, unpaidStatements: 0 }, { safe: 100, bills: 0, statements: 0, installments: 0 }],
        ['payments bigger than the money', { available: 1000, unpaidBills: 3000, unpaidStatements: 1000 }, { safe: 0, bills: 75, statements: 25, installments: 0 }],
        ['no money and no payments', { available: 0, unpaidBills: 0, unpaidStatements: 0 }, { safe: 0, bills: 0, statements: 0, installments: 0 }],
        ['negative balance', { available: -500, unpaidBills: 1000, unpaidStatements: 0 }, { safe: 0, bills: 100, statements: 0, installments: 0 }],
        ['installments count as payments', { available: 10000, unpaidBills: 2000, unpaidStatements: 3000, unpaidInstallments: 1000 }, { safe: 40, bills: 20, statements: 30, installments: 10 }]
    ])('%s', (_name, forecast, want) => {
        expect(getSafeToSpendSegments(forecast)).toEqual(want);
    });
});
