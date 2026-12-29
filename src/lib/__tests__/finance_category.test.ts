import { describe, expect, it } from 'vitest';

import { type PresetCategory, CategoryType } from '@/core/category.ts';
import { ALL_CATEGORY_ICONS } from '@/consts/icon.ts';
import { ALL_CATEGORY_COLORS } from '@/consts/color.ts';
import { DEFAULT_EXPENSE_CATEGORIES, DEFAULT_INCOME_CATEGORIES } from '@/consts/category.ts';
import { FINANCEAPP_EXPENSE_CATEGORIES, FINANCEAPP_INCOME_CATEGORIES, FINANCEAPP_TRANSFER_CATEGORIES } from '@/consts/finance_category.ts';
import { findCategoryByName, getFinanceAppPresetCategories } from '@/lib/finance_category.ts';

// Greens and green-like tones from ALL_CATEGORY_COLORS (green, teal, lime).
const GREEN_COLORS = ['4cd964', '009688', 'cddc39'];

const presets: [string, PresetCategory[]][] = [
    ['expense', FINANCEAPP_EXPENSE_CATEGORIES],
    ['income', FINANCEAPP_INCOME_CATEGORIES],
    ['transfer', FINANCEAPP_TRANSFER_CATEGORIES]
];

function allColors(categories: PresetCategory[]): string[] {
    return categories.flatMap(c => [c.color, ...c.subCategories.map(s => s.color)]);
}

describe.each(presets)('financeapp %s preset', (_, categories) => {
    it('has unique primary category names', () => {
        const names = categories.map(c => c.name);
        expect(new Set(names).size).toBe(names.length);
    });

    it('has unique subcategory names inside each primary category', () => {
        for (const category of categories) {
            const names = category.subCategories.map(s => s.name);
            expect(new Set(names).size, category.name).toBe(names.length);
        }
    });

    it('gives every primary category at least one subcategory', () => {
        for (const category of categories) {
            expect(category.subCategories.length, category.name).toBeGreaterThan(0);
        }
    });

    it('uses only existing category icons', () => {
        for (const category of categories) {
            expect(ALL_CATEGORY_ICONS[category.categoryIconId], category.name).toBeDefined();

            for (const sub of category.subCategories) {
                expect(ALL_CATEGORY_ICONS[sub.categoryIconId], sub.name).toBeDefined();
            }
        }
    });

    it('uses only existing category colors', () => {
        for (const color of allColors(categories)) {
            expect(ALL_CATEGORY_COLORS).toContain(color);
        }
    });
});

describe('financeapp expense preset colors', () => {
    it('never uses a green color', () => {
        for (const color of allColors(FINANCEAPP_EXPENSE_CATEGORIES)) {
            expect(GREEN_COLORS).not.toContain(color);
        }
    });
});

describe('financeapp expense preset content', () => {
    const find = (name: string) => FINANCEAPP_EXPENSE_CATEGORIES.find(c => c.name === name);

    it('keeps a compact list of primary categories with 2 to 5 subcategories each', () => {
        expect(FINANCEAPP_EXPENSE_CATEGORIES.length).toBeLessThanOrEqual(15);

        for (const category of FINANCEAPP_EXPENSE_CATEGORIES) {
            expect(category.subCategories.length, category.name).toBeGreaterThanOrEqual(2);
            // Business costs and health (with the health plan) are longer (ADR-0033).
            expect(category.subCategories.length, category.name).toBeLessThanOrEqual(category.name === 'Empresa' ? 7 : category.name === 'Saúde e beleza' ? 6 : 5);
        }
    });

    it('does not repeat the primary name as its only subcategory', () => {
        for (const category of FINANCEAPP_EXPENSE_CATEGORIES) {
            expect(category.subCategories.map(s => s.name), category.name).not.toEqual([category.name]);
        }
    });

    it('offers home appliances and furniture under Compras', () => {
        const names = find('Compras')?.subCategories.map(s => s.name) ?? [];
        expect(names).toContain('Eletrodomésticos');
        expect(names).toContain('Eletrônicos');
        expect(names).toContain('Móveis e decoração');
    });

    it('keeps business taxes apart from the other business costs', () => {
        const names = (primary: string) => find(primary)?.subCategories.map(s => s.name) ?? [];
        expect(names('Impostos da empresa')).toEqual(['DAS (MEI/Simples)', 'INSS e FGTS', 'Outros impostos', 'Taxas e licenças']);
        expect(names('Empresa')).toEqual(expect.arrayContaining(['Contador', 'Fornecedores', 'Ferramentas e sistemas']));
    });
});

describe('getFinanceAppPresetCategories', () => {
    const cases: { locale: string; type: CategoryType; expected: PresetCategory[] | null }[] = [
        { locale: 'pt-BR', type: CategoryType.Expense, expected: FINANCEAPP_EXPENSE_CATEGORIES },
        { locale: 'pt-BR', type: CategoryType.Income, expected: FINANCEAPP_INCOME_CATEGORIES },
        { locale: 'pt-BR', type: CategoryType.Transfer, expected: FINANCEAPP_TRANSFER_CATEGORIES },
        { locale: 'en', type: CategoryType.Expense, expected: null },
        { locale: 'pt', type: CategoryType.Income, expected: null }
    ];

    it.each(cases)('returns the right preset for $locale / type $type', ({ locale, type, expected }) => {
        expect(getFinanceAppPresetCategories(type, locale)).toBe(expected);
    });

    it('leaves the upstream presets untouched', () => {
        expect(DEFAULT_EXPENSE_CATEGORIES[0]?.name).toBe('Food & Drink');
        expect(DEFAULT_INCOME_CATEGORIES.length).toBeGreaterThan(0);
    });
});

describe('quick category creation', () => {
    const tree = [
        { id: '1', name: 'Alimentação', subCategories: [{ id: '11', name: 'Mercado' }] },
        { id: '2', name: 'Transporte', subCategories: [] }
    ];

    it('finds primaries ignoring case and accents', () => {
        expect(findCategoryByName(tree, 'alimentacao')?.id).toBe('1');
        expect(findCategoryByName(tree, '  TRANSPORTE ')?.id).toBe('2');
        expect(findCategoryByName(tree, 'Pets')).toBeUndefined();
        expect(findCategoryByName(tree, '   ')).toBeUndefined();
    });

    it('finds subcategories only inside the given parent', () => {
        expect(findCategoryByName(tree, 'mercado', tree[0])?.id).toBe('11');
        expect(findCategoryByName(tree, 'mercado', tree[1])).toBeUndefined();
    });

    it('ignores hidden categories so a visible one can be created', () => {
        const withHidden = [{ id: '3', name: 'Pets', hidden: true, subCategories: [{ id: '31', name: 'Padaria', hidden: true }] }];
        expect(findCategoryByName(withHidden, 'pets')).toBeUndefined();
        expect(findCategoryByName(withHidden, 'padaria', withHidden[0])).toBeUndefined();
    });
});
