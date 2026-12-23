import { describe, expect, test } from 'vitest';

import { CategoryType } from '@/core/category.ts';
import { TransactionType } from '@/core/transaction.ts';
import { getAccountTone, getCategoryTone, getItemBadgeClass, getTransactionTone } from '@/lib/tone.ts';

describe('badge tones', () => {
    test('earning and spending categories are primary', () => {
        expect(getCategoryTone(CategoryType.Income)).toBe('primary');
        expect(getCategoryTone(CategoryType.Expense)).toBe('primary');
    });

    test('transfer categories and accounts are slate', () => {
        expect(getCategoryTone(CategoryType.Transfer)).toBe('slate');
        expect(getAccountTone()).toBe('slate');
    });

    test('an entry follows its category, or its own type without one', () => {
        expect(getTransactionTone(CategoryType.Transfer, TransactionType.Expense)).toBe('slate');
        expect(getTransactionTone(undefined, TransactionType.Transfer)).toBe('slate');
        expect(getTransactionTone(undefined, TransactionType.Expense)).toBe('primary');
        expect(getTransactionTone(undefined, TransactionType.ModifyBalance)).toBe('primary');
    });

    test('selection lists badge categories and accounts by type, and nothing else', () => {
        expect(getItemBadgeClass('category', { type: CategoryType.Expense })).toBe('ebk-tone-badge ebk-tone-badge--xs ebk-tone--primary');
        expect(getItemBadgeClass('category', { type: CategoryType.Transfer })).toBe('ebk-tone-badge ebk-tone-badge--xs ebk-tone--slate');
        expect(getItemBadgeClass('account', {})).toBe('ebk-tone-badge ebk-tone-badge--xs ebk-tone--slate');
        expect(getItemBadgeClass(undefined, {})).toBe('');
    });
});
