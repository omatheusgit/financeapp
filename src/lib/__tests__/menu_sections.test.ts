import { describe, expect, test } from 'vitest';

import { BILLS_SECTION, GOALS_SECTION, INVESTMENTS_SECTION, MENU_SECTIONS, TRANSACTIONS_SECTION, findMenuSection, getMobileTabs, isActiveTab } from '@/lib/menu_sections.ts';
import ptBR from '@/locales/pt_BR.json';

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

describe('owner decisions', () => {
    test('"To receive back" is called Fiado (ADR-0038)', () => {
        expect(BILLS_SECTION.tabs.map(tab => tab.title)).toContain('To receive back');
        expect(ptBR['To receive back']).toBe('Fiado');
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

describe('investment views', () => {
    test('has the dividends as a view of the same screen', () => {
        const tab = INVESTMENTS_SECTION.tabs.find(item => item.title === 'Dividends')!;

        expect(findMenuSection(tab.path)).toBe(INVESTMENTS_SECTION);
        expect(isActiveTab(tab, '/finance/investments', '3')).toBe(true);
        expect(isActiveTab(tab, '/finance/investments', '1')).toBe(false);
    });
});

describe('getMobileTabs', () => {
    test('keeps the four views of the investments on the phone', () => {
        expect(getMobileTabs(INVESTMENTS_SECTION).map(tab => tab.title)).toEqual(['Summary', 'Portfolio', 'Dividends', 'Market']);
    });

    test('leaves out the screens the phone opens from the Menu only', () => {
        expect(getMobileTabs(GOALS_SECTION).map(tab => tab.title)).toEqual(['navSave']);
        expect(findMenuSection('/finance/achievements')).toBe(GOALS_SECTION);
    });
});
