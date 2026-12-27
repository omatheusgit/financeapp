import { describe, expect, it } from 'vitest';

import { takeFirstCelebrationOfDay } from '../celebration_day.ts';

function memoryStorage(): Pick<Storage, 'getItem' | 'setItem'> {
    const values = new Map<string, string>();
    return { getItem: key => values.get(key) ?? null, setItem: (key, value) => { values.set(key, value); } };
}

describe('takeFirstCelebrationOfDay', () => {
    it('is true once per day for each kind', () => {
        const storage = memoryStorage();
        const morning = new Date(2026, 11, 27, 8);

        expect(takeFirstCelebrationOfDay('expense', storage, morning)).toBe(true);
        expect(takeFirstCelebrationOfDay('expense', storage, new Date(2026, 11, 27, 23))).toBe(false);
        expect(takeFirstCelebrationOfDay('bill', storage, morning)).toBe(true);
        expect(takeFirstCelebrationOfDay('expense', storage, new Date(2026, 11, 28, 0))).toBe(true);
    });

    it('is false when the storage is blocked', () => {
        const blocked = { getItem: (): string | null => { throw new Error('blocked'); }, setItem: (): void => {} };

        expect(takeFirstCelebrationOfDay('bill', blocked)).toBe(false);
    });
});
