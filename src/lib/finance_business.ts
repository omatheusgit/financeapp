// Pure summary of the owner's business entries (issue #97). There is no separate space or
// user: business entries are the ones in the "Empresa" category tree of the same login.
// Kept directly under src/lib so vite.config.ts puts it in the shared 'common' chunk.
// Amounts are integers in the smallest currency unit (centavos).

import type { BigDecimal } from '@/core/numeral.ts';
import { CategoryType } from '@/core/category.ts';

import { parseBigDecimal } from '@/lib/numeral.ts';
import type { CategoryStatisticItem, ExchangeAmountFunction } from '@/lib/finance_reports.ts';

export interface BusinessCategory {
    readonly type: number;
    readonly name: string;
    /** Name of the top-level category (the own name for a top-level category). */
    readonly primaryName: string;
}

export interface BusinessCategoryLookup {
    readonly getCategory: (categoryId: string) => BusinessCategory | null;
    readonly getAccountCurrency: (accountId: string) => string | null;
}

export interface BusinessSummary {
    readonly revenue: number;
    readonly das: number;
    readonly otherExpense: number;
    /** Revenue minus DAS and the other business expenses. */
    readonly result: number;
    /** Personal income from the business; shown apart, never part of the result. */
    readonly proLabore: number;
}

export type BusinessKind = 'revenue' | 'das' | 'otherExpense' | 'proLabore';

function normalize(name: string): string {
    return name.normalize('NFD').replace(/[\u0300-\u036f]/g, '').trim().toLowerCase();
}

export function getBusinessKind(category: BusinessCategory): BusinessKind | null {
    const name = normalize(category.name);
    const primaryName = normalize(category.primaryName);

    if (category.type === CategoryType.Income) {
        if (name === 'pro-labore' || primaryName === 'pro-labore') {
            return 'proLabore';
        }

        return primaryName === 'empresa' || name === 'receita da empresa' ? 'revenue' : null;
    }

    if (category.type === CategoryType.Expense) {
        // "DAS" or "DAS (MEI/Simples)", wherever it is filed
        if (/^das($|\s*\()/.test(name)) {
            return 'das';
        }

        return primaryName === 'empresa' ? 'otherExpense' : null;
    }

    return null;
}

export function summarizeBusiness(items: CategoryStatisticItem[], lookup: BusinessCategoryLookup, defaultCurrency: string, exchange: ExchangeAmountFunction): BusinessSummary {
    const totals: Record<BusinessKind, number> = { revenue: 0, das: 0, otherExpense: 0, proLabore: 0 };

    for (const item of items) {
        const category = lookup.getCategory(item.categoryId);
        const kind = category ? getBusinessKind(category) : null;
        const currency = lookup.getAccountCurrency(item.accountId);

        if (!kind || !currency) {
            continue;
        }

        let amount: BigDecimal | null = parseBigDecimal(item.amount || '0');

        if (currency !== defaultCurrency) {
            amount = exchange(amount, currency, defaultCurrency);
        }

        if (amount) {
            totals[kind] += amount.truncate().toSafeIntegerNumber();
        }
    }

    return { ...totals, result: totals.revenue - totals.das - totals.otherExpense };
}
