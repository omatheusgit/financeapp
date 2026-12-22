import { type CategoryType } from '@/core/category.ts';
import { TransactionCategory } from '@/models/transaction_category.ts';
import { generateRandomUUID } from '@/lib/misc.ts';
import { QUICK_DEFAULT_SUBCATEGORY_NAME, findCategoryByName, suggestQuickCategoryStyle } from '@/lib/finance_category.ts';

type SaveCategory = (req: { category: TransactionCategory, isEdit: boolean, clientSessionId: string }) => Promise<TransactionCategory>;

async function create(save: SaveCategory, type: CategoryType, name: string, parent?: TransactionCategory): Promise<TransactionCategory> {
    const category = TransactionCategory.createNewCategory(type, parent?.id);
    const style = suggestQuickCategoryStyle(type, name, parent);
    category.name = name;
    category.icon = style.icon;
    category.color = style.color;
    return save({ category, isEdit: false, clientSessionId: generateRandomUUID() });
}

// Creates a subcategory under `parent` (or returns the existing one with that name)
// and returns the subcategory id to select.
export async function quickCreateSubCategory(save: SaveCategory, type: CategoryType, parent: TransactionCategory, rawName: string): Promise<string> {
    const name = rawName.trim();
    const existing = findCategoryByName(undefined, name, parent);

    if (existing) {
        return existing.id;
    }

    return (await create(save, type, name, parent)).id;
}

// Creates a primary category with a default subcategory (transactions are always
// stored in a subcategory) and returns the subcategory id to select. When a primary
// with the same name exists, its first subcategory (or a new default one) is used.
export async function quickCreatePrimaryCategory(save: SaveCategory, type: CategoryType, all: TransactionCategory[], rawName: string): Promise<string> {
    const name = rawName.trim();
    const existing = findCategoryByName(all, name) as TransactionCategory | undefined;
    const primary = existing ?? await create(save, type, name);
    const firstSub = primary.subCategories?.find(sub => !sub.hidden);

    if (firstSub) {
        return firstSub.id;
    }

    return (await create(save, type, QUICK_DEFAULT_SUBCATEGORY_NAME, primary)).id;
}
