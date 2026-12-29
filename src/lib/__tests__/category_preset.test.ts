import { describe, expect, it } from 'vitest';

import { CategoryType } from '@/core/category.ts';
import { planMissingCategories } from '@/lib/category_preset.ts';

function request(name: string, subNames: string[]) {
    const base = { type: CategoryType.Expense, icon: '1', iconType: 0, color: '000000' };

    return { ...base, name, subCategories: subNames.map(sub => ({ ...base, name: sub, parentId: '0', comment: '', clientSessionId: '' })) };
}

const preset = [request('Alimentação', ['Mercado', 'Delivery']), request('Moradia', ['Aluguel'])];

describe('planMissingCategories', () => {
    it('creates everything for an empty account', () => {
        expect(planMissingCategories(preset, {})).toEqual({ categories: preset, subCategories: [] });
    });

    it('adds only what is missing, ignoring case, accents and where a subcategory sits', () => {
        const plan = planMissingCategories(preset, {
            [CategoryType.Expense]: [
                { id: '1', name: 'alimentacao', subCategories: [] },
                { id: '2', name: 'Despesas', subCategories: [{ id: '21', name: 'MERCADO' }, { id: '22', name: 'Aluguel' }] }
            ]
        });

        expect(plan.categories).toEqual([]);
        expect(plan.subCategories.map(sub => [sub.name, sub.parentId])).toEqual([['Delivery', '1']]);
    });

    it('leaves a hidden primary category alone', () => {
        const plan = planMissingCategories(preset, { [CategoryType.Expense]: [{ id: '1', name: 'Moradia', hidden: true }] });

        expect(plan.categories.map(category => category.name)).toEqual(['Alimentação']);
        expect(plan.subCategories).toEqual([]);
    });
});
