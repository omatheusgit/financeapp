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
            <v-row class="mb-0" data-tour="summaries">
                <v-col cols="12" sm="4" :key="summary.title" v-for="summary in summaries">
                    <v-card class="h-100">
                        <v-card-text>
                            <div class="text-body-medium text-medium-emphasis">{{ tt(summary.title) }}</div>
                            <v-skeleton-loader class="skeleton-no-margin my-2" width="120px" type="text" :loading="true"
                                               v-if="loading && !data"></v-skeleton-loader>
                            <div class="networth-amount text-truncate" :class="{ 'text-error': summary.negative }" v-else>{{ summary.amount }}</div>
                            <net-worth-split :available="formatCents(split.available)" :locked="formatCents(split.locked)"
                                             v-if="summary.title === 'Net worth' && split" />
                        </v-card-text>
                    </v-card>
                </v-col>
            </v-row>

            <div class="text-caption text-medium-emphasis mt-2" v-if="estimatedYield > 0">
                {{ tt('format.misc.netWorthSavingsEstimate', { amount: formatCents(estimatedYield) }) }}
            </div>
            <div class="text-caption text-medium-emphasis mt-2" v-if="data?.skippedCurrencies?.length">{{ tt('limitsOtherCurrencyExcluded') }}</div>

            <v-row class="match-height mt-4">
                <v-col cols="12" md="5">
                    <v-card>
                        <v-card-text>
                            <h2 class="text-subtitle-1 mb-2">{{ tt('netWorthByKind') }}</h2>
                            <v-skeleton-loader class="skeleton-no-margin" type="text@3" :loading="true"
                                               v-if="loading && !data"></v-skeleton-loader>
                            <v-table density="compact" v-else>
                                <tbody>
                                    <tr v-for="g in data?.groups ?? []" :key="g.category">
                                        <td>{{ getCategoryName(g.category) }} <span class="text-medium-emphasis">({{ g.accounts }})</span></td>
                                        <td class="text-end" :class="{ 'text-error': g.total < 0 }">{{ formatCents(g.total) }}</td>
                                    </tr>
                                </tbody>
                            </v-table>
                        </v-card-text>
                    </v-card>
                </v-col>
                <v-col cols="12" md="7">
                    <v-card>
                        <v-card-text>
                            <h2 class="text-subtitle-1 mb-2">{{ tt('netWorthByMonth') }}</h2>
                            <v-skeleton-loader class="skeleton-no-margin" type="text@6" :loading="true"
                                               v-if="loading && !data"></v-skeleton-loader>
                            <v-table density="compact" v-else>
                                <tbody>
                                    <tr v-for="row in rows" :key="row.year * 100 + row.month">
                                        <td class="networth-month">{{ monthLabel(row) }}</td>
                                        <td class="networth-bar-cell">
                                            <div class="networth-bar" :class="{ 'networth-bar-negative': row.netWorth < 0 }" :style="{ width: row.barPercent + '%' }"></div>
                                        </td>
                                        <td class="text-end text-no-wrap">{{ formatCents(row.netWorth) }}</td>
                                        <td class="text-end text-no-wrap text-medium-emphasis">{{ row.change === null ? '' : (row.change > 0 ? '+' : '') + formatCents(row.change) }}</td>
                                    </tr>
                                </tbody>
                            </v-table>
                        </v-card-text>
                    </v-card>
                </v-col>
            </v-row>

            <div class="text-caption text-medium-emphasis mt-4">{{ tt('netWorthPageHint') }}</div>
        </template>
    </main-page-layout>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue';

import NetWorthSplit from '@/components/desktop/NetWorthSplit.vue';

import { useI18n } from '@/locales/helpers.ts';

import { useEstimatedSavingsYield } from '@/views/base/finance/estimatedSavingsYield.ts';

import { useUserStore } from '@/stores/user.ts';
import { useDesktopPageStore } from '@/stores/desktopPage.ts';

import { AccountCategory } from '@/core/account.ts';
import type { NetWorthResponse } from '@/models/finance_networth.ts';

import services from '@/lib/services.ts';
import { parseBigDecimal } from '@/lib/numeral.ts';
import { parseDateTimeFromUnixTimeWithBrowserTimezone } from '@/lib/datetime.ts';
import { buildNetWorthRows, getNetWorthSplit } from '@/lib/finance/networth.ts';

import { mdiRefresh } from '@mdi/js';

const { tt, formatAmountToLocalizedNumeralsWithCurrency, formatDateTimeToGregorianLikeLongYearMonth } = useI18n();

const userStore = useUserStore();
const desktopPageStore = useDesktopPageStore();

const loading = ref<boolean>(true);
const data = ref<NetWorthResponse | null>(null);

const { estimatedYield, loadEstimatedYield } = useEstimatedSavingsYield(() => data.value?.currency);
const rows = computed(() => buildNetWorthRows(data.value?.history ?? []));
const split = computed(() => getNetWorthSplit(data.value));
const summaries = computed(() => {
    const value = data.value;

    return [
        { title: 'Net worth', amount: value ? formatCents(value.netWorth) : '', negative: !!value && value.netWorth < 0 },
        { title: 'netWorthAssets', amount: value ? formatCents(value.assets) : '', negative: false },
        { title: 'netWorthLiabilities', amount: value ? formatCents(Math.abs(value.liabilities)) : '', negative: false }
    ];
});

function getCategoryName(category: number): string {
    const found = AccountCategory.valueOf(category);
    return found ? tt(found.name) : String(category);
}

function monthLabel(m: { year: number, month: number }): string {
    const unixTime = Math.floor(new Date(m.year, m.month - 1, 1).getTime() / 1000);
    return formatDateTimeToGregorianLikeLongYearMonth(parseDateTimeFromUnixTimeWithBrowserTimezone(unixTime));
}

function formatCents(cents: number): string {
    return formatAmountToLocalizedNumeralsWithCurrency(parseBigDecimal(cents), data.value?.currency || userStore.currentUserDefaultCurrency);
}

function reload(): void {
    loading.value = true;
    loadEstimatedYield();

    services.getNetWorth(12).then(response => {
        data.value = response.data?.result ?? null;
    }).catch(error => {
        const e = error as { response?: { data?: { errorMessage?: string } }, processed?: boolean };

        if (e?.response?.data?.errorMessage) {
            desktopPageStore.addErrorToast({ error: e.response.data as never });
        } else if (!e?.processed) {
            desktopPageStore.addErrorToast('Unable to retrieve net worth');
        }
    }).finally(() => {
        loading.value = false;
    });
}

onMounted(() => {
    reload();
});
</script>

<style>
.networth-amount {
    font-size: 1.375rem;
    font-weight: 700;
    line-height: 1.75rem;
    font-variant-numeric: tabular-nums;
}

.networth-month {
    white-space: nowrap;
}

.networth-bar-cell {
    width: 30%;
}

.networth-bar {
    height: 10px;
    border-radius: 5px;
    background: rgb(var(--v-theme-primary));
}

.networth-bar-negative {
    background: rgb(var(--v-theme-error));
}
</style>
