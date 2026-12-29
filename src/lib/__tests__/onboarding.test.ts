import { describe, expect, it } from 'vitest';

import { CategoryType } from '@/core/category.ts';
import {
    getOnboardingStorageKey,
    isOnboardingDone,
    markOnboardingDone,
    hasAnyFinanceData,
    shouldShowOnboarding,
    shouldOfferCategoryStep,
    getStarterExpenseCategories,
    buildStarterCategoryRequest,
    buildStarterIncomeAndTransferRequest,
    needsStarterCategories,
    declineStarterCategories,
    ONBOARDING_STARTER_CATEGORY_NAMES
} from '@/lib/onboarding.ts';

function memoryStorage(): Storage {
    const data: Record<string, string> = {};

    return {
        getItem: (key: string) => data[key] ?? null,
        setItem: (key: string, value: string) => { data[key] = value; }
    } as Storage;
}

const EMPTY = { accountCount: 0, limitCount: 0, goalCount: 0 };

describe('onboarding should-show decision', () => {
    it('shows for a brand-new user', () => {
        expect(shouldShowOnboarding(false, EMPTY)).toBe(true);
    });

    it('does not show once done', () => {
        expect(shouldShowOnboarding(true, EMPTY)).toBe(false);
    });

    it('does not show when there is any account, limit or goal', () => {
        expect(shouldShowOnboarding(false, { ...EMPTY, accountCount: 1 })).toBe(false);
        expect(shouldShowOnboarding(false, { ...EMPTY, limitCount: 2 })).toBe(false);
        expect(shouldShowOnboarding(false, { ...EMPTY, goalCount: 1 })).toBe(false);
        expect(hasAnyFinanceData(EMPTY)).toBe(false);
    });

    it('offers the category step only when there are no expense categories', () => {
        expect(shouldOfferCategoryStep(0)).toBe(true);
        expect(shouldOfferCategoryStep(3)).toBe(false);
    });
});

describe('onboarding completion storage', () => {
    it('uses a per-user key', () => {
        expect(getOnboardingStorageKey('42')).toBe('financeapp_onboarding_done_42');
    });

    it('remembers completion per user', () => {
        const storage = memoryStorage();

        expect(isOnboardingDone(storage, '1')).toBe(false);
        markOnboardingDone(storage, '1');
        expect(isOnboardingDone(storage, '1')).toBe(true);
        expect(isOnboardingDone(storage, '2')).toBe(false);
    });

    it('survives an unavailable storage', () => {
        const broken = { getItem: () => { throw new Error('denied'); }, setItem: () => { throw new Error('denied'); } };

        expect(isOnboardingDone(broken, '1')).toBe(false);
        expect(() => markOnboardingDone(broken, '1')).not.toThrow();
    });
});

describe('starter categories', () => {
    it('finds every configured starter name in the preset', () => {
        expect(getStarterExpenseCategories().map(c => c.name)).toEqual([...ONBOARDING_STARTER_CATEGORY_NAMES]);
    });

    it('builds expense categories with subcategories for the chosen names only', () => {
        const request = buildStarterCategoryRequest(['Moradia', 'Lazer', 'Inexistente']);

        expect(request.map(c => c.name)).toEqual(['Moradia', 'Lazer']);

        for (const category of request) {
            expect(category.type).toBe(CategoryType.Expense);
            expect(category.subCategories.length).toBeGreaterThan(0);
            expect(category.subCategories.every(sub => sub.type === CategoryType.Expense && sub.parentId === '0')).toBe(true);
        }
    });

    it('builds nothing when nothing is chosen', () => {
        expect(buildStarterCategoryRequest([])).toEqual([]);
    });
});

describe('onboarding income and transfer categories', () => {
    it('creates the missing types, each with subcategories', () => {
        const request = buildStarterIncomeAndTransferRequest(0, 0);

        expect(request.some(category => category.type === CategoryType.Income && category.name === 'Salário')).toBe(true);
        expect(request.some(category => category.type === CategoryType.Transfer)).toBe(true);
        expect(request.every(category => category.subCategories.length > 0)).toBe(true);
    });

    it('creates nothing when the user already has them', () => {
        expect(buildStarterIncomeAndTransferRequest(1, 1)).toEqual([]);
    });
});

describe('automatic starter categories', () => {
    it('only for a user with no category who did not switch them off', () => {
        const storage = memoryStorage();

        expect(needsStarterCategories(storage, '1', 0)).toBe(true);
        expect(needsStarterCategories(storage, '1', 1)).toBe(false);

        declineStarterCategories(storage, '1');
        expect(needsStarterCategories(storage, '1', 0)).toBe(false);
        expect(needsStarterCategories(storage, '2', 0)).toBe(true);
    });
});
