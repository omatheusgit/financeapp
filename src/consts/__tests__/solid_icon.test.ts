import { describe, expect, it } from 'vitest';

import { ALL_ACCOUNT_ICONS, ALL_CATEGORY_ICONS } from '@/consts/icon.ts';
import {
    DEFAULT_SOLID_ACCOUNT_ICON_PATH,
    DEFAULT_SOLID_CATEGORY_ICON_PATH,
    SOLID_ACCOUNT_ICON_PATHS,
    SOLID_CATEGORY_ICON_PATHS
} from '@/consts/solid_icon.ts';
import { FINANCEAPP_EXPENSE_CATEGORIES, FINANCEAPP_INCOME_CATEGORIES } from '@/consts/finance_category.ts';
import { ALL_ACCOUNT_COLORS, ALL_CATEGORY_COLORS, AUTO_ACCOUNT_COLORS, DEFAULT_CHART_COLORS } from '@/consts/color.ts';
import { PresetAmountColor } from '@/core/color.ts';

const PURPLE_HEXES = ['673ab7', '9c27b0', '6d4aff', '713670', '7c3aed', '8b5cf6'];

describe('solid icons', () => {
    it('covers every non-brand financeapp preset category icon with a filled SVG path', () => {
        for (const group of [...FINANCEAPP_EXPENSE_CATEGORIES, ...FINANCEAPP_INCOME_CATEGORIES]) {
            expect(SOLID_CATEGORY_ICON_PATHS[group.categoryIconId], group.name).toBeTruthy();

            for (const sub of group.subCategories) {
                expect(SOLID_CATEGORY_ICON_PATHS[sub.categoryIconId], sub.name).toBeTruthy();
            }
        }
    });

    it('references only valid account and category icon ids', () => {
        for (const id of Object.keys(SOLID_ACCOUNT_ICON_PATHS)) {
            expect(ALL_ACCOUNT_ICONS[id], `account ${id}`).toBeDefined();
        }

        for (const id of Object.keys(SOLID_CATEGORY_ICON_PATHS)) {
            expect(ALL_CATEGORY_ICONS[id], `category ${id}`).toBeDefined();
        }
    });

    it('never uses the food icon as the fallback category icon', () => {
        expect(DEFAULT_SOLID_CATEGORY_ICON_PATH).toBeTruthy();
        expect(DEFAULT_SOLID_CATEGORY_ICON_PATH).not.toBe(SOLID_CATEGORY_ICON_PATHS['1']);
        expect(SOLID_CATEGORY_ICON_PATHS['561']).toBeTruthy();
        expect(SOLID_CATEGORY_ICON_PATHS['561']).not.toBe(SOLID_CATEGORY_ICON_PATHS['1']);
        expect(DEFAULT_SOLID_ACCOUNT_ICON_PATH).toBeTruthy();
    });
});

describe('50/30/20 harmonic palette and semantic colors', () => {
    it('contains no purple in system color palettes or chart colors', () => {
        const all = [
            ...ALL_ACCOUNT_COLORS,
            ...ALL_CATEGORY_COLORS,
            ...AUTO_ACCOUNT_COLORS,
            ...DEFAULT_CHART_COLORS
        ].map(c => c.toLowerCase());

        for (const purple of PURPLE_HEXES) {
            expect(all).not.toContain(purple);
        }
    });

    it('keeps expense red and income green by default in both light and dark themes', () => {
        expect(PresetAmountColor.DefaultExpenseColor).toBe(PresetAmountColor.Red);
        expect(PresetAmountColor.DefaultIncomeColor).toBe(PresetAmountColor.Green);
        expect(PresetAmountColor.Red.lightThemeColor).toBe('#c62a2f');
        expect(PresetAmountColor.Red.darkThemeColor).toBe('#ff6369');
        expect(PresetAmountColor.Green.lightThemeColor).toBe('#047857');
        expect(PresetAmountColor.Green.darkThemeColor).toBe('#2fc18f');
    });
});
