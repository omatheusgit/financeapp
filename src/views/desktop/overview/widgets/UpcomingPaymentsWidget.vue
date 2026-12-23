<template>
    <v-card class="overview-widget overview-widget--list upcoming-widget h-100" :class="{ disabled: loading }">
        <template #title>
            <overview-widget-header :title="title || tt('Bills coming due')" :icon="mdiCalendarClockOutline">
                <v-btn density="compact" variant="text" size="small" class="text-none" color="primary"
                       to="/finance/bills" :disabled="editing">{{ tt('See all') }}</v-btn>
            </overview-widget-header>
        </template>

        <v-card-text class="overview-widget__body overview-widget__list-body">
            <v-list class="py-0" density="compact" v-if="visibleItems.length">
                <v-list-item class="overview-widget__list-item" :key="index" :title="item.name"
                             to="/finance/bills" v-for="(item, index) in visibleItems">
                    <template #prepend>
                        <span class="overview-widget__item-icon" :class="`ebk-tone--${getTone(item)}`">
                            <ItemIcon size="22px" :icon-type="getIcon(item).type" :icon-id="getIcon(item).id" :color="getIcon(item).color" />
                        </span>
                    </template>
                    <template #append>
                        <span class="overview-widget__list-amount overview-widget__amount text-expense">{{ getDisplayAmount(item) }}</span>
                    </template>
                    <div class="text-truncate text-body-small" :class="`upcoming-widget__when-${getUpcomingUrgency(item)}`">{{ getDisplayWhen(item) }}</div>
                </v-list-item>
            </v-list>

            <div v-if="loading && !store.loaded">
                <v-skeleton-loader class="skeleton-no-margin mx-2 py-3" type="text" :key="idx" :loading="true" v-for="idx in 3"></v-skeleton-loader>
            </div>
            <div class="overview-widget__empty" v-else-if="!store.items.length">
                <v-icon :icon="mdiCalendarClockOutline" size="32" />
                <span>{{ store.loadFailed ? tt('Unable to retrieve upcoming bills') : tt('Nothing due in the next days') }}</span>
                <v-btn size="small" variant="tonal" color="primary" class="text-none" to="/finance/bills" :disabled="editing"
                       v-if="!store.loadFailed">{{ tt('Add a bill') }}</v-btn>
            </div>
        </v-card-text>
    </v-card>
</template>

<script setup lang="ts">
import OverviewWidgetHeader from './OverviewWidgetHeader.vue';

import { computed } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import { useSettingsStore } from '@/stores/setting.ts';
import { useAccountsStore } from '@/stores/account.ts';
import { useTransactionCategoriesStore } from '@/stores/transactionCategory.ts';
import { useFinanceUpcomingStore } from '@/stores/financeUpcoming.ts';

import { CategoryType } from '@/core/category.ts';
import { DISPLAY_HIDDEN_AMOUNT } from '@/consts/numeral.ts';

import type { UpcomingItem } from '@/models/finance_forecast.ts';

import { parseBigDecimal } from '@/lib/numeral.ts';
import { parseDateTimeFromUnixTime } from '@/lib/datetime.ts';
import { getAccountIconType, getCategoryIconType } from '@/lib/icon.ts';
import { getAccountTone, getCategoryTone } from '@/lib/tone.ts';
import { getUpcomingUrgency } from '@/lib/finance/upcoming.ts';
import { useOverviewItemLimit } from '@/lib/overview_fit.ts';

import { mdiCalendarClockOutline } from '@mdi/js';

const props = defineProps<{
    loading: boolean;
    editing?: boolean;
    title?: string;
    itemCount: number;
}>();

const { tt, formatDateTimeToLongMonthDay, formatAmountToLocalizedNumeralsWithCurrency } = useI18n();

const settingsStore = useSettingsStore();
const accountsStore = useAccountsStore();
const categoriesStore = useTransactionCategoriesStore();
const store = useFinanceUpcomingStore();

const limit = useOverviewItemLimit(() => props.itemCount || 5, 52, 72);
const visibleItems = computed<UpcomingItem[]>(() => store.items.slice(0, limit.value));

function getTone(item: UpcomingItem): string {
    return item.kind === 'card' ? getAccountTone() : getCategoryTone(CategoryType.Expense);
}

// The bank of a card, otherwise the category of what is paid.
function getIcon(item: UpcomingItem) {
    if (item.kind === 'card') {
        const account = accountsStore.allAccountsMap[item.accountId];
        return { type: getAccountIconType(account?.iconType), id: account?.icon ?? '', color: account?.color };
    }

    const category = categoriesStore.allTransactionCategoriesMap[item.categoryId];
    return { type: getCategoryIconType(category?.iconType), id: category?.icon ?? '', color: category?.color };
}

function getDisplayAmount(item: UpcomingItem): string {
    const amount = settingsStore.appSettings.showAmountInHomePage ? parseBigDecimal(item.amount) : DISPLAY_HIDDEN_AMOUNT;
    return formatAmountToLocalizedNumeralsWithCurrency(amount, item.currency);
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

    const date = formatDateTimeToLongMonthDay(parseDateTimeFromUnixTime(item.dueUnixTime));

    if (urgency === 'soon') {
        return item.daysUntil === 1 ? tt('format.misc.dueTomorrow', { date }) : tt('format.misc.dueInDays', { count: item.daysUntil, date });
    }

    return date;
}
</script>

<style scoped>
.upcoming-widget__when-late {
    color: rgb(var(--v-theme-error));
}

.upcoming-widget__when-today,
.upcoming-widget__when-soon {
    color: #8a5a00;
}

.v-theme--dark .upcoming-widget__when-today,
.v-theme--dark .upcoming-widget__when-soon {
    color: #f2b134;
}

.upcoming-widget__when-later {
    opacity: 0.7;
}

.upcoming-widget__when-undated {
    color: rgb(var(--v-theme-primary));
}
</style>
