<template>
    <f7-page ptr @ptr:refresh="reload">
        <f7-navbar>
            <f7-nav-left :back-link="tt('Back')"></f7-nav-left>
            <f7-nav-title :title="tt('Reports')"></f7-nav-title>
            <f7-nav-right>
                <screen-help path="/finance/projection" />
            </f7-nav-right>
        </f7-navbar>

        <section-tabs current="/finance/projection" />

        <template #fixed>
            <main-tab-bar active="menu" />
        </template>

        <f7-block class="margin-vertical-half text-color-gray finance-page-hint" v-if="data && !data.hasHistory">{{ tt('projectionNoHistory') }}</f7-block>
        <f7-block class="margin-vertical-half" v-if="data?.unscheduledCardDebt">
            <f7-link href="/finance/bills">{{ tt('projectionCardDebt', { amount: formatCents(data.unscheduledCardDebt) }) }}</f7-link>
        </f7-block>
        <f7-block class="margin-vertical-half finance-text-over" v-if="firstNegative >= 0">
            {{ tt('projectionNegative', { month: monthLabel(rows[firstNegative]!) }) }}
        </f7-block>

        <f7-block strong inset aria-hidden="true" class="projection-skeleton margin-vertical-half skeleton-text" v-if="loading && !data">
            <div>Money today</div>
            <div class="text-h5">0000,00</div>
            <div class="margin-top-half">Lowest balance: 0000,00</div>
        </f7-block>
        <f7-block strong inset class="margin-vertical-half" data-tour="summaries" v-if="data">
            <div class="text-color-gray">{{ tt('projectionStart') }}</div>
            <div class="text-h5">{{ formatCents(data.startBalance) }}</div>
            <div class="text-color-gray margin-top-half">{{ tt('projectionLowest') }}: <span :class="{ 'finance-text-over': lowest < 0 }">{{ formatCents(lowest) }}</span></div>
        </f7-block>

        <f7-list strong inset dividers class="projection-list margin-vertical-half" :class="{ 'skeleton-text': loading && !rows.length }">
            <template v-if="loading && !rows.length">
                <f7-list-item aria-hidden="true" class="projection-skeleton" title="Month name" after="0000,00"
                              footer="Inflows: 0000,00 · Outflows: 0000,00" :key="index" v-for="index in 3" />
            </template>
            <f7-list-item :key="row.year * 100 + row.month" :title="monthLabel(row)" v-for="row in rows">
                <template #after>
                    <span :class="{ 'finance-text-over': row.adjustedEndBalance < 0 }">{{ formatCents(row.adjustedEndBalance) }}</span>
                </template>
                <template #footer>
                    <div>{{ tt('projectionIncome') }}: <span class="text-income">{{ formatCents(row.income) }}</span></div>
                    <div>{{ tt('projectionCommitments') }}: <span class="text-expense">{{ formatCents(row.bills + row.statements + row.installments) }}</span></div>
                    <div>{{ tt('projectionVariable') }}: <span class="text-expense">{{ formatCents(row.variable) }}</span></div>
                    <div v-if="row.extra">{{ tt('projectionWhatIf') }}: {{ formatCents(row.extra) }}</div>
                </template>
            </f7-list-item>
        </f7-list>

        <f7-block class="margin-vertical-half text-color-gray finance-page-hint" v-if="data">{{ tt('projectionVariableHint', { amount: formatCents(data.variableEstimate) }) }}</f7-block>
        <f7-block class="margin-vertical-half text-color-gray finance-page-hint">{{ tt('projectionPageHint') }}</f7-block>

        <f7-block-title>{{ tt('projectionWhatIf') }}</f7-block-title>
        <f7-block class="margin-vertical-half text-color-gray finance-page-hint">{{ tt('projectionWhatIfHint') }}</f7-block>
        <f7-list strong inset dividers class="margin-vertical-half">
            <f7-list-input type="text" :label="tt('Description')" :value="form.label" @input="form.label = $event.target.value" />
            <f7-list-input type="select" :value="form.direction" @change="form.direction = Number($event.target.value)">
                <option :value="1">{{ tt('projectionMoneyIn') }}</option>
                <option :value="-1">{{ tt('projectionMoneyOut') }}</option>
            </f7-list-input>
            <f7-list-input type="text" inputmode="decimal" :label="tt('Amount')" :value="form.amountText" @input="form.amountText = $event.target.value" />
            <f7-list-input type="select" :value="form.monthIndex" @change="form.monthIndex = Number($event.target.value)">
                <option :value="index" :key="index" v-for="(row, index) in rows">{{ monthLabel(row) }}</option>
            </f7-list-input>
            <f7-list-item checkbox :title="tt('projectionRecurring')" :checked="form.recurring" @change="form.recurring = $event.target.checked"></f7-list-item>
        </f7-list>
        <f7-block class="margin-vertical-half">
            <f7-button fill :disabled="!canAdd" :text="tt('Add')" @click="addWhatIf"></f7-button>
        </f7-block>

        <f7-list strong inset dividers class="margin-vertical-half" v-if="whatIfs.length">
            <f7-list-item swipeout :key="w.id" :title="w.label || tt('projectionWhatIf')" :after="formatCents(w.amount)" v-for="w in whatIfs">
                <f7-swipeout-actions right>
                    <f7-swipeout-button color="red" :text="tt('Delete')" @click="removeWhatIf(w.id)"></f7-swipeout-button>
                </f7-swipeout-actions>
            </f7-list-item>
        </f7-list>
    </f7-page>
</template>

<script setup lang="ts">
import ScreenHelp from '@/components/mobile/ScreenHelp.vue';
import MainTabBar from '@/components/mobile/MainTabBar.vue';
import SectionTabs from '@/components/mobile/SectionTabs.vue';
import { ref, computed } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import { useMobileFinancePage } from './financePageHelpers.ts';

import type { ProjectionResponse } from '@/models/finance_forecast.ts';

import services from '@/lib/services.ts';
import { parseDateTimeFromUnixTimeWithBrowserTimezone } from '@/lib/datetime.ts';
import { parseAmountTextToCents } from '@/lib/finance_amount_text.ts';
import { type WhatIf, type ProjectionRow, applyWhatIfs, getFirstNegativeMonthIndex, getLowestBalance } from '@/lib/finance/projection.ts';

const { formatDateTimeToGregorianLikeLongYearMonth } = useI18n();
const { tt, formatCents, handleError } = useMobileFinancePage();

const loading = ref<boolean>(true);
const data = ref<ProjectionResponse | null>(null);
const whatIfs = ref<WhatIf[]>([]);
let nextId = 1;

const form = ref({ label: '', direction: -1, amountText: '', monthIndex: 0, recurring: false });

const rows = computed<ProjectionRow[]>(() => data.value ? applyWhatIfs(data.value.months, data.value.startBalance, whatIfs.value) : []);
const firstNegative = computed<number>(() => getFirstNegativeMonthIndex(rows.value));
const lowest = computed<number>(() => getLowestBalance(rows.value, data.value?.startBalance ?? 0));
const canAdd = computed<boolean>(() => !!parseAmountTextToCents(form.value.amountText));

function monthLabel(m: { year: number, month: number }): string {
    const unixTime = Math.floor(new Date(m.year, m.month - 1, 1).getTime() / 1000);
    return formatDateTimeToGregorianLikeLongYearMonth(parseDateTimeFromUnixTimeWithBrowserTimezone(unixTime));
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

function reload(done?: () => void): void {
    loading.value = true;

    services.getProjection(6).then(response => {
        data.value = response.data?.result ?? null;
    }).catch(error => {
        handleError(error, 'Unable to retrieve projection');
    }).finally(() => {
        loading.value = false;
        done?.();
    });
}

reload();
</script>
