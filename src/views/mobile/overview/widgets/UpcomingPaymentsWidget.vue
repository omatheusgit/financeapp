<template>
    <overview-block :title="title || tt('Bills coming due')" href="/finance/bills" :link-text="tt('See all')"
                    :loading="loading && !store.loaded">
        <a href="/finance/bills" class="home-row" :key="index" v-for="(item, index) in visibleItems">
            <span class="ebk-tone-badge" :class="`ebk-tone--${getTone(item)}`">
                <ItemIcon :icon-type="getIcon(item).type" :icon-id="getIcon(item).id" :color="getIcon(item).color" />
            </span>
            <div class="home-row-main">
                <div class="home-row-name">{{ item.name }}</div>
                <div class="home-row-note" :class="getNoteClass(item)">{{ getDisplayWhen(item) }}</div>
            </div>
            <span class="home-row-amount text-expense">{{ formatCents(item.amount, item.currency) }}</span>
        </a>
        <div class="home-empty" v-if="store.loaded && !store.items.length">
            {{ store.loadFailed ? tt('Unable to retrieve upcoming bills') : tt('Nothing due in the next days') }}
        </div>
    </overview-block>
</template>

<script setup lang="ts">
import OverviewBlock from './OverviewBlock.vue';

import { computed } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import { useHomeAmount } from './useHomeAmount.ts';

import { useAccountsStore } from '@/stores/account.ts';
import { useTransactionCategoriesStore } from '@/stores/transactionCategory.ts';
import { useFinanceUpcomingStore } from '@/stores/financeUpcoming.ts';

import { CategoryType } from '@/core/category.ts';
import type { UpcomingItem } from '@/models/finance_forecast.ts';

import { parseDateTimeFromUnixTime } from '@/lib/datetime.ts';
import { getAccountIconType, getCategoryIconType } from '@/lib/icon.ts';
import { getAccountTone, getCategoryTone } from '@/lib/tone.ts';
import { getUpcomingUrgency } from '@/lib/finance/upcoming.ts';

defineProps<{
    loading: boolean;
    title?: string;
}>();

const { tt, formatDateTimeToLongMonthDay } = useI18n();
const { formatCents } = useHomeAmount();

const accountsStore = useAccountsStore();
const categoriesStore = useTransactionCategoriesStore();
const store = useFinanceUpcomingStore();

// Three items; when more than three are late, all the late ones up to five.
const visibleItems = computed<UpcomingItem[]>(() => {
    const late = store.items.filter(item => getUpcomingUrgency(item) === 'late').length;
    return store.items.slice(0, Math.min(Math.max(late, 3), 5));
});

function getTone(item: UpcomingItem): string {
    return item.kind === 'card' ? getAccountTone() : getCategoryTone(CategoryType.Expense);
}

function getIcon(item: UpcomingItem) {
    if (item.kind === 'card') {
        const account = accountsStore.allAccountsMap[item.accountId];
        return { type: getAccountIconType(account?.iconType), id: account?.icon ?? '', color: account?.color };
    }

    const category = categoriesStore.allTransactionCategoriesMap[item.categoryId];
    return { type: getCategoryIconType(category?.iconType), id: category?.icon ?? '', color: category?.color };
}

function getNoteClass(item: UpcomingItem): string {
    const urgency = getUpcomingUrgency(item);

    if (urgency === 'late') {
        return 'home-note-over';
    } else if (urgency === 'undated') {
        return 'home-note-link';
    }

    return urgency === 'today' || urgency === 'soon' ? 'home-note-warning' : '';
}

function getDisplayWhen(item: UpcomingItem): string {
    const urgency = getUpcomingUrgency(item);

    if (urgency === 'undated') {
        return tt('Set the due day');
    } else if (urgency === 'late') {
        return item.daysUntil === -1 ? tt('Late by 1 day') : tt('format.misc.lateByDays', { count: -item.daysUntil });
    } else if (urgency === 'today') {
        return tt('Due today');
    }

    // "26 de dezembro", not "26 de Dezembro"
    const date = formatDateTimeToLongMonthDay(parseDateTimeFromUnixTime(item.dueUnixTime))
        .replace(/ de \p{Lu}/u, part => part.toLocaleLowerCase());

    if (urgency === 'soon') {
        return item.daysUntil === 1 ? tt('format.misc.dueTomorrow', { date }) : tt('format.misc.dueInDays', { count: item.daysUntil, date });
    }

    return date;
}
</script>
