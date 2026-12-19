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
