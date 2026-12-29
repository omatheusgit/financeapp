// Pure summary of the owner's business entries (issue #97). There is no separate space or
// user: business entries are the ones in company-flagged accounts, plus the ones in the
// "Empresa" category tree (and DAS and pro-labore) of the same login.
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
    readonly isCompanyAccount: (accountId: string) => boolean;
}

export interface BusinessSummary {
    readonly revenue: number;
    readonly das: number;
    readonly otherExpense: number;
    /** Revenue minus DAS and the other business expenses. */
    readonly result: number;
    /** Personal income from the business; shown apart, never part of the result. */
    readonly proLabore: number;
    /** Whether a company account has any income or expense in the period. */
    readonly hasCompanyAccountEntries: boolean;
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

        return primaryName === 'empresa' || primaryName === 'impostos da empresa' ? 'otherExpense' : null;
    }

    return null;
}

/**
 * A company account's income and expenses count whatever their category; transfers never do.
 * Each item gets one kind at most, so nothing is counted twice.
 */
function getItemKind(category: BusinessCategory, inCompanyAccount: boolean): BusinessKind | null {
    const kind = getBusinessKind(category);

    if (kind || !inCompanyAccount) {
        return kind;
    }

    if (category.type === CategoryType.Income) {
        return 'revenue';
    }

    return category.type === CategoryType.Expense ? 'otherExpense' : null;
}

export function summarizeBusiness(items: CategoryStatisticItem[], lookup: BusinessCategoryLookup, defaultCurrency: string, exchange: ExchangeAmountFunction): BusinessSummary {
    const totals: Record<BusinessKind, number> = { revenue: 0, das: 0, otherExpense: 0, proLabore: 0 };

    let hasCompanyAccountEntries = false;

    for (const item of items) {
        const category = lookup.getCategory(item.categoryId);
        const inCompanyAccount = lookup.isCompanyAccount(item.accountId);
        const kind = category ? getItemKind(category, inCompanyAccount) : null;
        const currency = lookup.getAccountCurrency(item.accountId);

        if (!kind || !currency) {
            continue;
        }

        hasCompanyAccountEntries = hasCompanyAccountEntries || inCompanyAccount;

        let amount: BigDecimal | null = parseBigDecimal(item.amount || '0');

        if (currency !== defaultCurrency) {
            amount = exchange(amount, currency, defaultCurrency);
        }

        if (amount) {
            totals[kind] += amount.truncate().toSafeIntegerNumber();
        }
    }

    return { ...totals, result: totals.revenue - totals.das - totals.otherExpense, hasCompanyAccountEntries };
}

export interface Withdrawal {
    readonly categoryId: string;
    readonly cents: number;
}

/** What left the company for the user's own accounts (pro-labore, profit), per transfer category, biggest first. */
export function groupWithdrawals(items: CategoryStatisticItem[], getAccountCurrency: (accountId: string) => string | null,
    defaultCurrency: string, exchange: ExchangeAmountFunction): Withdrawal[] {
    const totals = new Map<string, number>();

    for (const item of items) {
        const currency = getAccountCurrency(item.accountId);

        if (!currency) {
            continue;
        }

        let amount: BigDecimal | null = parseBigDecimal(item.amount || '0');

        if (currency !== defaultCurrency) {
            amount = exchange(amount, currency, defaultCurrency);
        }

        if (amount) {
            totals.set(item.categoryId, (totals.get(item.categoryId) ?? 0) + amount.truncate().toSafeIntegerNumber());
        }
    }

    return [ ...totals ].map(([ categoryId, cents ]) => ({ categoryId, cents })).sort((a, b) => b.cents - a.cents);
}
