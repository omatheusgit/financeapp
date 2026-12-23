import { describe, expect, test } from 'vitest';

import { getSafeToSpendSegments } from '@/lib/finance/forecast.ts';

describe('getSafeToSpendSegments', () => {
    test.each([
        ['money left over', { available: 10000, cardDebt: 3000, unpaidBills: 2000, unpaidInstallments: 0 }, { safe: 50, card: 30, bills: 20 }],
        ['nothing to pay', { available: 10000, cardDebt: 0, unpaidBills: 0, unpaidInstallments: 0 }, { safe: 100, card: 0, bills: 0 }],
        ['commitments bigger than the money', { available: 1000, cardDebt: 1000, unpaidBills: 3000, unpaidInstallments: 0 }, { safe: 0, card: 25, bills: 75 }],
        ['no money and no payments', { available: 0, cardDebt: 0, unpaidBills: 0, unpaidInstallments: 0 }, { safe: 0, card: 0, bills: 0 }],
        ['negative balance', { available: -500, cardDebt: 0, unpaidBills: 1000, unpaidInstallments: 0 }, { safe: 0, card: 0, bills: 100 }],
        ['installments count with the bills', { available: 10000, cardDebt: 3000, unpaidBills: 2000, unpaidInstallments: 1000 }, { safe: 40, card: 30, bills: 30 }]
    ])('%s', (_name, forecast, want) => {
        expect(getSafeToSpendSegments(forecast)).toEqual(want);
    });
});
