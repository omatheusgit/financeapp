import { describe, expect, it, vi } from 'vitest';

import { CategoryType } from '@/core/category.ts';
import { TransactionCategory, type TransactionCategoryInfoResponse } from '@/models/transaction_category.ts';
import { quickCreatePrimaryCategory, quickCreateSubCategory } from '@/lib/quick_category.ts';

function makeSave() {
    let n = 100;
    return vi.fn(async ({ category }: { category: TransactionCategory }) => {
        const saved = TransactionCategory.of({
            id: String(++n), name: category.name, parentId: category.parentId, type: category.type,
            icon: category.icon, iconType: category.iconType, color: category.color, comment: '',
            displayOrder: 1, hidden: false
        } as TransactionCategoryInfoResponse);
        return saved;
    });
}

function primary(id: string, name: string, subs: [string, string][]): TransactionCategory {
    return TransactionCategory.of({
        id, name, parentId: '0', type: CategoryType.Expense, icon: '1', iconType: 1, color: '000000', comment: '',
        displayOrder: 1, hidden: false,
        subCategories: subs.map(([sid, sname]) => ({ id: sid, name: sname, parentId: id, type: CategoryType.Expense, icon: '1', iconType: 1, color: '000000', comment: '', displayOrder: 1, hidden: false }))
    } as TransactionCategoryInfoResponse);
}

describe('quick category helpers', () => {
    it('creates a primary with a default subcategory and returns the sub id', async () => {
        const save = makeSave();
        const id = await quickCreatePrimaryCategory(save, CategoryType.Expense, [], 'Pets');
        expect(save).toHaveBeenCalledTimes(2);
        expect(id).toBe('102');
    });

    it('reuses an existing primary and its first subcategory', async () => {
        const save = makeSave();
        const id = await quickCreatePrimaryCategory(save, CategoryType.Expense, [primary('1', 'Alimentação', [['11', 'Mercado']])], ' alimentacao ');
        expect(save).not.toHaveBeenCalled();
        expect(id).toBe('11');
    });

    it('creates a subcategory unless the name already exists in the parent', async () => {
        const save = makeSave();
        const parent = primary('1', 'Alimentação', [['11', 'Mercado']]);
        expect(await quickCreateSubCategory(save, CategoryType.Expense, parent, 'mercado')).toBe('11');
        expect(save).not.toHaveBeenCalled();
        expect(await quickCreateSubCategory(save, CategoryType.Expense, parent, 'Padaria')).toBe('101');
        expect(save).toHaveBeenCalledTimes(1);
    });

    it('never gives a typed category the generic food icon', async () => {
        const save = makeSave();
        await quickCreatePrimaryCategory(save, CategoryType.Expense, [], 'Xyzzy');
        const first = save.mock.calls[0]![0].category;
        const second = save.mock.calls[1]![0].category;
        expect(first.icon).toBe('561');
        expect(first.color).not.toBe('000000');
        expect(second.icon).toBe(first.icon);
    });

    it('uses the preset icon when the typed name matches a preset', async () => {
        const save = makeSave();
        await quickCreateSubCategory(save, CategoryType.Expense, primary('1', 'Alimentação', []), 'Padaria e café');
        expect(save.mock.calls[0]![0].category.icon).toBe('31');
    });
});
