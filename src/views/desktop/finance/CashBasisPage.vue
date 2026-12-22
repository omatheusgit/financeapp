<template>
    <main-page-layout no-navbar>
        <template #content>
            <v-row class="match-height">
                <v-col cols="12">
                    <v-card>
                        <template #title>
                            <div class="title-and-toolbar d-flex align-center flex-wrap">
                                <span>{{ tt('Cash and accrual') }}</span>
                                <v-btn density="compact" color="default" variant="text" class="ms-2"
                                       :aria-label="tt('Refresh')" :icon="true" :disabled="loading"
                                       :loading="loading" @click="reload">
                                    <template #loader>
                                        <v-progress-circular indeterminate size="20"/>
                                    </template>
                                    <v-icon :icon="mdiRefresh" size="24" />
                                    <v-tooltip activator="parent">{{ tt('Refresh') }}</v-tooltip>
                                </v-btn>
                            </div>
                        </template>

                        <v-card-text>
                            <div class="text-medium-emphasis mb-4">{{ tt('cashBasisPageHint') }}</div>
                            <v-alert class="mb-4" type="info" variant="tonal" v-if="data?.unconfiguredCards">
                                <router-link to="/finance/bills">{{ tt('cashBasisUnconfigured', { count: data.unconfiguredCards }) }}</router-link>
                            </v-alert>

                            <v-table density="comfortable" v-if="rows.length">
                                <thead>
                                    <tr>
                                        <th>{{ tt('Month') }}</th>
                                        <th class="text-end">{{ tt('cashBasisAccrual') }}</th>
                                        <th class="text-end">{{ tt('cashBasisCash') }}</th>
                                        <th class="text-end">{{ tt('cashBasisDifference') }}</th>
                                    </tr>
                                </thead>
                                <tbody>
                                    <tr v-for="row in rows" :key="row.year * 100 + row.month">
                                        <td>{{ monthLabel(row) }}</td>
                                        <td class="text-end">{{ formatCents(row.accrual) }}</td>
                                        <td class="text-end">{{ formatCents(row.cash) }}</td>
                                        <td class="text-end text-medium-emphasis">{{ (row.cash - row.accrual > 0 ? '+' : '') + formatCents(row.cash - row.accrual) }}</td>
                                    </tr>
                                </tbody>
                            </v-table>
                            <div class="text-caption text-medium-emphasis mt-2">{{ tt('cashBasisNextMonth') }}</div>
                        </v-card-text>
                    </v-card>
                </v-col>
            </v-row>
        </template>
    </main-page-layout>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import { useUserStore } from '@/stores/user.ts';
import { useDesktopPageStore } from '@/stores/desktopPage.ts';

import type { CashBasisResponse } from '@/models/finance_cashbasis.ts';

import services from '@/lib/services.ts';
import { parseBigDecimal } from '@/lib/numeral.ts';
import { parseDateTimeFromUnixTimeWithBrowserTimezone } from '@/lib/datetime.ts';

import { mdiRefresh } from '@mdi/js';

const { tt, formatAmountToLocalizedNumeralsWithCurrency, formatDateTimeToGregorianLikeLongYearMonth } = useI18n();

const userStore = useUserStore();
const desktopPageStore = useDesktopPageStore();

const loading = ref<boolean>(true);
const data = ref<CashBasisResponse | null>(null);

// Newest first.
const rows = computed(() => [...(data.value?.months ?? [])].reverse());

function monthLabel(m: { year: number, month: number }): string {
    const unixTime = Math.floor(new Date(m.year, m.month - 1, 1).getTime() / 1000);
    return formatDateTimeToGregorianLikeLongYearMonth(parseDateTimeFromUnixTimeWithBrowserTimezone(unixTime));
}

function formatCents(cents: number): string {
    return formatAmountToLocalizedNumeralsWithCurrency(parseBigDecimal(cents), data.value?.currency || userStore.currentUserDefaultCurrency);
}

function reload(): void {
    loading.value = true;

    services.getCashBasis(6).then(response => {
        data.value = response.data?.result ?? null;
    }).catch(error => {
        const e = error as { response?: { data?: { errorMessage?: string } }, processed?: boolean };

        if (e?.response?.data?.errorMessage) {
            desktopPageStore.addErrorToast({ error: e.response.data as never });
        } else if (!e?.processed) {
            desktopPageStore.addErrorToast('Unable to retrieve cash and accrual');
        }
    }).finally(() => {
        loading.value = false;
    });
}

onMounted(() => {
    reload();
});
</script>
