import { beforeEach, describe, expect, it, vi } from 'vitest';
import { createPinia, setActivePinia } from 'pinia';

import { useRootStore } from '@/stores/index.ts';
import { useFinanceLimitStatusStore } from '@/stores/financeLimitStatus.ts';

import services from '@/lib/services.ts';

// The stores read window.location and localStorage when they are loaded and the test environment is node
vi.hoisted(() => {
    const data = new Map<string, string>();
    const storage = {
        getItem: (key: string) => data.has(key) ? data.get(key) as string : null,
        setItem: (key: string, value: string) => { data.set(key, String(value)); },
        removeItem: (key: string) => { data.delete(key); },
        clear: () => { data.clear(); },
        key: (index: number) => Array.from(data.keys())[index] ?? null,
        get length() { return data.size; }
    };

    Object.assign(globalThis, {
        window: { location: { pathname: '/', origin: 'http://localhost', href: 'http://localhost/' }, localStorage: storage, sessionStorage: storage },
        localStorage: storage,
        sessionStorage: storage
    });
});

const ITEM = { limitId: '1', categoryId: '10', parentCategoryId: '0', validFromYear: 2026, validFromMonth: 12, limit: 10000, spent: 5000, remaining: 5000, percent: 50, level: 'ok' };

describe('finance limit status store', () => {
    beforeEach(() => {
        localStorage.clear();
        setActivePinia(createPinia());
        vi.restoreAllMocks();
    });

    it('loads the current month and keeps the items', async () => {
        const store = useFinanceLimitStatusStore();
        vi.spyOn(services, 'getCategoryLimitMonthStatus').mockResolvedValue({ data: { success: true, result: { items: [ITEM] } } } as never);

        await store.loadCurrentMonthStatus();

        expect(store.currentMonthItems).toEqual([ITEM]);
        expect(store.loaded).toBe(true);
        expect(store.loadFailed).toBe(false);
    });

    it('drops the old items when a reload fails', async () => {
        const store = useFinanceLimitStatusStore();
        vi.spyOn(services, 'getCategoryLimitMonthStatus')
            .mockResolvedValueOnce({ data: { success: true, result: { items: [ITEM] } } } as never)
            .mockRejectedValueOnce(new Error('offline'));

        await store.loadCurrentMonthStatus();
        await store.loadCurrentMonthStatus();

        expect(store.currentMonthItems).toEqual([]);
        expect(store.loadFailed).toBe(true);
    });

    it('is cleared with the other stores on logout', async () => {
        const store = useFinanceLimitStatusStore();
        vi.spyOn(services, 'getCategoryLimitMonthStatus').mockResolvedValue({ data: { success: true, result: { items: [ITEM] } } } as never);
        await store.loadCurrentMonthStatus();

        useRootStore().forceLogout();

        expect(store.currentMonthItems).toEqual([]);
        expect(store.loaded).toBe(false);
        expect(store.loadFailed).toBe(false);
    });
});
