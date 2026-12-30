import { beforeEach, describe, expect, it, vi } from 'vitest';
import { createPinia, setActivePinia } from 'pinia';

import { useOverviewStore } from '@/stores/overview.ts';
import { useFinanceMonthStore } from '@/stores/financeMonth.ts';

import { DateRange } from '@/core/datetime.ts';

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

const answer = () => Promise.resolve({ data: { success: true, result: [] } } as never);

describe('money lent stays out of the home totals (ADR-0037)', () => {
    beforeEach(() => {
        setActivePinia(createPinia());
        vi.restoreAllMocks();
    });

    it('asks every total of the home screen without third-party entries', async () => {
        const amounts = vi.spyOn(services, 'getTransactionAmounts').mockImplementation(answer);
        const daily = vi.spyOn(services, 'getTransactionDailyAmounts').mockImplementation(answer);
        const statistics = vi.spyOn(services, 'getTransactionStatistics').mockImplementation(answer);
        const overview = useOverviewStore();

        await overview.loadTransactionOverview({ force: false });
        await overview.loadTransactionDailyAmounts({ force: false, months: 1 });
        await overview.loadTransactionCategoryStatistics({ force: false, dateType: DateRange.ThisMonth.type });
        await useFinanceMonthStore().loadMonth();

        expect(amounts.mock.calls[0]?.[5]).toBe(true);
        expect(daily.mock.calls.map(call => call[0].excludeThirdParty)).toEqual([ true, true, true ]);
        expect(statistics.mock.calls[0]?.[0].excludeThirdParty).toBe(true);
    });
});
