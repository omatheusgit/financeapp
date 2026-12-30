import { afterEach, beforeEach, describe, expect, test, vi } from 'vitest';

// Fictitious data only.
const getTransactionStatistics = vi.fn<(request: { startTime: number, endTime: number }) => Promise<unknown>>(() => Promise.resolve({ data: { success: true, result: { items: [] } } }));

const getLoanSummary = vi.fn(() => Promise.resolve({ data: { success: true, result: { totalRemaining: 39000, currency: 'BRL' } } }));
const getTransactionDailyAmounts = vi.fn<(request: { excludeThirdParty?: boolean }) => Promise<unknown>>(() => Promise.resolve({ data: { success: true, result: [] } }));
const getCashBasis = vi.fn(() => Promise.resolve({ data: { success: true, result: { months: [], unconfiguredCards: 0 } } }));
const companyAccountIds: string[] = [];

vi.mock('@/lib/services.ts', () => ({ default: { getTransactionStatistics, getLoanSummary, getTransactionDailyAmounts, getCashBasis } }));
vi.mock('@/locales/helpers.ts', () => ({ useI18n: () => ({ tt: (key: string) => key, getAllWeekDays: () => [], formatDateTimeToGregorianLikeLongYearMonth: () => '' }) }));
vi.mock('@/stores/setting.ts', () => ({ useSettingsStore: () => ({ appSettings: {} }) }));
vi.mock('@/stores/user.ts', () => ({ useUserStore: () => ({ currentUserDefaultCurrency: 'BRL' }) }));
vi.mock('@/stores/exchangeRates.ts', () => ({ useExchangeRatesStore: () => ({}) }));
vi.mock('@/stores/account.ts', () => ({ useAccountsStore: () => ({ allAccountsMap: {}, loadAllAccounts: () => Promise.resolve() }) }));
vi.mock('@/stores/transactionCategory.ts', () => ({ useTransactionCategoriesStore: () => ({ allTransactionCategoriesMap: {}, loadAllCategories: () => Promise.resolve() }) }));

vi.mock('@/stores/financeCompany.ts', () => ({ useFinanceCompanyStore: () => ({ accountIds: companyAccountIds, isCompanyAccount: () => false, getPersonalListQuery: () => '', loadCompanyAccounts: () => Promise.resolve([]) }) }));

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

describe('money lent in Reports (ADR-0037)', () => {
    beforeEach(() => {
        getTransactionStatistics.mockClear();
        getTransactionDailyAmounts.mockClear();
        companyAccountIds.length = 0;
    });

    test('the totals are asked without third-party entries', async () => {
        const page = useReportsPageBase(() => false);
        await page.loadData();
        await new Promise(resolve => setTimeout(resolve));

        expect(getTransactionDailyAmounts.mock.calls[0]![0].excludeThirdParty).toBe(true);
        expect(getTransactionStatistics.mock.calls.length).toBeGreaterThan(0);
        expect(getTransactionStatistics.mock.calls.every(call => (call[0] as { excludeThirdParty?: boolean }).excludeThirdParty)).toBe(true);
    });

    test('what is owed shows in the personal and joint scopes, not in the company one', async () => {
        companyAccountIds.push('1');
        const page = useReportsPageBase(() => false);
        await page.loadData();
        expect(page.owedToShow.value).toEqual({ cents: 39000, currency: 'BRL' });

        await page.setScope('all');
        expect(page.owedToShow.value).not.toBeNull();
        await page.setScope('company');
        expect(page.owedToShow.value).toBeNull();
    });

    test('nothing owed or a failed load shows no line and keeps the reports', async () => {
        const page = useReportsPageBase(() => false);
        getLoanSummary.mockResolvedValueOnce({ data: { success: true, result: { totalRemaining: 0, currency: 'BRL' } } });
        await page.loadData();
        expect(page.owedToShow.value).toBeNull();

        getLoanSummary.mockRejectedValueOnce(new Error('offline'));
        await page.loadData();
        expect(page.owedToShow.value).toBeNull();
        expect(page.loading.value).toBe(false);
    });
});
