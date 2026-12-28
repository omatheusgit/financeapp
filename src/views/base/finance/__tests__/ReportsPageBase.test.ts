import { afterEach, beforeEach, describe, expect, test, vi } from 'vitest';

// Fictitious data only.
const getTransactionStatistics = vi.fn<(request: { startTime: number, endTime: number }) => Promise<unknown>>(() => Promise.resolve({ data: { success: true, result: { items: [] } } }));

vi.mock('@/lib/services.ts', () => ({ default: { getTransactionStatistics } }));
vi.mock('@/locales/helpers.ts', () => ({ useI18n: () => ({ tt: (key: string) => key, getAllWeekDays: () => [], formatDateTimeToGregorianLikeLongYearMonth: () => '' }) }));
vi.mock('@/stores/setting.ts', () => ({ useSettingsStore: () => ({ appSettings: {} }) }));
vi.mock('@/stores/user.ts', () => ({ useUserStore: () => ({ currentUserDefaultCurrency: 'BRL' }) }));
vi.mock('@/stores/exchangeRates.ts', () => ({ useExchangeRatesStore: () => ({}) }));
vi.mock('@/stores/account.ts', () => ({ useAccountsStore: () => ({ allAccountsMap: {}, loadAllAccounts: () => Promise.resolve() }) }));
vi.mock('@/stores/transactionCategory.ts', () => ({ useTransactionCategoriesStore: () => ({ allTransactionCategoriesMap: {}, loadAllCategories: () => Promise.resolve() }) }));

vi.mock('@/stores/financeCompany.ts', () => ({ useFinanceCompanyStore: () => ({ accountIds: [], isCompanyAccount: () => false, getPersonalListQuery: () => '', loadCompanyAccounts: () => Promise.resolve([]) }) }));

const { useReportsPageBase, getDateUnixTimeRange } = await import('@/views/base/finance/ReportsPageBase.ts');

describe('period of "Onde foi o dinheiro"', () => {
    beforeEach(() => {
        vi.useFakeTimers({ toFake: ['Date'] });
        vi.setSystemTime(new Date('2026-12-17T12:00:00'));
        getTransactionStatistics.mockClear();
    });

    afterEach(() => {
        vi.useRealTimers();
    });

    // changing the month reloads the flow; the first request is the chosen month
    async function requestedEnd(month: string): Promise<number> {
        const page = useReportsPageBase(() => false);
        page.flowMonth.value = '2026-10';
        await new Promise(resolve => setTimeout(resolve));
        getTransactionStatistics.mockClear();
        page.flowMonth.value = month;
        await new Promise(resolve => setTimeout(resolve));
        return getTransactionStatistics.mock.calls[0]![0].endTime;
    }

    test('a running month stops at today, as "Mês a mês" does', async () => {
        expect(await requestedEnd('2026-12')).toBe(getDateUnixTimeRange('2026-12-17')!.maxTime);
    });

    test('a past month is complete', async () => {
        expect(await requestedEnd('2026-11')).toBe(getDateUnixTimeRange('2026-11-30')!.maxTime);
    });
});
