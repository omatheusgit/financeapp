import { ref, computed } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import { useAccountsStore } from '@/stores/account.ts';
import { useUserStore } from '@/stores/user.ts';
import { useOverviewStore } from '@/stores/overview.ts';
import { useExchangeRatesStore } from '@/stores/exchangeRates.ts';
import { useTransactionCategoriesStore } from '@/stores/transactionCategory.ts';
import { useFinanceCompanyStore } from '@/stores/financeCompany.ts';

import { DISPLAY_HIDDEN_AMOUNT } from '@/consts/numeral.ts';
import type { CategoryLimitStatusItem } from '@/models/finance_limit.ts';
import type { TransactionInfoResponse } from '@/models/transaction.ts';

import { parseBigDecimal } from '@/lib/numeral.ts';
import { parseDateTimeFromUnixTime } from '@/lib/datetime.ts';
import {
    type DrillEntry,
    type DrillSummary,
    DRILL_TOP_COUNT,
    buildCategoryListRoute,
    getEntryDateTime,
    convertToDefaultCurrency,
    resolveCurrency,
    summarizeDrill
} from '@/lib/category_drill.ts';
import type { ReportScope } from '@/lib/finance_reports.ts';
import logger from '@/lib/logger.ts';
import services from '@/lib/services.ts';

/** The list service returns at most 50 entries a page; the newest 400 of the period are read, which covers a month. */
const DRILL_PAGE_SIZE = 50;
const DRILL_MAX_PAGES = 8;

export interface CategoryDrillRequest {
    readonly categoryId: string;
    /** Spending of the category in the period, in centavos of the default currency. */
    readonly categoryCents: number;
    /** Total spending of the period (the share is computed against it), or the limit when `shareOf` is 'limit'. */
    readonly baseCents: number;
    readonly shareOf: 'period' | 'limit';
    /** Unix time in seconds, both ends included. */
    readonly minTime: number;
    readonly maxTime: number;
    /** Whose entries the totals count; personal when not set. */
    readonly scope?: ReportScope;
    /** Hide the amounts, as the home page does when the user turned them off. */
    readonly hideAmounts?: boolean;
}

export interface CategoryDrillView {
    readonly request: CategoryDrillRequest;
    readonly name: string;
    readonly icon: string;
    readonly iconType: number;
    readonly color: string;
    readonly listRoute: string;
    readonly summary: DrillSummary;
}

/**
 * Loads the biggest spending entries of one category in a period (no backend change: the transaction list service
 * with a category and a time filter). `open` resolves to the view, or null when it could not be loaded, so the caller
 * can navigate to the list instead.
 */
export function useCategoryDrillBase() {
    const { formatAmountToLocalizedNumeralsWithCurrency, formatDateTimeToShortDate } = useI18n();

    const userStore = useUserStore();
    const accountsStore = useAccountsStore();
    const exchangeRatesStore = useExchangeRatesStore();
    const categoriesStore = useTransactionCategoriesStore();
    const overviewStore = useOverviewStore();
    const financeCompanyStore = useFinanceCompanyStore();

    const defaultCurrency = computed<string>(() => userStore.currentUserDefaultCurrency);
    const loading = ref<boolean>(false);
    let requestId = 0;

    /** The category and its sub-categories: a top-level category holds its entries in the sub-categories. */
    function getCategoryIds(categoryId: string): string[] {
        const ids = [ categoryId ];

        for (const category of Object.values(categoriesStore.allTransactionCategoriesMap)) {
            if (category.parentId === categoryId) {
                ids.push(category.id);
            }
        }

        return ids;
    }

    function getListRoute(request: Pick<CategoryDrillRequest, 'categoryId' | 'minTime' | 'maxTime' | 'scope'>): string {
        return buildCategoryListRoute(getCategoryIds(request.categoryId), request.minTime, request.maxTime)
            + financeCompanyStore.getScopeListQuery(accountsStore.allAccountsMap, request.scope ?? 'personal');
    }

    function toEntry(transaction: TransactionInfoResponse): DrillEntry | null {
        // the list service trims the account, so the currency comes from the accounts store
        const currency = resolveCurrency(transaction.sourceAccount?.currency, accountsStore.allAccountsMap[transaction.sourceAccountId]?.currency);
        const converted = convertToDefaultCurrency(parseBigDecimal(transaction.sourceAmount), currency, defaultCurrency.value, (value, from, to) => exchangeRatesStore.getExchangedAmount(value, from, to));

        if (!converted) {
            return null;
        }

        const amount = currency && currency !== defaultCurrency.value ? converted.truncate() : converted;

        return {
            id: transaction.id,
            time: transaction.time,
            utcOffset: transaction.utcOffset,
            description: transaction.comment || transaction.category?.name || categoriesStore.allTransactionCategoriesMap[transaction.categoryId]?.name || '',
            cents: amount.toSafeIntegerNumber()
        };
    }

    async function fetchEntries(request: CategoryDrillRequest): Promise<DrillEntry[]> {
        const entries: DrillEntry[] = [];

        for (let page = 1; page <= DRILL_MAX_PAGES; page++) {
            const response = await services.getTransactions({
                maxTime: request.maxTime * 1000 + 999,
                minTime: request.minTime * 1000,
                count: DRILL_PAGE_SIZE,
                page,
                withCount: false,
                type: 3,
                categoryIds: getCategoryIds(request.categoryId).join(','),
                accountIds: '',
                tagFilter: '',
                amountFilter: '',
                keyword: '',
                matchMode: 0,
                excludeThirdParty: true
            });

            const result = response.data && response.data.success ? response.data.result : null;

            if (!result) {
                throw new Error('failed to load the transactions of the category');
            }

            for (const transaction of result.items) {
                // only the entries the totals of the screen count
                if (!financeCompanyStore.isAccountInScope(transaction.sourceAccountId, request.scope ?? 'personal')) {
                    continue;
                }

                const entry = toEntry(transaction);

                if (entry) {
                    entries.push(entry);
                }
            }

            if (result.items.length < DRILL_PAGE_SIZE) {
                break;
            }
        }

        return entries;
    }

    /** Resolves to null when the data failed to load or a newer request replaced this one. */
    async function load(request: CategoryDrillRequest): Promise<CategoryDrillView | null> {
        const currentId = ++requestId;
        loading.value = true;

        try {
            await Promise.all([
                categoriesStore.loadAllCategories({ force: false }),
                accountsStore.loadAllAccounts({ force: false }),
                financeCompanyStore.loadCompanyAccounts()
            ]);
            const entries = await fetchEntries(request);

            if (currentId !== requestId) {
                return null;
            }

            const category = categoriesStore.allTransactionCategoriesMap[request.categoryId];

            return {
                request,
                name: category?.name ?? '',
                icon: category?.icon ?? '',
                iconType: category?.iconType ?? 1,
                color: category?.color ?? '',
                listRoute: getListRoute(request),
                summary: summarizeDrill(entries, request.categoryCents, request.baseCents, DRILL_TOP_COUNT)
            };
        } catch (error) {
            logger.error('failed to load the category breakdown', error);
            return null;
        } finally {
            if (currentId === requestId) {
                loading.value = false;
            }
        }
    }

    /** Request for a limit of the current month: the share shown is the share of the limit that was spent. */
    function getLimitRequest(item: CategoryLimitStatusItem, hideAmounts: boolean): CategoryDrillRequest {
        const month = overviewStore.transactionDataRange.thisMonth;

        return {
            categoryId: item.categoryId,
            categoryCents: item.spent,
            baseCents: item.limit,
            shareOf: 'limit',
            minTime: month.startTime,
            maxTime: month.endTime,
            hideAmounts
        };
    }

    function formatCents(cents: number, hidden?: boolean): string {
        return formatAmountToLocalizedNumeralsWithCurrency(hidden ? DISPLAY_HIDDEN_AMOUNT : parseBigDecimal(cents), defaultCurrency.value);
    }

    function formatEntryDate(entry: DrillEntry): string {
        return formatDateTimeToShortDate(getEntryDateTime(entry));
    }

    function formatUnixDate(unixTime: number): string {
        return formatDateTimeToShortDate(parseDateTimeFromUnixTime(unixTime));
    }

    return {
        loading,
        getCategoryIds,
        getListRoute,
        load,
        getLimitRequest,
        formatCents,
        formatEntryDate,
        formatUnixDate
    };
}
