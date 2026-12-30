import { ref, computed, watch } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import { useSettingsStore } from '@/stores/setting.ts';
import { useUserStore } from '@/stores/user.ts';
import { useExchangeRatesStore } from '@/stores/exchangeRates.ts';
import { useAccountsStore } from '@/stores/account.ts';
import { useTransactionCategoriesStore } from '@/stores/transactionCategory.ts';
import { useFinanceCompanyStore } from '@/stores/financeCompany.ts';

import type { BigDecimal } from '@/core/numeral.ts';
import type { TypeAndDisplayName } from '@/core/base.ts';
import { CategoryType } from '@/core/category.ts';
import type { TransactionCategory } from '@/models/transaction_category.ts';
import { KnownDateTimeFormat, DateRange } from '@/core/datetime.ts';
import { TimezoneTypeForStatistics } from '@/core/timezone.ts';
import type { TransactionDailyAmountsResponseItem } from '@/models/transaction.ts';
import type { CashBasisMonth } from '@/models/finance_cashbasis.ts';

import {
    getCurrentDateTime,
    getTodayLastUnixTime,
    parseDateTimeFromKnownDateTimeFormat
} from '@/lib/datetime.ts';
import {
    type CategoryComparisonRow,
    type CategoryLookup,
    type CategoryStatisticItem,
    type DatedTotals,
    type MonthTotals,
    type ReportScope,
    COMPANY_PAY_ID,
    toScopedItems,
    addDays,
    addMonths,
    compareCategories,
    getExpenseByPrimaryCategory,
    getDailyTotals,
    getDayTotals,
    getMonthlyTotals,
    getWeekday,
    isValidDate,
    trimLeadingEmptyMonths
} from '@/lib/finance_reports.ts';
import {
    type FlowCategoryLookup,
    type FlowClickTarget,
    type FlowEntry,
    type MonthFlow,
    FLOW_LEFT_OVER_ID,
    FLOW_UNCOVERED_ID,
    buildMonthFlow,
    compareFlowTargets,
    getComparisonEndDay,
    resolveFlowClick,
    toFlowEntries
} from '@/lib/finance_flow.ts';
import { getSpendingChange } from '@/lib/finance_report_builder.ts';
import { parseBigDecimal } from '@/lib/numeral.ts';
import { getExpenseAndIncomeAmountColor, startDownloadFile } from '@/lib/ui/common.ts';
import { buildMonthlyCsv } from '@/lib/finance/reportCsv.ts';
import {
    type BusinessCategoryLookup,
    type BusinessSummary,
    type Withdrawal,
    groupWithdrawals,
    getBusinessKind,
    summarizeBusiness
} from '@/lib/finance_business.ts';
import services from '@/lib/services.ts';
import { shiftMonthWithin } from '@/lib/category_drill.ts';
import type { CategoryDrillRequest } from '@/views/base/finance/CategoryDrillBase.ts';
import logger from '@/lib/logger.ts';

/** Months of history loaded once and shared by every report on the page. */
export const REPORTS_HISTORY_MONTHS = 13;
export const REPORTS_CHART_MONTHS = 12;

export function getDateUnixTimeRange(date: string): { minTime: number, maxTime: number } | null {
    const dateTime = parseDateTimeFromKnownDateTimeFormat(date, KnownDateTimeFormat.DefaultDate);

    if (!dateTime) {
        return null;
    }

    const minTime = dateTime.getUnixTime();
    return { minTime, maxTime: minTime + 24 * 60 * 60 - 1 };
}

export function useReportsPageBase(isDarkMode: () => boolean) {
    const {
        tt,
        getAllWeekDays,
        formatAmountToLocalizedNumeralsWithCurrency,
        formatDateTimeToShortDate,
        formatDateTimeToGregorianLikeLongYearMonth
    } = useI18n();

    const settingsStore = useSettingsStore();
    const userStore = useUserStore();
    const exchangeRatesStore = useExchangeRatesStore();
    const accountsStore = useAccountsStore();
    const transactionCategoriesStore = useTransactionCategoriesStore();
    const financeCompanyStore = useFinanceCompanyStore();

    // personal (the page opens on it), company or both; only offered with a company account
    const scope = ref<ReportScope>('personal');
    const toScoped = (items: CategoryStatisticItem[]) => toScopedItems(items, financeCompanyStore.isCompanyAccount, scope.value);

    // the totals of the server, narrowed to the scope; the accounts must be loaded for the company one
    function getScopeAmountsFilter(): { personalView: boolean, excludeAccountIds: string[] } {
        return {
            personalView: scope.value === 'personal',
            excludeAccountIds: scope.value !== 'company' ? [] : Object.keys(accountsStore.allAccountsMap)
                .filter(id => !financeCompanyStore.isCompanyAccount(id))
        };
    }

    const today = getCurrentDateTime().getGregorianCalendarYearDashMonthDashDay() as string;
    const minDate = addMonths(today.substring(0, 7), -(REPORTS_HISTORY_MONTHS - 1)) + '-01';

    const loading = ref<boolean>(true);
    const dailyAmounts = ref<TransactionDailyAmountsResponseItem[]>([]);
    const cashBasisMonths = ref<CashBasisMonth[]>([]);
    const unconfiguredCardPurchases = ref<number>(0);
    // what is owed to the user today (Fiado), whatever the period of the page
    const owed = ref<{ cents: number, currency: string } | null>(null);
    const showPaymentMonth = ref<boolean>(false);
    const firstDate = ref<string>(today);
    const secondDate = ref<string>(addDays(today, -7 * 13));

    const defaultCurrency = computed<string>(() => userStore.currentUserDefaultCurrency);

    const weekdayOptions = computed<TypeAndDisplayName[]>(() => getAllWeekDays(userStore.currentUserFirstDayOfWeek));
    const amountColors = computed(() => getExpenseAndIncomeAmountColor(userStore.currentUserExpenseAmountColor, userStore.currentUserIncomeAmountColor, isDarkMode()));

    const dailyTotals = computed(() => getDailyTotals(dailyAmounts.value, defaultCurrency.value,
        (amount, from, to) => exchangeRatesStore.getExchangedAmount(amount, from, to)));

    // only dates inside the loaded history have real totals; a typed date outside it shows no data instead of zero
    const isLoadedDate = (date: string): boolean => isValidDate(date) && date >= minDate && date <= today;
    const firstDayTotals = computed<DatedTotals | null>(() => isLoadedDate(firstDate.value) ? getDayTotals(dailyTotals.value, firstDate.value) : null);
    const secondDayTotals = computed<DatedTotals | null>(() => isLoadedDate(secondDate.value) ? getDayTotals(dailyTotals.value, secondDate.value) : null);
    const hasDateOutsideHistory = computed<boolean>(() => !isLoadedDate(firstDate.value) || !isLoadedDate(secondDate.value));

    const dayAgainstDayText = computed<string>(() => {
        const first = firstDayTotals.value;
        const second = secondDayTotals.value;

        if (!first || !second) {
            return '';
        }

        const difference = first.expense.subtract(second.expense);

        if (difference.isZero()) {
            return tt('You spent the same on both days.');
        }

        const values = {
            amount: formatAmount(difference.abs()),
            first: formatDate(first.date),
            second: formatDate(second.date)
        };

        return difference.isPositive() ? tt('format.misc.spentMoreOnFirstDay', values) : tt('format.misc.spentLessOnFirstDay', values);
    });

    const monthlyTotals = computed<MonthTotals[]>(() => trimLeadingEmptyMonths(getMonthlyTotals(dailyTotals.value, today, REPORTS_CHART_MONTHS)));

    const runningMonthHint = computed<string>(() => tt('format.misc.runningMonthComparison', { month: formatMonth(today.substring(0, 7)) }));

    const categoryRows = ref<CategoryComparisonRow[]>([]);
    const categoryRowsLoading = ref<boolean>(false);
    let categoryRequestId = 0;

    const categoryLookup: CategoryLookup = {
        getPrimaryExpenseCategoryId: (categoryId: string): string | null => {
            const category = transactionCategoriesStore.allTransactionCategoriesMap[categoryId];

            if (!category || category.type !== CategoryType.Expense) {
                return null;
            }

            return category.parentId && category.parentId !== '0' ? category.parentId : category.id;
        },
        getAccountCurrency: (accountId: string): string | null => accountsStore.allAccountsMap[accountId]?.currency ?? null
    };

    function getCategory(categoryId: string): TransactionCategory | undefined {
        return transactionCategoriesStore.allTransactionCategoriesMap[categoryId];
    }

    function loadDayCategoryItems(date: string): Promise<CategoryStatisticItem[]> {
        const range = getDateUnixTimeRange(date);

        if (!range) {
            return Promise.resolve([]);
        }

        return services.getTransactionStatistics({
            startTime: range.minTime,
            endTime: range.maxTime,
            tagFilter: '',
            keyword: '',
            matchMode: 0,
            useTransactionTimezone: settingsStore.appSettings.timezoneUsedForStatisticsInHomePage === TimezoneTypeForStatistics.TransactionTimezone.type,
            excludeThirdParty: true
        }).then(response => response.data && response.data.success && response.data.result ? response.data.result.items : []);
    }

    /** Spending per top-level category on the two chosen days. Older responses are dropped if the dates changed meanwhile. */
    function loadCategoryComparison(): Promise<void> {
        const first = firstDayTotals.value;
        const second = secondDayTotals.value;
        const requestId = ++categoryRequestId;

        if (!first || !second) {
            categoryRows.value = [];
            categoryRowsLoading.value = false;
            return Promise.resolve();
        }

        categoryRowsLoading.value = true;

        return Promise.all([
            transactionCategoriesStore.loadAllCategories({ force: false }),
            accountsStore.loadAllAccounts({ force: false }),
            loadDayCategoryItems(first.date),
            loadDayCategoryItems(second.date),
            financeCompanyStore.loadCompanyAccounts()
        ]).then(([ , , firstItems, secondItems ]) => {
            if (requestId !== categoryRequestId) {
                return;
            }

            const convert = (amount: BigDecimal, from: string, to: string) => exchangeRatesStore.getExchangedAmount(amount, from, to);
            categoryRows.value = compareCategories(
                getExpenseByPrimaryCategory(toScoped(firstItems).own, categoryLookup, defaultCurrency.value, convert),
                getExpenseByPrimaryCategory(toScoped(secondItems).own, categoryLookup, defaultCurrency.value, convert)
            );
        }).catch(error => {
            logger.error('failed to load category comparison', error);

            if (requestId === categoryRequestId) {
                categoryRows.value = [];
            }
        }).finally(() => {
            if (requestId === categoryRequestId) {
                categoryRowsLoading.value = false;
            }
        });
    }

    // ---- "Fluxo": income sources to expense categories of one month ----
    const flowMonth = ref<string>(today.substring(0, 7));
    const flowEntries = ref<FlowEntry[]>([]);
    const previousFlowEntries = ref<FlowEntry[]>([]);
    const flowLoading = ref<boolean>(false);
    const flowFailed = ref<boolean>(false);
    let flowRequestId = 0;

    const flowMonthOptions = computed<{ value: string, title: string }[]>(() => {
        const options: { value: string, title: string }[] = [];

        for (let i = 0; i < REPORTS_HISTORY_MONTHS; i++) {
            const month = addMonths(today.substring(0, 7), -i);
            options.push({ value: month, title: formatMonth(month) });
        }

        return options;
    });

    const flow = computed<MonthFlow>(() => buildMonthFlow(flowEntries.value));

    function getFlowName(nodeId: string): string {
        if (nodeId === COMPANY_PAY_ID) {
            return tt('Received from the company');
        }

        if (nodeId === FLOW_UNCOVERED_ID) {
            return tt('Not covered by income');
        }

        if (nodeId === FLOW_LEFT_OVER_ID) {
            return tt('Left over');
        }

        return transactionCategoriesStore.allTransactionCategoriesMap[nodeId]?.name ?? '-';
    }

    // spending categories of the month, biggest first, against the month before
    const spendingRows = computed(() => compareFlowTargets(flow.value, buildMonthFlow(previousFlowEntries.value)));
    // a month still running is compared with the same days of the month before
    const comparisonText = computed<string>(() => {
        const month = formatMonth(addMonths(flowMonth.value, -1));
        const endDay = getComparisonEndDay(flowMonth.value, today);

        return endDay ? tt('format.misc.comparedWithSamePeriod', { day: endDay, month }) : tt('format.misc.comparedWith', { month });
    });

    // one plain sentence about the month against the one before (the same days while it is running)
    const spendingSentence = computed<string>(() => {
        const change = getSpendingChange(flow.value.expenseTotal, buildMonthFlow(previousFlowEntries.value).expenseTotal);

        if (change.kind === 'none') {
            return tt('There is no previous month to compare with.');
        }

        const month = formatMonth(addMonths(flowMonth.value, -1));
        const day = getComparisonEndDay(flowMonth.value, today);
        const period = day ? tt('format.misc.onSameDaysOf', { day, month }) : tt('format.misc.inMonth', { month });

        return tt(change.kind === 'same' ? 'format.misc.spentSameAs' : change.kind === 'more' ? 'format.misc.spentMoreThan' : 'format.misc.spentLessThan',
            { percent: change.percent, period });
    });

    const flowLookup: FlowCategoryLookup = {
        getPrimaryCategory: (categoryId: string) => {
            const category = transactionCategoriesStore.allTransactionCategoriesMap[categoryId];

            if (!category || (category.type !== CategoryType.Expense && category.type !== CategoryType.Income)) {
                return null;
            }

            return { id: category.parentId && category.parentId !== '0' ? category.parentId : category.id, kind: category.type === CategoryType.Income ? 'income' : 'expense' };
        },
        getAccountCurrency: (accountId: string): string | null => accountsStore.allAccountsMap[accountId]?.currency ?? null
    };

    // entries dated after today are not spent money yet, and "Month by month" leaves them out too
    function getFlowLastDate(month: string): string {
        return month === today.substring(0, 7) ? today : addDays(`${addMonths(month, 1)}-01`, -1);
    }

    function loadStatisticItems(startTime: number, endTime: number): Promise<CategoryStatisticItem[]> {
        return services.getTransactionStatistics({
            startTime: startTime,
            endTime: endTime,
            tagFilter: '',
            keyword: '',
            matchMode: 0,
            useTransactionTimezone: settingsStore.appSettings.timezoneUsedForStatisticsInHomePage === TimezoneTypeForStatistics.TransactionTimezone.type,
            excludeThirdParty: true
        }).then(response => {
            if (!response.data || !response.data.success || !response.data.result) {
                throw new Error('Unable to retrieve transaction statistics');
            }

            return response.data.result.items;
        });
    }

    // what the shown month moved from the company to the user's accounts (company scope only)
    const monthWithdrawals = ref<Withdrawal[]>([]);
    // the same over the period of the "Empresa" block, whatever the scope
    const businessWithdrawals = ref<Withdrawal[]>([]);

    function toWithdrawals(items: CategoryStatisticItem[]): Withdrawal[] {
        return groupWithdrawals(items, accountId => accountsStore.allAccountsMap[accountId]?.currency ?? null,
            defaultCurrency.value, (amount, from, to) => exchangeRatesStore.getExchangedAmount(amount, from, to));
    }

    const sumWithdrawals = (withdrawals: Withdrawal[]): number => withdrawals.reduce((total, item) => total + item.cents, 0);

    function toScopedFlowEntries(items: CategoryStatisticItem[]): FlowEntry[] {
        const { own, pay } = toScoped(items);
        const convert = (amount: BigDecimal, from: string, to: string) => exchangeRatesStore.getExchangedAmount(amount, from, to);
        const payLookup: FlowCategoryLookup = {
            getPrimaryCategory: () => ({ id: COMPANY_PAY_ID, kind: 'income' }),
            getAccountCurrency: flowLookup.getAccountCurrency
        };

        return [
            ...toFlowEntries(own, flowLookup, defaultCurrency.value, convert),
            ...toFlowEntries(pay, payLookup, defaultCurrency.value, convert)
        ];
    }

    function loadFlow(): Promise<void> {
        const month = flowMonth.value;
        const previousMonth = addMonths(month, -1);
        const endDay = getComparisonEndDay(month, today);
        const first = getDateUnixTimeRange(`${month}-01`);
        const last = getDateUnixTimeRange(getFlowLastDate(month));
        const previousFirst = getDateUnixTimeRange(`${previousMonth}-01`);
        const previousLast = getDateUnixTimeRange(endDay ? `${previousMonth}-${String(endDay).padStart(2, '0')}` : addDays(`${month}-01`, -1));
        const requestId = ++flowRequestId;

        if (!first || !last || !previousFirst || !previousLast) {
            flowEntries.value = [];
            previousFlowEntries.value = [];
            return Promise.resolve();
        }

        flowLoading.value = true;

        return Promise.all([
            transactionCategoriesStore.loadAllCategories({ force: false }),
            accountsStore.loadAllAccounts({ force: false }),
            loadStatisticItems(first.minTime, last.maxTime),
            loadStatisticItems(previousFirst.minTime, previousLast.maxTime),
            financeCompanyStore.loadCompanyAccounts()
        ]).then(([ , , items, previousItems ]) => {
            if (requestId !== flowRequestId) {
                return;
            }

            flowEntries.value = toScopedFlowEntries(items);
            previousFlowEntries.value = toScopedFlowEntries(previousItems);
            monthWithdrawals.value = toWithdrawals(toScoped(items).transferred);
            flowFailed.value = false;
        }).catch(error => {
            logger.error('failed to load the month flow', error);

            if (requestId === flowRequestId) {
                flowEntries.value = [];
                previousFlowEntries.value = [];
                flowFailed.value = true;
            }
        }).finally(() => {
            if (requestId === flowRequestId) {
                flowLoading.value = false;
            }
        });
    }

    /** Route of the transaction list filtered by the clicked category and the selected month, or null when nothing opens. */
    function getFlowListRoute(sourceId: string, targetId?: string): string | null {
        const target: FlowClickTarget | null = resolveFlowClick(flow.value, sourceId, targetId);
        const first = getDateUnixTimeRange(`${flowMonth.value}-01`);
        const last = getDateUnixTimeRange(getFlowLastDate(flowMonth.value));

        // company pay is a transfer: there is no category to filter the list by
        if (!target || target.categoryId === COMPANY_PAY_ID || !first || !last) {
            return null;
        }

        // a top-level category holds its entries in its sub-categories
        const categoryIds = [ target.categoryId ];

        for (const category of Object.values(transactionCategoriesStore.allTransactionCategoriesMap)) {
            if (category.parentId === target.categoryId) {
                categoryIds.push(category.id);
            }
        }

        return `/transaction/list?type=${target.transactionType}&categoryIds=${categoryIds.join(',')}&dateType=${DateRange.Custom.type}&minTime=${first.minTime}&maxTime=${last.maxTime}${financeCompanyStore.getScopeListQuery(accountsStore.allAccountsMap, scope.value)}`;
    }

    /** Request of the category breakdown for a click on the flow, or null when it is not an expense category. */
    function getFlowDrillRequest(sourceId: string, targetId?: string): CategoryDrillRequest | null {
        const target: FlowClickTarget | null = resolveFlowClick(flow.value, sourceId, targetId);
        const first = getDateUnixTimeRange(`${flowMonth.value}-01`);
        const last = getDateUnixTimeRange(getFlowLastDate(flowMonth.value));
        const node = target ? flow.value.targets.find(item => item.id === target.categoryId) : undefined;

        if (!target || target.transactionType !== 3 || !node || !first || !last) {
            return null;
        }

        return {
            categoryId: target.categoryId,
            categoryCents: node.cents,
            baseCents: flow.value.expenseTotal,
            shareOf: 'period',
            scope: scope.value,
            minTime: first.minTime,
            maxTime: last.maxTime
        };
    }

    /** Moves the month of the flow by one, stopping at the ends of the history. Returns false when it did not move. */
    function shiftFlowMonth(delta: -1 | 1): boolean {
        const newest = flowMonthOptions.value[0]?.value;
        const oldest = flowMonthOptions.value[flowMonthOptions.value.length - 1]?.value;
        const shifted = newest && oldest ? shiftMonthWithin(flowMonth.value, delta, oldest, newest) : null;

        if (!shifted || flowLoading.value) {
            return false;
        }

        flowMonth.value = shifted;
        return true;
    }

    const canShiftFlowBack = computed<boolean>(() => !!flowMonthOptions.value.length && flowMonth.value > (flowMonthOptions.value[flowMonthOptions.value.length - 1] as { value: string }).value);
    const canShiftFlowForward = computed<boolean>(() => !!flowMonthOptions.value.length && flowMonth.value < (flowMonthOptions.value[0] as { value: string }).value);

    watch(flowMonth, () => {
        loadFlow();
    });

    // ---- "Empresa": business entries of the last 12 months (issue #97) ----
    const business = ref<BusinessSummary | null>(null);
    const businessFailed = ref<boolean>(false);

    const businessLookup: BusinessCategoryLookup = {
        getCategory: (categoryId: string) => {
            const category = transactionCategoriesStore.allTransactionCategoriesMap[categoryId];

            if (!category) {
                return null;
            }

            const parent = category.parentId && category.parentId !== '0' ? transactionCategoriesStore.allTransactionCategoriesMap[category.parentId] : undefined;
            return { type: category.type, name: category.name, primaryName: parent?.name ?? category.name };
        },
        getAccountCurrency: (accountId: string): string | null => accountsStore.allAccountsMap[accountId]?.currency ?? null,
        isCompanyAccount: financeCompanyStore.isCompanyAccount
    };

    // without company account entries, the section needs a business category; pro-labore alone is not one
    const hasBusinessCategory = computed<boolean>(() => Object.keys(transactionCategoriesStore.allTransactionCategoriesMap).some(categoryId => {
        const category = businessLookup.getCategory(categoryId);
        const kind = category ? getBusinessKind(category) : null;
        return !!kind && kind !== 'proLabore';
    }));

    const hasBusiness = computed<boolean>(() => {
        if (businessFailed.value) {
            return hasBusinessCategory.value || financeCompanyStore.accountIds.length > 0;
        }

        const summary = business.value;
        return !!summary && (summary.hasCompanyAccountEntries
            || (hasBusinessCategory.value && !!(summary.revenue || summary.das || summary.otherExpense || summary.proLabore)));
    });

    // categories with spending in the last 12 months, biggest first (the ready questions of "Build your own")
    const topCategoryIds = ref<string[]>([]);

    function loadBusiness(): Promise<void> {
        const first = getDateUnixTimeRange(`${addMonths(today.substring(0, 7), -(REPORTS_CHART_MONTHS - 1))}-01`);

        if (!first) {
            return Promise.resolve();
        }

        return Promise.all([
            transactionCategoriesStore.loadAllCategories({ force: false }),
            accountsStore.loadAllAccounts({ force: false }),
            services.getTransactionStatistics({
                startTime: first.minTime,
                endTime: getTodayLastUnixTime(),
                tagFilter: '',
                keyword: '',
                matchMode: 0,
                useTransactionTimezone: settingsStore.appSettings.timezoneUsedForStatisticsInHomePage === TimezoneTypeForStatistics.TransactionTimezone.type,
                excludeThirdParty: true
            }),
            financeCompanyStore.loadCompanyAccounts()
        ]).then(([ , , response ]) => {
            if (!response.data || !response.data.success || !response.data.result) {
                throw new Error('Unable to retrieve transaction statistics');
            }

            const convert = (amount: BigDecimal, from: string, to: string) => exchangeRatesStore.getExchangedAmount(amount, from, to);
            topCategoryIds.value = [ ...getExpenseByPrimaryCategory(toScoped(response.data.result.items).own, categoryLookup, defaultCurrency.value, convert) ]
                .filter(([ , amount ]) => amount.isPositive())
                .sort((a, b) => b[1].compareTo(a[1]))
                .map(([ id ]) => id);
            businessWithdrawals.value = toWithdrawals(toScopedItems(response.data.result.items, financeCompanyStore.isCompanyAccount, 'company').transferred);
            business.value = summarizeBusiness(response.data.result.items, businessLookup, defaultCurrency.value, convert);
            businessFailed.value = false;
        }).catch(error => {
            logger.error('failed to load the business summary', error);
            business.value = null;
            businessFailed.value = true;
        });
    }

    function formatAmount(value: BigDecimal, currency?: string): string {
        return formatAmountToLocalizedNumeralsWithCurrency(value, currency || defaultCurrency.value);
    }

    function formatChange(percent: number | null): string {
        if (percent === null) {
            return '-';
        }

        return `${percent > 0 ? '+' : ''}${percent.toLocaleString(undefined, { maximumFractionDigits: 1 })}%`;
    }

    function formatDate(date: string): string {
        const dateTime = parseDateTimeFromKnownDateTimeFormat(date, KnownDateTimeFormat.DefaultDate);
        return dateTime ? formatDateTimeToShortDate(dateTime) : date;
    }

    function formatDateWithWeekday(date: string): string {
        const name = weekdayOptions.value.find(item => item.type === getWeekday(date))?.displayName ?? '';
        return name ? `${name}, ${formatDate(date)}` : formatDate(date);
    }

    function formatCentavos(value: number, currency?: string): string {
        return formatAmount(parseBigDecimal(value), currency);
    }

    function formatMonth(month: string): string {
        const dateTime = parseDateTimeFromKnownDateTimeFormat(month + '-01', KnownDateTimeFormat.DefaultDate);
        return dateTime ? formatDateTimeToGregorianLikeLongYearMonth(dateTime) : month;
    }

    // Spending of a month by when it is paid (card purchases count when their statement is due);
    // null when the month is outside the history the server returns.
    function getPaymentMonthAmount(month: string): number | null {
        const found = cashBasisMonths.value.find(item => `${item.year}-${String(item.month).padStart(2, '0')}` === month);
        return found ? found.cash : null;
    }

    // Downloads the "Month by month" table as a CSV for spreadsheets (issue #170).
    function exportMonthlyCsv(): void {
        const csv = buildMonthlyCsv(monthlyTotals.value.map(m => ({
            month: m.month,
            income: m.income.toString(),
            expense: m.expense.toString(),
            net: m.net.toString(),
            expenseChangePercent: m.expenseChangePercent
        })), {
            month: tt('Month'),
            income: tt('Inflows'),
            expense: tt('Outflows'),
            net: tt('Left over'),
            change: tt('Outflows vs previous month') + ' (%)'
        });

        startDownloadFile(`finance-month-by-month-${today}.csv`, new Blob([csv], { type: 'text/csv;charset=utf-8' }));
    }

    // a newer load (another scope) makes the answer of an older one useless
    let dataRequestId = 0;

    function loadData(): Promise<void> {
        const requestId = ++dataRequestId;
        const startRange = getDateUnixTimeRange(minDate);

        loading.value = true;

        const accountsPromise = accountsStore.loadAllAccounts({ force: false });

        // optional: a failure here must not hide the other reports
        const cashBasisPromise = services.getCashBasis(REPORTS_CHART_MONTHS).then(response => {
            const result = response.data && response.data.success ? response.data.result : null;
            cashBasisMonths.value = result?.months ?? [];
            unconfiguredCardPurchases.value = result?.unconfiguredCards ?? 0;
        }).catch(error => {
            logger.warn('failed to load the spending by payment month', error);
            cashBasisMonths.value = [];
            unconfiguredCardPurchases.value = 0;
        });

        // optional too, and nothing waits for it
        services.getLoanSummary().then(response => {
            const result = response.data && response.data.success ? response.data.result : null;
            owed.value = result ? { cents: result.totalRemaining, currency: result.currency } : null;
        }).catch(error => {
            logger.warn('failed to load what is owed to the user', error);
            owed.value = null;
        });

        return Promise.all([ accountsPromise, financeCompanyStore.loadCompanyAccounts() ]).then(() => {
            // without a company account there is nothing to choose
            if (!financeCompanyStore.accountIds.length) {
                scope.value = 'personal';
            }

            return services.getTransactionDailyAmounts({
                startTime: startRange ? startRange.minTime : 0,
                endTime: getTodayLastUnixTime(),
                useTransactionTimezone: settingsStore.appSettings.timezoneUsedForStatisticsInHomePage === TimezoneTypeForStatistics.TransactionTimezone.type,
                excludeCategoryIds: [],
                tagFilter: '',
                excludeThirdParty: true,
                ...getScopeAmountsFilter()
            });
        }).then(response => {
            if (requestId !== dataRequestId) {
                return;
            }

            const data = response.data;

            if (!data || !data.success || !data.result) {
                throw { message: 'Unable to retrieve transaction overview' };
            }

            dailyAmounts.value = data.result;
            loadCategoryComparison();
            loadFlow();
            loadBusiness();
            return cashBasisPromise;
        }).then(() => undefined).catch(error => {
            logger.error('failed to load reports data', error);

            if (error.response && error.response.data && error.response.data.errorMessage) {
                throw { error: error.response.data };
            }

            throw error;
        }).finally(() => {
            if (requestId === dataRequestId) {
                loading.value = false;
            }
        });
    }

    function setScope(value: ReportScope): Promise<void> {
        if (value === scope.value) {
            return Promise.resolve();
        }

        scope.value = value;
        showPaymentMonth.value = false; // the server counts payment months for the personal scope only
        flowLoading.value = true; // the numbers on screen are still the ones of the other scope

        return loadData().catch(error => {
            flowLoading.value = false;
            flowEntries.value = [];
            previousFlowEntries.value = [];
            flowFailed.value = true;
            throw error;
        });
    }

    const scopeNote = computed<string>(() => {
        if (scope.value === 'company') {
            return tt('Only the company account. What you transfer to yourself is not an outflow.');
        }

        if (scope.value === 'all') {
            return tt('Personal and company together. Transfers between your accounts, such as pro-labore and profit, are not counted.');
        }

        return tt('The company account is left out of these numbers. What it pays you counts as inflow.');
    });

    watch([ firstDate, secondDate ], () => {
        loadCategoryComparison();
    });

    return {
        // states
        hasCompanyAccount: computed<boolean>(() => financeCompanyStore.accountIds.length > 0),
        scope,
        scopeNote,
        scopeOptions: computed<{ value: ReportScope, name: string }[]>(() => [
            { value: 'personal', name: tt('Personal') },
            { value: 'company', name: tt('Company') },
            { value: 'all', name: tt('Everything together') }
        ]),
        setScope,
        getScopeAmountsFilter,
        monthWithdrawals,
        monthKept: computed<number>(() => flow.value.incomeTotal - flow.value.expenseTotal - sumWithdrawals(monthWithdrawals.value)),
        businessWithdrawals,
        businessKept: computed<number>(() => (business.value?.result ?? 0) - sumWithdrawals(businessWithdrawals.value)),
        getWithdrawalName: (categoryId: string): string => transactionCategoriesStore.allTransactionCategoriesMap[categoryId]?.name ?? tt('Transferred to your accounts'),
        loading,
        today,
        minDate,
        firstDate,
        secondDate,
        // computed states
        weekdayOptions,
        amountColors,
        firstDayTotals,
        secondDayTotals,
        hasDateOutsideHistory,
        dayAgainstDayText,
        monthlyTotals,
        runningMonthHint,
        hasPaymentMonths: computed<boolean>(() => scope.value === 'personal' && cashBasisMonths.value.length > 0),
        showPaymentMonth,
        unconfiguredCardPurchases,
        // the company scope is only the company; what is owed is the user's
        owedToShow: computed<{ cents: number, currency: string } | null>(() => scope.value !== 'company' && owed.value && owed.value.cents > 0 ? owed.value : null),
        getPaymentMonthAmount,
        categoryRows,
        categoryRowsLoading,
        flowMonth,
        flowMonthOptions,
        flow,
        spendingRows,
        comparisonText,
        spendingSentence,
        dailyTotals,
        topCategoryIds,
        flowLoading,
        flowFailed,
        business,
        businessFailed,
        hasBusiness,
        // functions
        getFlowName,
        getFlowListRoute,
        getFlowDrillRequest,
        shiftFlowMonth,
        canShiftFlowBack,
        canShiftFlowForward,
        getCategory,
        formatAmount,
        formatChange,
        formatDate,
        formatDateWithWeekday,
        formatMonth,
        formatCentavos,
        exportMonthlyCsv,
        loadData
    };
}
