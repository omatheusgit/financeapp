// Pure helpers for the "Quanto sobra no mês" widget. The rule itself (safe to spend, per day)
// lives in pkg/finance/forecast; these only shape what the widget draws.

import type { SafeToSpendResponse } from '@/models/finance_forecast.ts';

export interface SafeToSpendSegments {
    readonly safe: number; // percent of the bar, 0-100
    readonly card: number;
    readonly bills: number; // bills and installments
}

// Splits the money to spend into what is still free, what is already on the cards and what is
// still to be paid. When the commitments are bigger than the money, there is no free part.
export function getSafeToSpendSegments(forecast: Pick<SafeToSpendResponse, 'available' | 'cardDebt' | 'unpaidBills' | 'unpaidInstallments'>): SafeToSpendSegments {
    const bills = forecast.unpaidBills + forecast.unpaidInstallments;
    const committed = forecast.cardDebt + bills;

    if (forecast.available <= 0 && committed <= 0) {
        return { safe: 0, card: 0, bills: 0 };
    }

    const total = Math.max(forecast.available, committed);
    const percent = (value: number): number => Math.max(0, Math.min(100, value * 100 / total));

    return {
        safe: percent(Math.max(0, forecast.available - committed)),
        card: percent(forecast.cardDebt),
        bills: percent(bills)
    };
}
