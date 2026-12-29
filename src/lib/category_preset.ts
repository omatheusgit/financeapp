// What "Add default categories" still has to create (ADR-0033). Names are compared ignoring case
// and accents, inside the same type, so nothing is created twice and nothing existing changes.

import type {
    TransactionCategoryCreateRequest,
    TransactionCategoryCreateWithSubCategories
} from '@/models/transaction_category.ts';

export interface ExistingCategory {
    readonly id: string;
    readonly name: string;
    readonly hidden?: boolean;
    readonly subCategories?: readonly ExistingCategory[];
}

export interface MissingCategories {
    // Primary categories the user lacks, with the subcategories they lack.
    readonly categories: TransactionCategoryCreateWithSubCategories[];
    // Subcategories to add under a primary category the user already has.
    readonly subCategories: TransactionCategoryCreateRequest[];
}

function normalize(name: string): string {
    return name.normalize('NFD').replace(/[\u0300-\u036f]/g, '').trim().toLowerCase();
}

export function planMissingCategories(preset: readonly TransactionCategoryCreateWithSubCategories[], existing: Readonly<Record<number, readonly ExistingCategory[]>>): MissingCategories {
    const categories: TransactionCategoryCreateWithSubCategories[] = [];
    const subCategories: TransactionCategoryCreateRequest[] = [];

    for (const category of preset) {
        const primaries = existing[category.type] ?? [];
        const primary = primaries.find(item => normalize(item.name) === normalize(category.name));
        const taken = new Set(primaries.flatMap(item => (item.subCategories ?? []).map(sub => normalize(sub.name))));
        const missing = category.subCategories.filter(sub => !taken.has(normalize(sub.name)));

        if (!missing.length || primary?.hidden) {
            continue;
        }

        if (primary) {
            subCategories.push(...missing.map(sub => ({ ...sub, parentId: primary.id })));
        } else {
            categories.push({ ...category, subCategories: missing });
        }
    }

    return { categories, subCategories };
}
