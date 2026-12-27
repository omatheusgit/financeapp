// Pure helpers for the "Quanto sobra no mês" widget. The rule itself (safe to spend, per day)
// lives in pkg/finance/forecast; these only shape what the widget draws.

import type { SafeToSpendResponse } from '@/models/finance_forecast.ts';

export interface SafeToSpendSegments {
    readonly safe: number; // percent of the bar, 0-100
    readonly card: number;
    readonly bills: number; // bills and installments
    readonly save: number;
}

// Splits the money of the month (what there is plus what is still to arrive) into what is still
// free, what is already on the cards, what is still to be paid and what is to be saved. When the
// commitments are bigger than the money, there is no free part.
export function getSafeToSpendSegments(forecast: Pick<SafeToSpendResponse, 'available' | 'incoming' | 'cardDebt' | 'unpaidBills' | 'unpaidInstallments' | 'toSave'> & Partial<Pick<SafeToSpendResponse, 'reservedForGoals'>>): SafeToSpendSegments {
    const money = forecast.available + forecast.incoming;
    const bills = forecast.unpaidBills + forecast.unpaidInstallments;
    // Money reserved for goals is put aside too, so it is drawn with what is to be saved.
    const save = forecast.toSave + (forecast.reservedForGoals ?? 0);
    const committed = forecast.cardDebt + bills + save;

    if (money <= 0 && committed <= 0) {
        return { safe: 0, card: 0, bills: 0, save: 0 };
    }

    const total = Math.max(money, committed);
    const percent = (value: number): number => Math.max(0, Math.min(100, value * 100 / total));

    return {
        safe: percent(Math.max(0, money - committed)),
        card: percent(forecast.cardDebt),
        bills: percent(bills),
        save: percent(save)
    };
}
