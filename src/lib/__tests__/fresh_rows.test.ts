import { describe, expect, test } from 'vitest';

import { getFreshRowIds } from '../fresh_rows.ts';

describe('getFreshRowIds', () => {
    test('a new entry at the top or in the middle is fresh', () => {
        expect(getFreshRowIds(new Set(['2', '1']), ['3', '2', '1'])).toEqual(['3']);
        expect(getFreshRowIds(new Set(['3', '1']), ['3', '2', '1'])).toEqual(['2']);
    });

    test('the older row that fills the place of a removed one is not', () => {
        expect(getFreshRowIds(new Set(['3', '2']), ['3', '1'])).toEqual([]);
    });

    test('the first entry of an empty list is fresh', () => {
        expect(getFreshRowIds(new Set(), ['1'])).toEqual(['1']);
    });
});
