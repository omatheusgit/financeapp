<template>
    <f7-page ptr @ptr:refresh="reload">
        <f7-navbar>
            <f7-nav-left :back-link="tt('Back')"></f7-nav-left>
            <f7-nav-title :title="tt('Banks and cards')"></f7-nav-title>
        </f7-navbar>

        <section-tabs current="/finance/net-worth" />

        <template #fixed>
            <main-tab-bar active="more" />
        </template>

        <f7-block strong inset class="margin-vertical-half" v-if="data">
            <div class="text-color-gray">{{ tt('Net worth') }}</div>
            <div class="text-h5" :class="{ 'finance-text-over': data.netWorth < 0 }">{{ formatCents(data.netWorth) }}</div>
            <div class="text-color-gray margin-top-half">{{ tt('netWorthAssets') }}: {{ formatCents(data.assets) }}</div>
            <div class="text-color-gray">{{ tt('netWorthLiabilities') }}: {{ formatCents(Math.abs(data.liabilities)) }}</div>
            <div class="text-color-gray margin-top-half" v-if="estimatedYield > 0">{{ tt('format.misc.netWorthSavingsEstimate', { amount: formatCents(estimatedYield) }) }}</div>
        </f7-block>

        <f7-block-title>{{ tt('netWorthByKind') }}</f7-block-title>
        <f7-list strong inset dividers class="margin-vertical-half" :class="{ 'skeleton-text': loading && !data }">
            <f7-list-item :key="g.category" :title="getCategoryName(g.category)" v-for="g in data?.groups ?? []">
                <template #after><span :class="{ 'finance-text-over': g.total < 0 }">{{ formatCents(g.total) }}</span></template>
            </f7-list-item>
        </f7-list>

        <f7-block-title>{{ tt('netWorthByMonth') }}</f7-block-title>
        <f7-list strong inset dividers class="margin-vertical-half" :class="{ 'skeleton-text': loading && !data }">
            <f7-list-item :key="row.year * 100 + row.month" :title="monthLabel(row)" :after="formatCents(row.netWorth)" v-for="row in rows">
                <template #footer>
                    <div class="networth-bar" :class="{ 'networth-bar-negative': row.netWorth < 0 }" :style="{ width: row.barPercent + '%' }"></div>
                    <div class="text-color-gray" v-if="row.change !== null">{{ (row.change > 0 ? '+' : '') + formatCents(row.change) }}</div>
                </template>
            </f7-list-item>
        </f7-list>

        <f7-block class="margin-vertical-half text-color-gray finance-page-hint" v-if="data?.skippedCurrencies?.length">{{ tt('limitsOtherCurrencyExcluded') }}</f7-block>
        <f7-block class="margin-vertical-half text-color-gray finance-page-hint">{{ tt('netWorthPageHint') }}</f7-block>
    </f7-page>
</template>

<script setup lang="ts">
import MainTabBar from '@/components/mobile/MainTabBar.vue';
import SectionTabs from '@/components/mobile/SectionTabs.vue';
import { ref, computed } from 'vue';

import { useMobileFinancePage } from './financePageHelpers.ts';
import { useEstimatedSavingsYield } from '@/views/base/finance/estimatedSavingsYield.ts';

import { AccountCategory } from '@/core/account.ts';
import type { NetWorthResponse } from '@/models/finance_networth.ts';

import services from '@/lib/services.ts';
import { parseDateTimeFromUnixTimeWithBrowserTimezone } from '@/lib/datetime.ts';
import { buildNetWorthRows } from '@/lib/finance/networth.ts';
import { useI18n } from '@/locales/helpers.ts';

const { formatDateTimeToGregorianLikeLongYearMonth } = useI18n();
const { tt, formatCents, handleError } = useMobileFinancePage();

const loading = ref<boolean>(true);
const data = ref<NetWorthResponse | null>(null);

const { estimatedYield, loadEstimatedYield } = useEstimatedSavingsYield(() => data.value?.currency);
const rows = computed(() => buildNetWorthRows(data.value?.history ?? []));

function getCategoryName(category: number): string {
    const found = AccountCategory.valueOf(category);
    return found ? tt(found.name) : String(category);
}

function monthLabel(m: { year: number, month: number }): string {
    const unixTime = Math.floor(new Date(m.year, m.month - 1, 1).getTime() / 1000);
    return formatDateTimeToGregorianLikeLongYearMonth(parseDateTimeFromUnixTimeWithBrowserTimezone(unixTime));
}

function reload(done?: () => void): void {
    loading.value = true;
    loadEstimatedYield();

    services.getNetWorth(12).then(response => {
        data.value = response.data?.result ?? null;
    }).catch(error => {
        handleError(error, 'Unable to retrieve net worth');
    }).finally(() => {
        loading.value = false;
        done?.();
    });
}

reload();
</script>

<style>
.networth-bar {
    height: 8px;
    border-radius: 4px;
    margin: 4px 0;
    background: var(--f7-theme-color);
}

.networth-bar-negative {
    background: var(--f7-color-red, #e53935);
}
</style>
