<template>
    <f7-page ptr @ptr:refresh="reload">
        <f7-navbar>
            <f7-nav-left :back-link="tt('Back')"></f7-nav-left>
            <f7-nav-title :title="tt('Banks and cards')"></f7-nav-title>
            <f7-nav-right>
                <screen-help path="/finance/net-worth" />
            </f7-nav-right>
        </f7-navbar>

        <section-tabs current="/finance/net-worth" />

        <template #fixed>
            <main-tab-bar active="menu" />
        </template>

        <f7-block strong inset class="networth-summary margin-vertical-half" data-tour="summaries" :class="{ 'skeleton-text': loading && !data }" v-if="loading || data">
            <div class="networth-label">{{ tt('Net worth') }}</div>
            <div class="networth-value" :class="{ 'finance-text-over': data && data.netWorth < 0 }">{{ data ? formatCents(data.netWorth) : '0000,00' }}</div>
            <net-worth-split :available="formatCents(split.available)" :locked="formatCents(split.locked)" v-if="split" />
            <div class="networth-parts">
                <div>
                    <div class="networth-label">{{ tt('netWorthAssets') }}</div>
                    <strong>{{ data ? formatCents(data.assets) : '0000,00' }}</strong>
                </div>
                <div>
                    <div class="networth-label">{{ tt('netWorthLiabilities') }}</div>
                    <strong>{{ data ? formatCents(Math.abs(data.liabilities)) : '0000,00' }}</strong>
                </div>
            </div>
            <div class="networth-label margin-top-half" v-if="estimatedYield > 0">{{ tt('format.misc.netWorthSavingsEstimate', { amount: formatCents(estimatedYield) }) }}</div>
        </f7-block>

        <f7-block-title>{{ tt('netWorthByKind') }}</f7-block-title>
        <f7-list strong inset dividers class="margin-vertical-half" :class="{ 'skeleton-text': loading && !data }">
            <template v-if="loading && !data">
                <f7-list-item aria-hidden="true" title="Account kind" after="0000,00" :key="index" v-for="index in 3" />
            </template>
            <f7-list-item :key="g.category" :title="getCategoryName(g.category)" v-for="g in data?.groups ?? []">
                <template #after><span :class="{ 'finance-text-over': g.total < 0 }">{{ formatCents(g.total) }}</span></template>
            </f7-list-item>
        </f7-list>

        <f7-block-title>{{ tt('netWorthByMonth') }}</f7-block-title>
        <f7-list strong inset dividers class="margin-vertical-half" :class="{ 'skeleton-text': loading && !data }">
            <template v-if="loading && !data">
                <f7-list-item aria-hidden="true" title="Month of year" after="0000,00" :key="index" v-for="index in 6" />
            </template>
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
import ScreenHelp from '@/components/mobile/ScreenHelp.vue';
import MainTabBar from '@/components/mobile/MainTabBar.vue';
import SectionTabs from '@/components/mobile/SectionTabs.vue';
import NetWorthSplit from '@/components/mobile/NetWorthSplit.vue';
import { ref, computed } from 'vue';

import { useMobileFinancePage } from './financePageHelpers.ts';
import { useEstimatedSavingsYield } from '@/views/base/finance/estimatedSavingsYield.ts';

import { AccountCategory } from '@/core/account.ts';
import type { NetWorthResponse } from '@/models/finance_networth.ts';

import services from '@/lib/services.ts';
import { parseDateTimeFromUnixTimeWithBrowserTimezone } from '@/lib/datetime.ts';
import { buildNetWorthRows, getNetWorthSplit } from '@/lib/finance/networth.ts';
import { useI18n } from '@/locales/helpers.ts';

const { formatDateTimeToGregorianLikeLongYearMonth } = useI18n();
const { tt, formatCents, handleError } = useMobileFinancePage();

const loading = ref<boolean>(true);
const data = ref<NetWorthResponse | null>(null);

const { estimatedYield, loadEstimatedYield } = useEstimatedSavingsYield(() => data.value?.currency);
const split = computed(() => getNetWorthSplit(data.value));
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
.networth-label {
    font-size: 13px;
    color: var(--f7-list-item-footer-text-color);
}

.networth-value {
    font-size: 32px;
    line-height: 38px;
    font-weight: 700;
    overflow-wrap: anywhere;
}

.networth-parts {
    display: flex;
    flex-wrap: wrap;
    gap: 8px 24px;
    margin-top: 6px;
    color: var(--f7-text-color);
}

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
