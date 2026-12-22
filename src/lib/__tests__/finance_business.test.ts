import { describe, expect, it } from 'vitest';

import { CategoryType } from '@/core/category.ts';
import { type BusinessCategory, getBusinessKind, summarizeBusiness } from '@/lib/finance_business.ts';

const expense = (name: string, primaryName: string): BusinessCategory => ({ type: CategoryType.Expense, name, primaryName });
const income = (name: string, primaryName: string): BusinessCategory => ({ type: CategoryType.Income, name, primaryName });

describe('getBusinessKind', () => {
    const cases: { category: BusinessCategory; expected: string | null }[] = [
        { category: income('Faturamento', 'Empresa'), expected: 'revenue' },
        { category: income('Receita da empresa', 'Outras entradas'), expected: 'revenue' },
        { category: income('Pró-labore', 'Pró-labore'), expected: 'proLabore' },
        { category: income('Salário', 'Salário'), expected: null },
        { category: expense('DAS (MEI/Simples)', 'Empresa'), expected: 'das' },
        { category: expense('DAS', 'Impostos e taxas'), expected: 'das' },
        { category: expense('Fornecedores', 'EMPRESA '), expected: 'otherExpense' },
        { category: expense('Mercado', 'Alimentação'), expected: null },
        { category: expense('Dasa exames', 'Saúde'), expected: null },
        { category: { type: CategoryType.Transfer, name: 'Empresa', primaryName: 'Empresa' }, expected: null }
    ];

    it.each(cases)('$category.primaryName / $category.name -> $expected', ({ category, expected }) => {
        expect(getBusinessKind(category)).toBe(expected);
    });
});

describe('summarizeBusiness', () => {
    const categories: Record<string, BusinessCategory> = {
        'rev': income('Faturamento', 'Empresa'),
        'das': expense('DAS (MEI/Simples)', 'Empresa'),
        'sup': expense('Fornecedores', 'Empresa'),
        'pro': income('Pró-labore', 'Pró-labore'),
        'food': expense('Mercado', 'Alimentação')
    };
    const lookup = {
        getCategory: (id: string) => categories[id] ?? null,
        getAccountCurrency: (id: string) => id === 'usd' ? 'USD' : 'BRL'
    };
    const item = (categoryId: string, amount: string, accountId: string = 'brl') => ({ categoryId, accountId, amount });

    it('separates business from personal entries', () => {
        const summary = summarizeBusiness([
            item('rev', '500000'), item('rev', '100', 'usd'), item('das', '7600'),
            item('sup', '40000'), item('pro', '162100'), item('food', '99999')
        ], lookup, 'BRL', amount => amount.add(amount));

        expect(summary).toEqual({ revenue: 500200, das: 7600, otherExpense: 40000, proLabore: 162100, result: 452600 });
    });

    it('is all zero without business entries', () => {
        expect(summarizeBusiness([ item('food', '100') ], lookup, 'BRL', () => null))
            .toEqual({ revenue: 0, das: 0, otherExpense: 0, proLabore: 0, result: 0 });
    });
});
