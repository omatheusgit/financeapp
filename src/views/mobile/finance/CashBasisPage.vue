<template>
    <f7-page ptr @ptr:refresh="reload">
        <f7-navbar>
            <f7-nav-left :back-link="tt('Back')"></f7-nav-left>
            <f7-nav-title :title="tt('Reports')"></f7-nav-title>
        </f7-navbar>

        <section-tabs current="/finance/cash-basis" />

        <template #fixed>
            <main-tab-bar active="more" />
        </template>

        <f7-block class="margin-vertical-half text-color-gray finance-page-hint">{{ tt('cashBasisPageHint') }}</f7-block>
        <f7-block class="margin-vertical-half" v-if="data?.unconfiguredCards">
            <a href="/finance/bills">{{ tt('cashBasisUnconfigured', { count: data.unconfiguredCards }) }}</a>
        </f7-block>

        <f7-list strong inset dividers class="margin-vertical-half" :class="{ 'skeleton-text': loading && !data }">
            <f7-list-item :key="row.year * 100 + row.month" :title="monthLabel(row)" v-for="row in rows">
                <template #footer>
                    <div>{{ tt('cashBasisAccrual') }}: {{ formatCents(row.accrual) }}</div>
                    <div>{{ tt('cashBasisCash') }}: {{ formatCents(row.cash) }}</div>
                </template>
                <template #after>
                    <span class="text-color-gray">{{ (row.cash - row.accrual > 0 ? '+' : '') + formatCents(row.cash - row.accrual) }}</span>
                </template>
            </f7-list-item>
        </f7-list>

        <f7-block class="margin-vertical-half text-color-gray finance-page-hint">{{ tt('cashBasisNextMonth') }}</f7-block>
    </f7-page>
</template>

<script setup lang="ts">
import MainTabBar from '@/components/mobile/MainTabBar.vue';
import SectionTabs from '@/components/mobile/SectionTabs.vue';
import { ref, computed } from 'vue';

import { useMobileFinancePage } from './financePageHelpers.ts';
import { useI18n } from '@/locales/helpers.ts';

import type { CashBasisResponse } from '@/models/finance_cashbasis.ts';

import services from '@/lib/services.ts';
import { parseDateTimeFromUnixTimeWithBrowserTimezone } from '@/lib/datetime.ts';

const { formatDateTimeToGregorianLikeLongYearMonth } = useI18n();
const { tt, formatCents, handleError } = useMobileFinancePage();

const loading = ref<boolean>(true);
const data = ref<CashBasisResponse | null>(null);

const rows = computed(() => [...(data.value?.months ?? [])].reverse());

function monthLabel(m: { year: number, month: number }): string {
    const unixTime = Math.floor(new Date(m.year, m.month - 1, 1).getTime() / 1000);
    return formatDateTimeToGregorianLikeLongYearMonth(parseDateTimeFromUnixTimeWithBrowserTimezone(unixTime));
}

function reload(done?: () => void): void {
    loading.value = true;

    services.getCashBasis(6).then(response => {
        data.value = response.data?.result ?? null;
    }).catch(error => {
        handleError(error, 'Unable to retrieve cash and accrual');
    }).finally(() => {
        loading.value = false;
        done?.();
    });
}

reload();
</script>
