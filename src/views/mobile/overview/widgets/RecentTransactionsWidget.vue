<template>
    <overview-block :title="title || tt('Recent Transactions')" :href="listUrl" :link-text="tt('See all')"
                    :loading="loading && !transactions.length">
        <a class="home-row" :class="{ 'home-row-new': freshIds.has(transaction.id) }" :href="`/transaction/detail?id=${transaction.id}&type=${transaction.type}`"
           :key="transaction.id" v-for="transaction in transactions">
            <span class="ebk-tone-badge" :class="`ebk-tone--${getTransactionTone(getCategory(transaction)?.type, transaction.type)}`">
                <ItemIcon :icon-type="getCategoryIconType(getCategory(transaction)?.iconType)"
                          :icon-id="getCategory(transaction)?.icon ?? ''" :color="getCategory(transaction)?.color"
                          v-if="getCategory(transaction)?.color" />
                <f7-icon f7="pencil_ellipsis_rectangle" v-else></f7-icon>
            </span>
            <div class="home-row-main">
                <div class="home-row-name">{{ transaction.comment || getCategoryName(transaction) }}</div>
                <div class="home-row-note">{{ getNote(transaction) }}</div>
            </div>
            <span class="home-row-amount" :class="getAmountClass(transaction)">{{ getAmount(transaction) }}</span>
        </a>
        <div class="home-empty" v-if="!loading && !transactions.length">{{ tt('No data') }}</div>
    </overview-block>
</template>

<script lang="ts">
// The rows already seen, by query. It outlives the widget: the bottom bar makes a new home on
// every visit, and what was written down in another screen still has to flash.
const knownRows = new Map<string, Set<string>>();
</script>

<script setup lang="ts">
import OverviewBlock from './OverviewBlock.vue';

import { ref, computed, watch } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import { useHomeAmount } from './useHomeAmount.ts';

import { useAccountsStore } from '@/stores/account.ts';
import { useTransactionCategoriesStore } from '@/stores/transactionCategory.ts';
import { useOverviewStore } from '@/stores/overview.ts';

import { TransactionType } from '@/core/transaction.ts';
import type { OverviewRecentTransactionsQuery } from '@/core/overview_layout.ts';
import { DISPLAY_HIDDEN_AMOUNT } from '@/consts/numeral.ts';

import type { TransactionCategory } from '@/models/transaction_category.ts';
import type { TransactionInfoResponse } from '@/models/transaction.ts';

import { parseDateTimeFromUnixTimeWithTimezoneOffset } from '@/lib/datetime.ts';
import { getCategoryIconType } from '@/lib/icon.ts';
import { getTransactionTone } from '@/lib/tone.ts';
import { getOverviewRecentTransactionsQuery } from '@/lib/overview_layout.ts';
import { getFreshRowIds } from '@/lib/fresh_rows.ts';

const props = defineProps<{
    loading: boolean;
    title?: string;
    itemCount: number;
    accountIds?: string[];
    categoryIds?: string[];
    tagFilter?: string;
    amountFilter?: string;
    keyword?: string;
}>();

const { tt, formatDateTimeToLongMonthDay } = useI18n();
const { formatCents } = useHomeAmount();

const accountsStore = useAccountsStore();
const categoriesStore = useTransactionCategoriesStore();
const overviewStore = useOverviewStore();

const listUrl = '/transaction/list?root=1&dateType=7';

const query = computed<OverviewRecentTransactionsQuery>(() => getOverviewRecentTransactionsQuery({
    itemCount: props.itemCount,
    accountIds: props.accountIds ?? [],
    categoryIds: props.categoryIds ?? [],
    tagFilter: props.tagFilter ?? '',
    amountFilter: props.amountFilter ?? '',
    keyword: props.keyword ?? ''
}));
const transactions = computed<TransactionInfoResponse[]>(() => overviewStore.getRecentTransactions(query.value).slice(0, props.itemCount));

// What was just written down flashes once.
const freshIds = ref<Set<string>>(new Set());

watch([() => overviewStore.getRecentTransactions(query.value), () => props.loading], ([list, loading]) => {
    if (loading && !list.length) {
        return;
    }

    const key = JSON.stringify(query.value);
    const known = knownRows.get(key);
    const ids = list.map(transaction => transaction.id);
    const fresh = known ? getFreshRowIds(known, ids) : [];

    if (fresh.length) {
        freshIds.value = new Set(fresh);
    }

    knownRows.set(key, new Set(ids));
}, { immediate: true });

function getCategory(transaction: TransactionInfoResponse): TransactionCategory | undefined {
    return transaction.type === TransactionType.ModifyBalance ? undefined : categoriesStore.allTransactionCategoriesMap[transaction.categoryId];
}

function getCategoryName(transaction: TransactionInfoResponse): string {
    if (transaction.type === TransactionType.ModifyBalance) {
        return tt('Modify Balance');
    }

    return getCategory(transaction)?.name ?? '';
}

// "Hoje, Cartão A"; a transfer says where the money went: "Ontem, para Corrente".
function getNote(transaction: TransactionInfoResponse): string {
    const date = parseDateTimeFromUnixTimeWithTimezoneOffset(transaction.time, transaction.utcOffset);
    const now = new Date();
    const daysAgo = Math.round((new Date(now.getFullYear(), now.getMonth(), now.getDate()).getTime()
        - new Date(date.getGregorianCalendarYear(), date.getGregorianCalendarMonth() - 1, date.getGregorianCalendarDay()).getTime()) / 86400000);
    const day = daysAgo === 0 ? tt('Today') : (daysAgo === 1 ? tt('Yesterday')
        : formatDateTimeToLongMonthDay(date).replace(/ de \p{Lu}/u, part => part.toLocaleLowerCase()));

    if (transaction.type === TransactionType.Transfer) {
        return tt('format.misc.transferToOn', { date: day, account: accountsStore.allAccountsMap[transaction.destinationAccountId]?.name ?? '' });
    }

    const account = accountsStore.allAccountsMap[transaction.sourceAccountId]?.name ?? '';
    return account ? `${day}, ${account}` : day;
}

function getAmountClass(transaction: TransactionInfoResponse): string {
    if (transaction.type === TransactionType.Expense) {
        return 'text-expense';
    }

    return transaction.type === TransactionType.Income ? 'text-income' : '';
}

function getAmount(transaction: TransactionInfoResponse): string {
    const currency = accountsStore.allAccountsMap[transaction.sourceAccountId]?.currency ?? '';

    if (transaction.hideAmount) {
        return DISPLAY_HIDDEN_AMOUNT;
    }

    return formatCents(transaction.sourceAmount, currency);
}
</script>

<style scoped>
@keyframes home-row-new {
    0%, 35% {
        background-color: rgba(var(--f7-theme-color-rgb), 0.22);
    }
}

@media (prefers-reduced-motion: no-preference) {
    :root:not(.ebk-still) .home-row-new {
        animation: home-row-new 1.4s ease;
    }
}
</style>
