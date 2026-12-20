// Shared state of the swipe review queue (issue #186), used by the desktop page and the mobile page.
// The pure rules (which entries need review, swipe distance, storage) live in src/lib/review_queue.ts.

import { ref, computed } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import { useUserStore } from '@/stores/user.ts';
import { useAccountsStore } from '@/stores/account.ts';
import { useTransactionCategoriesStore } from '@/stores/transactionCategory.ts';

import type { TransactionInfoResponse } from '@/models/transaction.ts';

import { getCurrentUnixTime, parseDateTimeFromUnixTimeWithTimezoneOffset } from '@/lib/datetime.ts';
import { getCurrentUserInfo } from '@/lib/userstate.ts';
import { parseBigDecimal } from '@/lib/numeral.ts';
import { getExpenseAndIncomeAmountColor } from '@/lib/ui/common.ts';
import services from '@/lib/services.ts';
import logger from '@/lib/logger.ts';
import {
    REVIEW_WINDOW_DAYS,
    confirmTransaction,
    loadConfirmedIds,
    selectReviewQueue,
    undoConfirmTransaction
} from '@/lib/review_queue.ts';

const INCOME_TYPE = 2;

export function useReviewPageBase(isDarkMode: () => boolean) {
    const { tt, formatAmountToLocalizedNumeralsWithCurrency, formatDateTimeToLongDate } = useI18n();

    const userStore = useUserStore();
    const accountsStore = useAccountsStore();
    const categoriesStore = useTransactionCategoriesStore();

    const loading = ref<boolean>(true);
    const failed = ref<boolean>(false);
    const queue = ref<TransactionInfoResponse[]>([]);
    /** Entries confirmed in this visit, newest last, so "Desfazer" can bring the last one back. */
    const confirmedStack = ref<TransactionInfoResponse[]>([]);
    const totalCount = ref<number>(0);

    const current = computed<TransactionInfoResponse | null>(() => queue.value[0] ?? null);
    const upcoming = computed<TransactionInfoResponse[]>(() => queue.value.slice(1, 3));
    const canUndo = computed<boolean>(() => confirmedStack.value.length > 0);
    const reviewedCount = computed<number>(() => totalCount.value - queue.value.length);

    const amountColors = computed(() => getExpenseAndIncomeAmountColor(userStore.currentUserExpenseAmountColor, userStore.currentUserIncomeAmountColor, isDarkMode()));

    // Session tokens are opaque and carry no user id, so the username identifies the user.
    function getUserId(): string {
        return getCurrentUserInfo()?.username ?? '';
    }

    function load(): Promise<void> {
        const now = getCurrentUnixTime();
        loading.value = true;

        // the list comes without account and category details, so names and icons come from the stores
        const lookups = Promise.all([
            accountsStore.loadAllAccounts({ force: false }),
            categoriesStore.loadAllCategories({ force: false })
        ]);

        return Promise.all([ lookups, services.getAllTransactions({
            startTime: now - (REVIEW_WINDOW_DAYS + 1) * 24 * 60 * 60,
            endTime: now
        }) ]).then(([ , response ]) => {
            const data = response.data;

            if (!data || !data.success || !data.result) {
                throw { message: 'Unable to retrieve transactions' };
            }

            const all = selectReviewQueue(data.result, [], now);
            const pending = selectReviewQueue(data.result, loadConfirmedIds(localStorage, getUserId()), now);
            queue.value = pending;
            totalCount.value = all.length;
            confirmedStack.value = [];
            failed.value = false;
        }).catch(error => {
            logger.error('failed to load the review queue', error);
            queue.value = [];
            totalCount.value = 0;
            failed.value = true;
        }).finally(() => {
            loading.value = false;
        });
    }

    function confirm(): void {
        const item = current.value;

        if (!item) {
            return;
        }

        confirmTransaction(localStorage, getUserId(), item.id);
        confirmedStack.value = [ ...confirmedStack.value, item ];
        queue.value = queue.value.slice(1);
    }

    function undo(): void {
        const item = confirmedStack.value[confirmedStack.value.length - 1];

        if (!item) {
            return;
        }

        undoConfirmTransaction(localStorage, getUserId(), item.id);
        confirmedStack.value = confirmedStack.value.slice(0, -1);
        queue.value = [ item, ...queue.value ];
    }

    function getCategory(item: TransactionInfoResponse) {
        return categoriesStore.allTransactionCategoriesMap[item.categoryId];
    }

    function getAccount(item: TransactionInfoResponse) {
        return accountsStore.allAccountsMap[item.sourceAccountId];
    }

    function getDescription(item: TransactionInfoResponse): string {
        return item.comment?.trim() || getCategory(item)?.name || tt('No description');
    }

    function getCurrency(item: TransactionInfoResponse): string | undefined {
        return getAccount(item)?.currency || userStore.currentUserDefaultCurrency;
    }

    function formatAmount(item: TransactionInfoResponse): string {
        return formatAmountToLocalizedNumeralsWithCurrency(parseBigDecimal(item.sourceAmount), getCurrency(item));
    }

    function getAmountColor(item: TransactionInfoResponse): string {
        return item.type === INCOME_TYPE ? amountColors.value.incomeAmountColor : amountColors.value.expenseAmountColor;
    }

    function formatDate(item: TransactionInfoResponse): string {
        return formatDateTimeToLongDate(parseDateTimeFromUnixTimeWithTimezoneOffset(item.time, item.utcOffset));
    }

    return {
        loading, failed, queue, current, upcoming, canUndo, totalCount, reviewedCount,
        load, confirm, undo,
        getCategory, getAccount, getDescription, formatAmount, getAmountColor, formatDate
    };
}
