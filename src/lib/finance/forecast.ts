// Pure helpers for the "Quanto sobra no mês" widget. The rule itself (safe to spend, per day)
// lives in pkg/finance/forecast; these only shape what the widget draws.

import type { SafeToSpendResponse } from '@/models/finance_forecast.ts';

export interface SafeToSpendSegments {
    readonly safe: number; // percent of the bar, 0-100
    readonly bills: number;
    readonly statements: number;
    readonly installments: number;
}

// Splits the available money into what is still free, bills to pay and statements to pay.
// When the payments are bigger than the money, the bar is all payments (no free part).
export function getSafeToSpendSegments(forecast: Pick<SafeToSpendResponse, 'available' | 'unpaidBills' | 'unpaidStatements'> & { readonly unpaidInstallments?: number }): SafeToSpendSegments {
    const unpaidInstallments = forecast.unpaidInstallments ?? 0;
    const committed = forecast.unpaidBills + forecast.unpaidStatements + unpaidInstallments;

    if (forecast.available <= 0 && committed <= 0) {
        return { safe: 0, bills: 0, statements: 0, installments: 0 };
    }

    const total = Math.max(forecast.available, committed);
    const percent = (value: number): number => Math.max(0, Math.min(100, value * 100 / total));

    return {
        safe: percent(Math.max(0, forecast.available - committed)),
        bills: percent(forecast.unpaidBills),
        statements: percent(forecast.unpaidStatements),
        installments: percent(unpaidInstallments)
    };
}
