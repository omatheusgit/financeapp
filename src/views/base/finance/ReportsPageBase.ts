import { ref, computed, watch } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import { useSettingsStore } from '@/stores/setting.ts';
import { useUserStore } from '@/stores/user.ts';
import { useExchangeRatesStore } from '@/stores/exchangeRates.ts';
import { useAccountsStore } from '@/stores/account.ts';
import { useTransactionCategoriesStore } from '@/stores/transactionCategory.ts';

import type { BigDecimal } from '@/core/numeral.ts';
import type { TypeAndDisplayName } from '@/core/base.ts';
import { AccountCategory, AccountType } from '@/core/account.ts';
import { CategoryType } from '@/core/category.ts';
import type { TransactionCategory } from '@/models/transaction_category.ts';
import type { Account } from '@/models/account.ts';
import { KnownDateTimeFormat, DateRange } from '@/core/datetime.ts';
import { ACCOUNT_CURRENCY_NOT_SET_VALUE } from '@/consts/currency.ts';
import { TimezoneTypeForStatistics } from '@/core/timezone.ts';
import type { TransactionDailyAmountsResponseItem, TransactionCategoricalOverviewAnalysisDataItem } from '@/models/transaction.ts';
import type { CardStatementListItemResponse } from '@/models/finance_bills.ts';

import {
    getCurrentDateTime,
    getTodayLastUnixTime,
    parseDateTimeFromUnixTime,
    parseDateTimeFromKnownDateTimeFormat
} from '@/lib/datetime.ts';
import {
    type CardBillSummary,
    type CardUsage,
    type CategoryComparisonRow,
    type CategoryLookup,
    type CategoryStatisticItem,
    type DatedTotals,
    type MonthTotals,
    type WeekdayComparison,
    addDays,
    addMonths,
    compareCategories,
    compareWeekdays,
    getExpenseByPrimaryCategory,
    getCardUsage,
    getDailyTotals,
    getDayTotals,
    getMonthlyTotals,
    getWeekday,
    isValidDate,
    mergeStatementsByMonth,
    summarizeCardBills,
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
    resolveFlowClick,
    toFlowEntries,
    toSankeyItems
} from '@/lib/finance_flow.ts';
import { BIG_DECIMAL_ZERO, parseBigDecimal } from '@/lib/numeral.ts';
import { getExpenseAndIncomeAmountColor, startDownloadFile } from '@/lib/ui/common.ts';
import { buildMonthlyCsv } from '@/lib/finance/reportCsv.ts';
import {
    type BusinessCategoryLookup,
    type BusinessSummary,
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

export const REPORTS_BILL_MONTHS_BACK = 5;
// two months ahead: when the closing day is after the due day, the open bill is due two months from now
export const REPORTS_BILL_MONTHS_AHEAD = 2;

export interface CardReportItem {
    readonly account: Account;
    /** Bills of this card, or null when closing and due days are not set. */
    readonly bills: CardBillSummary<CardStatementListItemResponse> | null;
    readonly currency: string;
    readonly limit: BigDecimal;
    readonly usage: CardUsage;
}

export function useReportsPageBase(isDarkMode: () => boolean) {
    const {
        tt,
        getAllWeekDays,
        formatAmountToLocalizedNumeralsWithCurrency,
        formatDateTimeToShortDate,
        formatDateTimeToGregorianLikeLongYearMonth,
        formatDateTimeToGregorianLikeShortMonth
    } = useI18n();

    const settingsStore = useSettingsStore();
    const userStore = useUserStore();
    const exchangeRatesStore = useExchangeRatesStore();
    const accountsStore = useAccountsStore();
    const transactionCategoriesStore = useTransactionCategoriesStore();

    const today = getCurrentDateTime().getGregorianCalendarYearDashMonthDashDay() as string;
    const minDate = addMonths(today.substring(0, 7), -(REPORTS_HISTORY_MONTHS - 1)) + '-01';

    const loading = ref<boolean>(true);
    const dailyAmounts = ref<TransactionDailyAmountsResponseItem[]>([]);
    const cardStatements = ref<CardStatementListItemResponse[]>([]);
    const cardStatementsFailed = ref<boolean>(false);
    const weekday = ref<number>(getWeekday(today));
    const weekCount = ref<number>(13);
    const firstDate = ref<string>(today);
    const secondDate = ref<string>(addDays(today, -7 * 13));

    const defaultCurrency = computed<string>(() => userStore.currentUserDefaultCurrency);

    const weekCountOptions = computed<TypeAndDisplayName[]>(() => [
        { type: 4, displayName: tt('Last 4 weeks') },
        { type: 8, displayName: tt('Last 8 weeks') },
        { type: 13, displayName: tt('Last 13 weeks') },
        { type: 26, displayName: tt('Last 26 weeks') },
        { type: 52, displayName: tt('Last 52 weeks') }
    ]);

    const weekdayOptions = computed<TypeAndDisplayName[]>(() => getAllWeekDays(userStore.currentUserFirstDayOfWeek));
    const weekdayName = computed<string>(() => weekdayOptions.value.find(item => item.type === weekday.value)?.displayName ?? '');

    const amountColors = computed(() => getExpenseAndIncomeAmountColor(userStore.currentUserExpenseAmountColor, userStore.currentUserIncomeAmountColor, isDarkMode()));

    const dailyTotals = computed(() => getDailyTotals(dailyAmounts.value, defaultCurrency.value,
        (amount, from, to) => exchangeRatesStore.getExchangedAmount(amount, from, to)));

    const weekdayComparison = computed<WeekdayComparison>(() => compareWeekdays(dailyTotals.value, today, weekday.value, weekCount.value));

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

    // A card with sub-accounts keeps its limit on the parent; its used amount is the sum of the visible sub-accounts.
    const billsByAccount = computed(() => new Map(summarizeCardBills(cardStatements.value).map(summary => [ summary.accountId, summary ])));

    const cards = computed<CardReportItem[]>(() => {
        const result: CardReportItem[] = [];

        for (const account of accountsStore.allAccounts) {
            if (account.category !== AccountCategory.CreditCard.type || account.hidden) {
                continue;
            }

            const limit = parseBigDecimal(account.creditCardLimit || '0');
            let balance = parseBigDecimal(account.balance || '0');
            let currency = account.currency;

            if (account.type === AccountType.MultiSubAccounts.type) {
                const visibleSubAccounts = (account.subAccounts ?? []).filter(subAccount => !subAccount.hidden);
                balance = BIG_DECIMAL_ZERO;

                // a parent without its own currency follows its sub-accounts, like the accounts store does
                if (!currency || currency === ACCOUNT_CURRENCY_NOT_SET_VALUE) {
                    const currencies = new Set(visibleSubAccounts.map(subAccount => subAccount.currency));
                    currency = currencies.size === 1 ? [ ...currencies ][0] as string : defaultCurrency.value;
                }

                for (const subAccount of visibleSubAccounts) {
                    let subBalance: BigDecimal | null = parseBigDecimal(subAccount.balance || '0');

                    if (subAccount.currency !== currency) {
                        subBalance = exchangeRatesStore.getExchangedAmount(subBalance, subAccount.currency, currency);
                    }

                    if (subBalance) {
                        balance = balance.add(subBalance.truncate());
                    }
                }
            }

            let bills = billsByAccount.value.get(account.id) ?? null;

            // bill settings live on the sub-accounts of a multi-account card: merge their bills per due month
            if (account.type === AccountType.MultiSubAccounts.type) {
                const subAccounts = new Map((account.subAccounts ?? []).filter(subAccount => !subAccount.hidden).map(subAccount => [ subAccount.id, subAccount ]));
                const subStatements = cardStatements.value
                    .filter(statement => subAccounts.has(statement.accountId))
                    .map(statement => {
                        if (statement.currency === currency) {
                            return statement;
                        }

                        const exchanged = exchangeRatesStore.getExchangedAmount(parseBigDecimal(statement.amount), statement.currency, currency);
                        return { ...statement, currency, amount: exchanged ? exchanged.truncate().toSafeIntegerNumber() : 0 };
                    });

                bills = subStatements.length ? summarizeCardBills(mergeStatementsByMonth(subStatements, account.id))[0] ?? null : null;
            }

            result.push({ account, bills, currency, limit, usage: getCardUsage(balance, limit) });
        }

        return result;
    });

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
            useTransactionTimezone: settingsStore.appSettings.timezoneUsedForStatisticsInHomePage === TimezoneTypeForStatistics.TransactionTimezone.type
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
            loadDayCategoryItems(second.date)
        ]).then(([ , , firstItems, secondItems ]) => {
            if (requestId !== categoryRequestId) {
                return;
            }

            const convert = (amount: BigDecimal, from: string, to: string) => exchangeRatesStore.getExchangedAmount(amount, from, to);
            categoryRows.value = compareCategories(
                getExpenseByPrimaryCategory(firstItems, categoryLookup, defaultCurrency.value, convert),
                getExpenseByPrimaryCategory(secondItems, categoryLookup, defaultCurrency.value, convert)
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
        if (nodeId === FLOW_UNCOVERED_ID) {
            return tt('Not covered by income');
        }

        if (nodeId === FLOW_LEFT_OVER_ID) {
            return tt('Left over');
        }

        return transactionCategoriesStore.allTransactionCategoriesMap[nodeId]?.name ?? '-';
    }

    const flowSankeyItems = computed<TransactionCategoricalOverviewAnalysisDataItem[]>(() => toSankeyItems(flow.value, getFlowName));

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

    function loadFlow(): Promise<void> {
        const month = flowMonth.value;
        const first = getDateUnixTimeRange(`${month}-01`);
        const last = getDateUnixTimeRange(addDays(`${addMonths(month, 1)}-01`, -1));
        const requestId = ++flowRequestId;

        if (!first || !last) {
            flowEntries.value = [];
            return Promise.resolve();
        }

        flowLoading.value = true;

        return Promise.all([
            transactionCategoriesStore.loadAllCategories({ force: false }),
            accountsStore.loadAllAccounts({ force: false }),
            services.getTransactionStatistics({
                startTime: first.minTime,
                endTime: last.maxTime,
                tagFilter: '',
                keyword: '',
                matchMode: 0,
                useTransactionTimezone: settingsStore.appSettings.timezoneUsedForStatisticsInHomePage === TimezoneTypeForStatistics.TransactionTimezone.type
            })
        ]).then(([ , , response ]) => {
            if (requestId !== flowRequestId) {
                return;
            }

            const items = response.data && response.data.success && response.data.result ? response.data.result.items : [];
            const convert = (amount: BigDecimal, from: string, to: string) => exchangeRatesStore.getExchangedAmount(amount, from, to);
            flowEntries.value = toFlowEntries(items, flowLookup, defaultCurrency.value, convert);
            flowFailed.value = false;
        }).catch(error => {
            logger.error('failed to load the month flow', error);

            if (requestId === flowRequestId) {
                flowEntries.value = [];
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
        const last = getDateUnixTimeRange(addDays(`${addMonths(flowMonth.value, 1)}-01`, -1));

        if (!target || !first || !last) {
            return null;
        }

        // a top-level category holds its entries in its sub-categories
        const categoryIds = [ target.categoryId ];

        for (const category of Object.values(transactionCategoriesStore.allTransactionCategoriesMap)) {
            if (category.parentId === target.categoryId) {
                categoryIds.push(category.id);
            }
        }

        return `/transaction/list?type=${target.transactionType}&categoryIds=${categoryIds.join(',')}&dateType=${DateRange.Custom.type}&minTime=${first.minTime}&maxTime=${last.maxTime}`;
    }

    /** Request of the category breakdown for a click on the flow, or null when it is not an expense category. */
    function getFlowDrillRequest(sourceId: string, targetId?: string): CategoryDrillRequest | null {
        const target: FlowClickTarget | null = resolveFlowClick(flow.value, sourceId, targetId);
        const first = getDateUnixTimeRange(`${flowMonth.value}-01`);
        const last = getDateUnixTimeRange(addDays(`${addMonths(flowMonth.value, 1)}-01`, -1));
        const node = target ? flow.value.targets.find(item => item.id === target.categoryId) : undefined;

        if (!target || target.transactionType !== 3 || !node || !first || !last) {
            return null;
        }

        return {
            categoryId: target.categoryId,
            categoryCents: node.cents,
            baseCents: flow.value.expenseTotal,
            shareOf: 'period',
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
        getAccountCurrency: (accountId: string): string | null => accountsStore.allAccountsMap[accountId]?.currency ?? null
    };

    // the section only shows for who has a business category; pro-labore alone is not one
    const hasBusiness = computed<boolean>(() => Object.keys(transactionCategoriesStore.allTransactionCategoriesMap).some(categoryId => {
        const category = businessLookup.getCategory(categoryId);
        const kind = category ? getBusinessKind(category) : null;
        return !!kind && kind !== 'proLabore';
    }));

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
                useTransactionTimezone: settingsStore.appSettings.timezoneUsedForStatisticsInHomePage === TimezoneTypeForStatistics.TransactionTimezone.type
            })
        ]).then(([ , , response ]) => {
            if (!response.data || !response.data.success || !response.data.result) {
                throw new Error('Unable to retrieve transaction statistics');
            }

            const convert = (amount: BigDecimal, from: string, to: string) => exchangeRatesStore.getExchangedAmount(amount, from, to);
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

    function formatUnixDate(unixTime: number): string {
        return unixTime > 0 ? formatDateTimeToShortDate(parseDateTimeFromUnixTime(unixTime)) : '-';
    }

    function formatBillMonth(year: number, month: number): string {
        const dateTime = parseDateTimeFromKnownDateTimeFormat(`${year}-${String(month).padStart(2, '0')}-01`, KnownDateTimeFormat.DefaultDate);
        return dateTime ? formatDateTimeToGregorianLikeShortMonth(dateTime) : `${month}/${year}`;
    }

    function getBillStatusName(status: string, overdue: boolean): string {
        if (overdue) {
            return tt('Overdue');
        }

        return status === 'paid' ? tt('Bill paid') : status === 'open' ? tt('Bill open') : tt('Bill closed');
    }

    function formatMonth(month: string): string {
        const dateTime = parseDateTimeFromKnownDateTimeFormat(month + '-01', KnownDateTimeFormat.DefaultDate);
        return dateTime ? formatDateTimeToGregorianLikeLongYearMonth(dateTime) : month;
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

    function loadData(): Promise<void> {
        const startRange = getDateUnixTimeRange(minDate);

        loading.value = true;

        const accountsPromise = accountsStore.loadAllAccounts({ force: false });
        const firstBillMonth = addMonths(today.substring(0, 7), -REPORTS_BILL_MONTHS_BACK).split('-').map(part => parseInt(part, 10));
        const lastBillMonth = addMonths(today.substring(0, 7), REPORTS_BILL_MONTHS_AHEAD).split('-').map(part => parseInt(part, 10));

        // bills are optional: a failure here must not hide the other reports
        const statementsPromise = services.getFinanceCardStatements({
            fromYear: firstBillMonth[0] as number,
            fromMonth: firstBillMonth[1] as number,
            toYear: lastBillMonth[0] as number,
            toMonth: lastBillMonth[1] as number
        }).then(response => {
            cardStatements.value = response.data && response.data.success && response.data.result ? response.data.result : [];
            cardStatementsFailed.value = false;
        }).catch(error => {
            logger.warn('failed to load card statements', error);
            cardStatements.value = [];
            cardStatementsFailed.value = true;
        });

        return services.getTransactionDailyAmounts({
            startTime: startRange ? startRange.minTime : 0,
            endTime: getTodayLastUnixTime(),
            useTransactionTimezone: settingsStore.appSettings.timezoneUsedForStatisticsInHomePage === TimezoneTypeForStatistics.TransactionTimezone.type,
            excludeAccountIds: [],
            excludeCategoryIds: [],
            tagFilter: ''
        }).then(response => {
            const data = response.data;

            if (!data || !data.success || !data.result) {
                throw { message: 'Unable to retrieve transaction overview' };
            }

            dailyAmounts.value = data.result;
            loadCategoryComparison();
            loadFlow();
            loadBusiness();
            return Promise.all([ accountsPromise, statementsPromise ]);
        }).then(() => undefined).catch(error => {
            logger.error('failed to load reports data', error);

            if (error.response && error.response.data && error.response.data.errorMessage) {
                throw { error: error.response.data };
            }

            throw error;
        }).finally(() => {
            loading.value = false;
        });
    }

    watch([ firstDate, secondDate ], () => {
        loadCategoryComparison();
    });

    // keep "day against day" on the same weekday as the selected one when the user switches weekdays
    watch(weekday, value => {
        const offset = (getWeekday(today) - value + 7) % 7;
        firstDate.value = addDays(today, -offset);
        secondDate.value = addDays(firstDate.value, -7 * 13);
    });

    return {
        // states
        loading,
        today,
        minDate,
        weekday,
        weekCount,
        firstDate,
        secondDate,
        // computed states
        weekCountOptions,
        weekdayOptions,
        weekdayName,
        amountColors,
        weekdayComparison,
        firstDayTotals,
        secondDayTotals,
        hasDateOutsideHistory,
        dayAgainstDayText,
        monthlyTotals,
        cards,
        cardStatementsFailed,
        categoryRows,
        categoryRowsLoading,
        flowMonth,
        flowMonthOptions,
        flow,
        flowSankeyItems,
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
        formatUnixDate,
        formatCentavos,
        formatBillMonth,
        getBillStatusName,
        exportMonthlyCsv,
        loadData
    };
}
