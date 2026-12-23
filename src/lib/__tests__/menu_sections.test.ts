import { describe, expect, test } from 'vitest';

import { BILLS_SECTION, MENU_SECTIONS, findMenuSection } from '@/lib/menu_sections.ts';

describe('findMenuSection', () => {
    test('finds the section of any of its screens', () => {
        expect(findMenuSection('/finance/installments')).toBe(BILLS_SECTION);
        expect(findMenuSection('/')).toBeUndefined();
    });

    test('no screen belongs to two sections', () => {
        const paths = MENU_SECTIONS.flatMap(section => section.tabs.map(tab => tab.path));

        expect(new Set(paths).size).toBe(paths.length);
    });
});
