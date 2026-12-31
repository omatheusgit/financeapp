<template>
    <div class="card maturity-notice" role="region" :aria-label="tt('investments.notice.title')" v-if="items.length">
        <div class="card-content card-content-padding">
            <div class="maturity-notice-header">
                <span class="maturity-notice-heading">{{ tt('investments.notice.title') }}</span>
                <explain-tip :title="tt('investments.notice.title')" :text="tt('explain.investmentMaturity')" />
            </div>

            <div class="maturity-notice-item" :key="item.accountId" v-for="item in items">
                <div class="maturity-notice-line">
                    <f7-icon f7="calendar" class="maturity-notice-icon"></f7-icon>
                    <div>
                        <div class="maturity-notice-title">{{ getText(item) }}</div>
                        <div class="maturity-notice-amount">{{ getAmount(item) }}</div>
                    </div>
                </div>
                <f7-button role="button" tonal round class="maturity-notice-button" @click="dismiss(item)">{{ tt('investments.notice.dismiss') }}</f7-button>
            </div>

            <f7-link class="maturity-notice-link" href="/finance/investments">{{ tt(hasMore ? 'investments.notice.seeAll' : 'investments.notice.open') }}</f7-link>
        </div>
    </div>
</template>

<script setup lang="ts">
import ExplainTip from '@/components/mobile/ExplainTip.vue';

import { onMounted } from 'vue';

import { useMobileSaveUi } from './financePageHelpers.ts';
import { useInvestmentNotice } from '@/views/base/finance/investments/notice.ts';

const ui = useMobileSaveUi();
const { tt } = ui;
const { items, hasMore, reload, dismiss, getText, getAmount } = useInvestmentNotice(ui);

onMounted(reload);

defineExpose({ reload });
</script>

<style>
.maturity-notice .maturity-notice-link {
    display: flex;
    align-items: center;
    min-height: 44px;
    margin-top: 4px;
}

.maturity-notice-header {
    display: flex;
    align-items: center;
    gap: 8px;
}

.maturity-notice-heading {
    font-weight: 700;
}

.maturity-notice-item {
    margin-top: 12px;
}

.maturity-notice-line {
    display: flex;
    align-items: flex-start;
    gap: 8px;
}

.maturity-notice .maturity-notice-icon {
    flex: none;
    font-size: 20px;
    color: var(--f7-theme-color);
}

.maturity-notice-title {
    font-weight: 600;
    overflow-wrap: anywhere;
}

.maturity-notice-amount {
    font-variant-numeric: tabular-nums;
}

.maturity-notice-item .maturity-notice-button.button {
    height: auto;
    min-height: 44px;
    margin-top: 8px;
    text-transform: none;
}
</style>
