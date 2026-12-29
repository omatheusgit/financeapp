// Pure helpers for the first-run onboarding wizard (issue #188). The storage key uses the username,
// because session tokens are opaque and the web client never receives the user id. The wizard shows once, after the
// first login, when the user has no accounts, no limits and no goals yet.

import { CategoryType, type PresetCategory } from '@/core/category.ts';
import { IconType } from '@/core/icon.ts';
import type { TransactionCategoryCreateWithSubCategories } from '@/models/transaction_category.ts';
import { FINANCEAPP_EXPENSE_CATEGORIES, FINANCEAPP_INCOME_CATEGORIES, FINANCEAPP_TRANSFER_CATEGORIES } from '@/consts/finance_category.ts';

export const ONBOARDING_STORAGE_KEY_PREFIX: string = 'financeapp_onboarding_done_';

// Primary expense categories offered when the user has none, in this order. The names are the
// ones of the financeapp preset (see src/consts/finance_category.ts).
export const ONBOARDING_STARTER_CATEGORY_NAMES: readonly string[] = [
    'Alimentação',
    'Moradia',
    'Contas da casa',
    'Transporte',
    'Saúde e beleza',
    'Assinaturas',
    'Compras',
    'Lazer'
];

export interface OnboardingUserData {
    readonly accountCount: number;
    readonly limitCount: number;
    readonly goalCount: number;
}

export function getOnboardingStorageKey(userKey: string): string {
    return `${ONBOARDING_STORAGE_KEY_PREFIX}${userKey}`;
}

export function isOnboardingDone(storage: Pick<Storage, 'getItem'>, userKey: string): boolean {
    try {
        return !!storage.getItem(getOnboardingStorageKey(userKey));
    } catch {
        return false;
    }
}

export function markOnboardingDone(storage: Pick<Storage, 'setItem'>, userKey: string): void {
    try {
        storage.setItem(getOnboardingStorageKey(userKey), '1');
    } catch {
        // Storage can be unavailable (private mode); the wizard may then show again, which is harmless.
    }
}

export function hasAnyFinanceData(data: OnboardingUserData): boolean {
    return data.accountCount > 0 || data.limitCount > 0 || data.goalCount > 0;
}

// The wizard is for brand-new users only: not finished before and nothing created yet.
export function shouldShowOnboarding(done: boolean, data: OnboardingUserData): boolean {
    return !done && !hasAnyFinanceData(data);
}

// Who switched the preset off on the signup screen keeps an empty list (ADR-0033).
export const NO_STARTER_CATEGORIES_STORAGE_KEY_PREFIX: string = 'financeapp_no_starter_categories_';

export function declineStarterCategories(storage: Pick<Storage, 'setItem'>, userKey: string): void {
    try {
        storage.setItem(`${NO_STARTER_CATEGORIES_STORAGE_KEY_PREFIX}${userKey}`, '1');
    } catch {
        // Storage can be unavailable (private mode).
    }
}

// An account without any category, of any type, gets the whole preset at first run.
export function needsStarterCategories(storage: Pick<Storage, 'getItem'>, userKey: string, categoryCount: number): boolean {
    try {
        return categoryCount < 1 && !storage.getItem(`${NO_STARTER_CATEGORIES_STORAGE_KEY_PREFIX}${userKey}`);
    } catch {
        return categoryCount < 1;
    }
}

// Step 2 is skipped when the user already has expense categories.
export function shouldOfferCategoryStep(expenseCategoryCount: number): boolean {
    return expenseCategoryCount < 1;
}

export function getStarterExpenseCategories(): PresetCategory[] {
    const result: PresetCategory[] = [];

    for (const name of ONBOARDING_STARTER_CATEGORY_NAMES) {
        const category = FINANCEAPP_EXPENSE_CATEGORIES.find(item => item.name === name);

        if (category) {
            result.push(category);
        }
    }

    return result;
}

// Builds the batch request for the chosen starter categories, with their subcategories
// (transactions must use a subcategory).
export function buildStarterCategoryRequest(selectedNames: readonly string[]): TransactionCategoryCreateWithSubCategories[] {
    return getStarterExpenseCategories()
        .filter(category => selectedNames.includes(category.name))
        .map(category => toCreateRequest(category, CategoryType.Expense));
}

// The wizard only asks about expenses, but without income and transfer categories a new user cannot
// record a salary or pay a card, so the missing ones are created along with the chosen expenses.
export function buildStarterIncomeAndTransferRequest(incomeCount: number, transferCount: number): TransactionCategoryCreateWithSubCategories[] {
    const income = incomeCount < 1 ? FINANCEAPP_INCOME_CATEGORIES.map(category => toCreateRequest(category, CategoryType.Income)) : [];
    const transfer = transferCount < 1 ? FINANCEAPP_TRANSFER_CATEGORIES.map(category => toCreateRequest(category, CategoryType.Transfer)) : [];

    return [...income, ...transfer];
}

function toCreateRequest(category: PresetCategory, type: CategoryType): TransactionCategoryCreateWithSubCategories {
    return {
        name: category.name,
        type: type,
        icon: category.categoryIconId,
        iconType: IconType.System,
        color: category.color,
        subCategories: category.subCategories.map(sub => ({
            name: sub.name,
            type: type,
            parentId: '0',
            icon: sub.categoryIconId,
            iconType: IconType.System,
            color: sub.color,
            comment: '',
            clientSessionId: ''
        }))
    };
}
