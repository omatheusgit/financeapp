import { type PresetCategory, CategoryType } from '@/core/category.ts';
import {
    FINANCEAPP_PRESET_CATEGORIES_LANGUAGE_TAG,
    FINANCEAPP_EXPENSE_CATEGORIES,
    FINANCEAPP_INCOME_CATEGORIES
} from '@/consts/finance_category.ts';

// Returns the financeapp preset for the given category type when the locale
// uses it, or null when the upstream (translated) preset applies. Transfer
// categories always use the upstream preset.
export function getFinanceAppPresetCategories(categoryType: CategoryType, locale: string): PresetCategory[] | null {
    if (locale !== FINANCEAPP_PRESET_CATEGORIES_LANGUAGE_TAG) {
        return null;
    }

    if (categoryType === CategoryType.Expense) {
        return FINANCEAPP_EXPENSE_CATEGORIES;
    } else if (categoryType === CategoryType.Income) {
        return FINANCEAPP_INCOME_CATEGORIES;
    }

    return null;
}

// Quick category creation while picking a category (financeapp). The user types a
// name in the category picker and creates it right there; nothing existing is changed.

export const QUICK_DEFAULT_SUBCATEGORY_NAME = 'Geral';

export interface QuickCategoryNode {
    readonly id: string;
    readonly name: string;
    readonly hidden?: boolean;
    readonly subCategories?: readonly QuickCategoryNode[];
}

function normalizeCategoryName(name: string): string {
    return name.normalize('NFD').replace(/[\u0300-\u036f]/g, '').trim().toLowerCase();
}

// Finds an existing category by name, ignoring case and accents, so that quick
// creation never makes a duplicate. Hidden categories are ignored: they cannot be picked,
// so a visible one is created instead (nothing hidden is changed). Pass `parent` to search its subcategories.
export function findCategoryByName<T extends QuickCategoryNode>(categories: readonly T[] | undefined, name: string, parent?: QuickCategoryNode): QuickCategoryNode | undefined {
    const wanted = normalizeCategoryName(name);

    if (!wanted) {
        return undefined;
    }

    const list: readonly QuickCategoryNode[] = (parent ? parent.subCategories : categories) ?? [];
    return list.find(item => !item.hidden && normalizeCategoryName(item.name) === wanted);
}
