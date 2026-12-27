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

        <template #page-filters>
            <v-select class="projection-horizon" density="compact" variant="outlined" hide-details
                      :items="horizonOptions" item-title="title" item-value="value"
                      :disabled="loading" v-model="horizon" @update:model-value="reload" />
        </template>

        <template #content>
            <v-row class="match-height">
                <v-col cols="12">
                    <v-card>
                        <v-card-text>
                            <div class="text-medium-emphasis mb-4" data-tour="page-hint">{{ tt('projectionPageHint') }}</div>
                            <v-alert class="mb-4" type="warning" variant="tonal" v-if="data && !data.hasHistory">{{ tt('projectionNoHistory') }}</v-alert>
                            <v-alert class="mb-4" type="info" variant="tonal" v-if="data?.unscheduledCardDebt">
                                <router-link to="/finance/bills">{{ tt('projectionCardDebt', { amount: formatCents(data.unscheduledCardDebt) }) }}</router-link>
                            </v-alert>
                            <v-alert class="mb-4" type="error" variant="tonal" v-if="firstNegative >= 0">
                                {{ tt('projectionNegative', { month: monthLabel(rows[firstNegative]!) }) }}
                            </v-alert>

                            <v-skeleton-loader class="ebk-skeleton" type="heading, table-row@6" v-if="loading && !data" />

                            <div class="projection-numbers" :class="{ 'projection-numbers--updating': loading }" :aria-busy="loading">
                            <v-row v-if="data" class="mb-2">
                                <v-col cols="12" sm="4" class="ebk-rise-item">
                                    <div class="text-caption text-medium-emphasis">{{ tt('projectionStart') }}</div>
                                    <div class="text-h6">{{ formatCents(data.startBalance) }}</div>
                                </v-col>
                                <v-col cols="12" sm="4" class="ebk-rise-item">
                                    <div class="text-caption text-medium-emphasis">{{ tt('projectionAverageIncome') }}</div>
                                    <div class="text-h6">{{ formatCents(data.averageIncome) }}</div>
                                </v-col>
                                <v-col cols="12" sm="4" class="ebk-rise-item">
                                    <div class="text-caption text-medium-emphasis">{{ tt('projectionLowest') }}</div>
                                    <div class="text-h6" :class="{ 'text-error': lowest < 0 }">{{ formatCents(lowest) }}</div>
                                </v-col>
                            </v-row>

                            <v-table density="comfortable" class="ebk-rise-item projection-table" v-if="rows.length">
                                <thead>
                                    <tr>
                                        <th>{{ tt('Month') }}</th>
                                        <th class="text-end">{{ tt('projectionIncome') }}</th>
                                        <th class="text-end">{{ tt('projectionCommitments') }}</th>
                                        <th class="text-end">{{ tt('projectionVariable') }}</th>
                                        <th class="text-end">{{ tt('projectionWhatIf') }}</th>
                                        <th class="text-end">{{ tt('projectionEndBalance') }}</th>
                                    </tr>
                                </thead>
                                <tbody>
                                    <tr v-for="row in rows" :key="row.year * 100 + row.month">
                                        <td>{{ monthLabel(row) }}</td>
                                        <td class="text-end text-income">{{ formatCents(row.income) }}</td>
                                        <td class="text-end text-expense">{{ formatCents(row.bills + row.statements + row.installments) }}</td>
                                        <td class="text-end text-expense">{{ formatCents(row.variable) }}</td>
                                        <td class="text-end">{{ row.extra ? formatCents(row.extra) : '-' }}</td>
                                        <td class="text-end font-weight-bold" :class="{ 'text-error': row.adjustedEndBalance < 0 }">{{ formatCents(row.adjustedEndBalance) }}</td>
                                    </tr>
                                </tbody>
                            </v-table>
                            </div>

                            <div class="text-caption text-medium-emphasis mt-2" v-if="data">{{ tt('projectionVariableHint', { amount: formatCents(data.variableEstimate) }) }}</div>
                            <div class="text-caption text-medium-emphasis" v-if="data?.skippedCurrencies?.length">{{ tt('limitsOtherCurrencyExcluded') }}</div>

                            <div class="text-subtitle-1 mt-6 mb-2">{{ tt('projectionWhatIf') }}</div>
                            <div class="text-medium-emphasis mb-2">{{ tt('projectionWhatIfHint') }}</div>
                            <v-row>
                                <v-col cols="12" sm="3">
                                    <v-text-field density="compact" variant="outlined" hide-details :label="tt('Description')" v-model="form.label" />
                                </v-col>
                                <v-col cols="12" sm="2">
                                    <v-select density="compact" variant="outlined" hide-details :items="directionOptions" item-title="title" item-value="value" v-model="form.direction" />
                                </v-col>
                                <v-col cols="12" sm="2">
                                    <v-text-field density="compact" variant="outlined" hide-details inputmode="decimal" :label="tt('Amount')" v-model="form.amountText" />
                                </v-col>
                                <v-col cols="12" sm="2">
                                    <v-select density="compact" variant="outlined" hide-details :items="monthOptions" item-title="title" item-value="value" v-model="form.monthIndex" />
                                </v-col>
                                <v-col cols="12" sm="3" class="d-flex align-center">
                                    <v-checkbox density="compact" hide-details :label="tt('projectionRecurring')" v-model="form.recurring" />
                                    <v-btn class="ms-2" color="primary" variant="flat" :disabled="!canAdd" @click="addWhatIf">{{ tt('Add') }}</v-btn>
                                </v-col>
                            </v-row>

                            <v-list v-if="whatIfs.length" density="compact">
                                <v-list-item v-for="w in whatIfs" :key="w.id" :title="w.label || tt('projectionWhatIf')"
                                             :subtitle="`${formatCents(w.amount)} · ${w.recurring ? tt('projectionFromMonth', { month: monthOptions[w.monthIndex]?.title ?? '' }) : (monthOptions[w.monthIndex]?.title ?? '')}`">
                                    <template #append>
                                        <v-btn density="comfortable" variant="text" :icon="true" :aria-label="tt('Delete')" @click="removeWhatIf(w.id)">
                                            <v-icon :icon="mdiDeleteOutline" />
                                        </v-btn>
                                    </template>
                                </v-list-item>
                            </v-list>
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

import type { ProjectionResponse } from '@/models/finance_forecast.ts';

import services from '@/lib/services.ts';
import { parseBigDecimal } from '@/lib/numeral.ts';
import { parseDateTimeFromUnixTimeWithBrowserTimezone } from '@/lib/datetime.ts';
import { parseAmountTextToCents } from '@/lib/finance_amount_text.ts';
import { type WhatIf, type ProjectionRow, applyWhatIfs, getFirstNegativeMonthIndex, getLowestBalance } from '@/lib/finance/projection.ts';

import { mdiRefresh, mdiDeleteOutline } from '@mdi/js';

const { tt, formatAmountToLocalizedNumeralsWithCurrency, formatDateTimeToGregorianLikeLongYearMonth } = useI18n();

const userStore = useUserStore();
const desktopPageStore = useDesktopPageStore();

const loading = ref<boolean>(true);
const horizon = ref<number>(6);
const data = ref<ProjectionResponse | null>(null);
const whatIfs = ref<WhatIf[]>([]);
let nextId = 1;

const form = ref({ label: '', direction: -1, amountText: '', monthIndex: 0, recurring: false });

const horizonOptions = computed(() => [3, 6, 12].map(n => ({ value: n, title: tt('projectionMonthsOption', { count: n }) })));
const directionOptions = computed(() => [{ value: 1, title: tt('projectionMoneyIn') }, { value: -1, title: tt('projectionMoneyOut') }]);

const rows = computed<ProjectionRow[]>(() => data.value ? applyWhatIfs(data.value.months, data.value.startBalance, whatIfs.value) : []);
const firstNegative = computed<number>(() => getFirstNegativeMonthIndex(rows.value));
const lowest = computed<number>(() => getLowestBalance(rows.value, data.value?.startBalance ?? 0));
const monthOptions = computed(() => rows.value.map((r, index) => ({ value: index, title: monthLabel(r) })));
const canAdd = computed<boolean>(() => !!parseAmountTextToCents(form.value.amountText));

function monthLabel(m: { year: number, month: number }): string {
    const unixTime = Math.floor(new Date(m.year, m.month - 1, 1).getTime() / 1000);
    return formatDateTimeToGregorianLikeLongYearMonth(parseDateTimeFromUnixTimeWithBrowserTimezone(unixTime));
}

function formatCents(cents: number): string {
    return formatAmountToLocalizedNumeralsWithCurrency(parseBigDecimal(cents), data.value?.currency || userStore.currentUserDefaultCurrency);
}

function addWhatIf(): void {
    const cents = parseAmountTextToCents(form.value.amountText);

    if (!cents) {
        return;
    }

    whatIfs.value = [...whatIfs.value, {
        id: nextId++,
        label: form.value.label.trim(),
        amount: cents * form.value.direction,
        monthIndex: form.value.monthIndex,
        recurring: form.value.recurring
    }];
    form.value = { ...form.value, label: '', amountText: '' };
}

function removeWhatIf(id: number): void {
    whatIfs.value = whatIfs.value.filter(w => w.id !== id);
}

function reload(): void {
    loading.value = true;

    services.getProjection(horizon.value).then(response => {
        data.value = response.data?.result ?? null;
        // Entries aimed at months that no longer exist are dropped.
        whatIfs.value = whatIfs.value.filter(w => w.monthIndex < (data.value?.months.length ?? 0));
    }).catch(error => {
        const e = error as { response?: { data?: { errorMessage?: string } }, processed?: boolean };

        if (e?.response?.data?.errorMessage) {
            desktopPageStore.addErrorToast({ error: e.response.data as never });
        } else if (!e?.processed) {
            desktopPageStore.addErrorToast('Unable to retrieve projection');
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
.projection-horizon {
    max-width: 180px;
}
</style>

<style scoped>
/* the table rises after the three numbers, as one block */
.projection-table {
    --ebk-step: 3;
}

/* another horizon replaces the numbers in place */
.projection-numbers--updating {
    opacity: 0.55;
}

@media (prefers-reduced-motion: no-preference) {
    .projection-numbers {
        transition: opacity 160ms ease;
    }
}
</style>
