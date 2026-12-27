<template>
    <main-page-layout no-navbar>
        <template #page-actions>
            <v-btn density="compact" color="default" variant="text" class="ms-2"
                   :aria-label="tt('Refresh')" :icon="true" :disabled="loading"
                   :loading="loading" @click="reload">
                <template #loader>
                    <v-progress-circular indeterminate size="20"/>
                </template>
                <v-icon :icon="mdiRefresh" size="24" />
                <v-tooltip activator="parent">{{ tt('Refresh') }}</v-tooltip>
            </v-btn>
        </template>

        <template #content>
            <v-row class="match-height">
                <v-col cols="12">
                    <v-card>
                        <v-card-text>
                            <div class="text-medium-emphasis mb-4" data-tour="page-hint">{{ tt('subscriptionsPageHint') }}</div>

                            <v-skeleton-loader class="ebk-skeleton" type="heading, list-item-three-line@3" v-if="loading && !data" />

                            <v-row v-if="activeItems.length" class="mb-2">
                                <v-col cols="12" sm="6" class="ebk-rise-item">
                                    <div class="text-caption text-medium-emphasis">{{ tt('subscriptionsMonthlyTotal') }}</div>
                                    <div class="text-h5">{{ formatCents(data?.monthlyTotal ?? 0) }}</div>
                                </v-col>
                                <v-col cols="12" sm="6" class="ebk-rise-item">
                                    <div class="text-caption text-medium-emphasis">{{ tt('subscriptionsAnnualTotal') }}</div>
                                    <div class="text-h5">{{ formatCents(data?.annualTotal ?? 0) }}</div>
                                </v-col>
                            </v-row>

                            <EmptyState v-if="!loading && !items.length" illustration="receipt"
                                        :title="tt('subscriptionsEmpty')" :hint="tt('subscriptionsEmptyHint')" />

                            <v-list class="ebk-rise-item subscriptions-list" v-if="activeItems.length" lines="three">
                                <v-list-item v-for="item in activeItems" :key="item.name + item.categoryId">
                                    <v-list-item-title>{{ item.name }}</v-list-item-title>
                                    <v-list-item-subtitle>
                                        <div>{{ tt('subscriptionsNextCharge', { date: formatDate(item.nextTime) }) }}</div>
                                        <div v-if="item.priceChanged" class="text-warning">
                                            {{ tt('subscriptionsPriceChanged', { from: formatCents(item.previousAmount), to: formatCents(item.amount) }) }}
                                        </div>
                                        <div>{{ tt('subscriptionsCharges', { count: item.count }) }} · {{ item.fixed ? tt('subscriptionsFixedBadge') : tt('subscriptionsVariableBadge') }}</div>
                                    </v-list-item-subtitle>
                                    <template #append>
                                        <div class="text-end">
                                            <div class="text-h6 text-expense">{{ formatCents(item.amount) }}</div>
                                            <div class="text-caption text-medium-emphasis">{{ formatCents(item.annualCost) }} / {{ tt('subscriptionsAnnualTotal') }}</div>
                                        </div>
                                    </template>
                                </v-list-item>
                            </v-list>

                            <div class="ebk-rise-item subscriptions-ended" v-if="endedItems.length">
                                <div class="text-subtitle-1 mt-4">{{ tt('subscriptionsEndedTitle') }}</div>
                                <div class="text-medium-emphasis mb-2">{{ tt('subscriptionsEndedHint') }}</div>
                                <v-list lines="two">
                                    <v-list-item v-for="item in endedItems" :key="item.name + item.categoryId">
                                        <v-list-item-title>{{ item.name }}</v-list-item-title>
                                        <v-list-item-subtitle>{{ tt('subscriptionsLastCharge', { date: formatDate(item.lastTime) }) }}</v-list-item-subtitle>
                                        <template #append>
                                            <div class="text-h6 text-expense">{{ formatCents(item.amount) }}</div>
                                        </template>
                                    </v-list-item>
                                </v-list>
                            </div>
                        </v-card-text>
                    </v-card>
                </v-col>
            </v-row>
        </template>
    </main-page-layout>
</template>

<script setup lang="ts">
import EmptyState from '@/components/common/EmptyState.vue';
import { ref, computed, onMounted } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import { useUserStore } from '@/stores/user.ts';
import { useDesktopPageStore } from '@/stores/desktopPage.ts';

import type { RecurringExpenseItem, RecurringExpensesResponse } from '@/models/finance_recurring.ts';

import services from '@/lib/services.ts';
import { parseBigDecimal } from '@/lib/numeral.ts';
import { parseDateTimeFromUnixTime } from '@/lib/datetime.ts';

import { mdiRefresh } from '@mdi/js';

const { tt, formatAmountToLocalizedNumeralsWithCurrency, formatDateTimeToShortDate } = useI18n();

const userStore = useUserStore();
const desktopPageStore = useDesktopPageStore();

const loading = ref<boolean>(true);
const data = ref<RecurringExpensesResponse | null>(null);

const items = computed<RecurringExpenseItem[]>(() => data.value?.items ?? []);
const activeItems = computed<RecurringExpenseItem[]>(() => items.value.filter(i => i.status === 'active'));
const endedItems = computed<RecurringExpenseItem[]>(() => items.value.filter(i => i.status === 'ended'));

function formatCents(cents: number): string {
    return formatAmountToLocalizedNumeralsWithCurrency(parseBigDecimal(cents), data.value?.currency || userStore.currentUserDefaultCurrency);
}

// App date format and time zone, not the browser's.
function formatDate(unixTime: number): string {
    return formatDateTimeToShortDate(parseDateTimeFromUnixTime(unixTime));
}

function reload(): void {
    loading.value = true;

    services.getRecurringExpenses().then(response => {
        data.value = response.data?.result ?? null;
    }).catch(error => {
        const e = error as { response?: { data?: { errorMessage?: string } }, processed?: boolean };

        if (e?.response?.data?.errorMessage) {
            desktopPageStore.addErrorToast({ error: e.response.data as never });
        } else if (!e?.processed) {
            desktopPageStore.addErrorToast('Unable to retrieve subscriptions');
        }
    }).finally(() => {
        loading.value = false;
    });
}

onMounted(() => {
    reload();
});
</script>

<style scoped>
/* the lists rise after the totals, each as one block */
.subscriptions-list {
    --ebk-step: 1;
}

.subscriptions-ended {
    --ebk-step: 2;
}
</style>
