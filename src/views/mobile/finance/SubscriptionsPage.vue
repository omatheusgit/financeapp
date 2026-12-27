<template>
    <f7-page ptr @ptr:refresh="reload">
        <f7-navbar>
            <f7-nav-left :back-link="tt('Back')"></f7-nav-left>
            <f7-nav-title :title="tt('Bills and statements')"></f7-nav-title>
            <f7-nav-right>
                <screen-help path="/finance/subscriptions" />
            </f7-nav-right>
        </f7-navbar>

        <section-tabs current="/finance/subscriptions" />

        <template #fixed>
            <main-tab-bar active="menu" />
        </template>

        <f7-block strong inset class="margin-vertical-half" v-if="activeItems.length">
            <div class="text-color-gray">{{ tt('subscriptionsMonthlyTotal') }}</div>
            <div class="text-h5">{{ formatCents(data?.monthlyTotal ?? 0) }}</div>
            <div class="text-color-gray margin-top-half">{{ tt('subscriptionsAnnualTotal') }}: {{ formatCents(data?.annualTotal ?? 0) }}</div>
        </f7-block>

        <f7-list strong inset dividers class="subscriptions-list margin-vertical-half" :class="{ 'skeleton-text': loading && !items.length }">
            <template v-if="loading && !items.length">
                <f7-list-item aria-hidden="true" class="subscriptions-skeleton" title="Subscription name" after="0000,00"
                              footer="Next charge: 00/00/0000" :key="index" v-for="index in 3" />
            </template>
            <f7-list-item v-if="!loading && !items.length">
                <template #inner>
                    <EmptyState class="finance-empty-state" illustration="receipt" :title="tt('subscriptionsEmpty')" :hint="tt('subscriptionsEmptyHint')" />
                </template>
            </f7-list-item>
            <f7-list-item :key="item.name + item.categoryId" :title="item.name"
                          v-for="item in activeItems">
                <template #after><span class="text-expense">{{ formatCents(item.amount) }}</span></template>
                <template #footer>
                    <div>{{ tt('subscriptionsNextCharge', { date: formatDate(item.nextTime) }) }}</div>
                    <div v-if="item.priceChanged" class="finance-text-over">
                        {{ tt('subscriptionsPriceChanged', { from: formatCents(item.previousAmount), to: formatCents(item.amount) }) }}
                    </div>
                    <div class="text-color-gray">{{ tt('subscriptionsCharges', { count: item.count }) }} · {{ item.fixed ? tt('subscriptionsFixedBadge') : tt('subscriptionsVariableBadge') }}</div>
                </template>
            </f7-list-item>
        </f7-list>

        <template v-if="endedItems.length">
            <f7-block-title>{{ tt('subscriptionsEndedTitle') }}</f7-block-title>
            <f7-list strong inset dividers class="margin-vertical-half">
                <f7-list-item :key="item.name + item.categoryId" :title="item.name"
                              :footer="tt('subscriptionsLastCharge', { date: formatDate(item.lastTime) })"
                              v-for="item in endedItems">
                    <template #after><span class="text-expense">{{ formatCents(item.amount) }}</span></template>
                </f7-list-item>
            </f7-list>
            <f7-block class="margin-vertical-half text-color-gray finance-page-hint">{{ tt('subscriptionsEndedHint') }}</f7-block>
        </template>

        <f7-block class="margin-vertical-half text-color-gray finance-page-hint">{{ tt('subscriptionsPageHint') }}</f7-block>
    </f7-page>
</template>

<script setup lang="ts">
import ScreenHelp from '@/components/mobile/ScreenHelp.vue';
import MainTabBar from '@/components/mobile/MainTabBar.vue';
import SectionTabs from '@/components/mobile/SectionTabs.vue';
import EmptyState from '@/components/common/EmptyState.vue';
import { ref, computed } from 'vue';

import { useMobileFinancePage } from './financePageHelpers.ts';

import type { RecurringExpenseItem, RecurringExpensesResponse } from '@/models/finance_recurring.ts';

import services from '@/lib/services.ts';

const { tt, formatCents, formatDate, handleError } = useMobileFinancePage();

const loading = ref<boolean>(true);
const data = ref<RecurringExpensesResponse | null>(null);

const items = computed<RecurringExpenseItem[]>(() => data.value?.items ?? []);
const activeItems = computed<RecurringExpenseItem[]>(() => items.value.filter(i => i.status === 'active'));
const endedItems = computed<RecurringExpenseItem[]>(() => items.value.filter(i => i.status === 'ended'));

function reload(done?: () => void): void {
    loading.value = true;

    services.getRecurringExpenses().then(response => {
        data.value = response.data?.result ?? null;
    }).catch(error => {
        handleError(error, 'Unable to retrieve subscriptions');
    }).finally(() => {
        loading.value = false;
        done?.();
    });
}

reload();
</script>
