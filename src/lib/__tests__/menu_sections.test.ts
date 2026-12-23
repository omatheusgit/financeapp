import { describe, expect, test } from 'vitest';

import { BILLS_SECTION, MENU_SECTIONS, TRANSACTIONS_SECTION, findMenuSection, isActiveTab } from '@/lib/menu_sections.ts';

describe('findMenuSection', () => {
    test('finds the section of any of its screens', () => {
        expect(findMenuSection('/finance/installments')).toBe(BILLS_SECTION);
        expect(findMenuSection('/')).toBeUndefined();
    });

    test('no screen belongs to two sections', () => {
        const paths = MENU_SECTIONS.flatMap(section => section.tabs.map(tab => `${tab.path} ${tab.pageType ?? ''}`));

        expect(new Set(paths).size).toBe(paths.length);
    });
});

describe('isActiveTab', () => {
    test('tells the views of the movements screen apart', () => {
        const active = (pageType?: string) => TRANSACTIONS_SECTION.tabs.filter(tab => isActiveTab(tab, '/transaction/list', pageType)).map(tab => tab.title);

        expect(active()).toEqual(['List']);
        expect(active('1')).toEqual(['Calendar']);
        expect(active('2')).toEqual(['Receipts']);
    });
});
