<template>
    <!-- on the home: the wrapper is always here, so the grid can take its height off the rows -->
    <div ref="box" class="maturity-notice-box">
        <v-card class="maturity-notice" role="region" :aria-label="tt('investments.notice.title')" v-if="items.length">
            <div class="maturity-notice__list">
                <div class="maturity-notice__item" :key="item.accountId" v-for="item in items">
                    <v-icon class="maturity-notice__icon" :icon="mdiCalendarClockOutline" size="20" />
                    <div class="maturity-notice__text">
                        <div class="maturity-notice__title">{{ getText(item) }}</div>
                        <div class="maturity-notice__amount">{{ getAmount(item) }}</div>
                    </div>
                    <v-btn color="primary" variant="tonal" rounded="pill" size="small" @click="dismiss(item)">{{ tt('investments.notice.dismiss') }}</v-btn>
                </div>
            </div>
            <v-btn class="maturity-notice__all" variant="text" color="primary" size="small" to="/finance/investments">
                {{ tt(hasMore ? 'investments.notice.seeAll' : 'investments.notice.open') }}
            </v-btn>
            <explain-tip :title="tt('investments.notice.title')" :text="tt('explain.investmentMaturity')" />
        </v-card>
    </div>
</template>

<script setup lang="ts">
import ExplainTip from '@/components/desktop/ExplainTip.vue';

import { onBeforeUnmount, onMounted, useTemplateRef } from 'vue';

import { useDesktopSaveUi } from '../save/ui.ts';
import { useInvestmentNotice } from '@/views/base/finance/investments/notice.ts';

import { mdiCalendarClockOutline } from '@mdi/js';

const emit = defineEmits<{ resize: [height: number] }>();

const ui = useDesktopSaveUi();
const { tt } = ui;
const { items, hasMore, reload, dismiss, getText, getAmount } = useInvestmentNotice(ui);

const box = useTemplateRef<HTMLElement>('box');

const observer = new ResizeObserver(() => emit('resize', box.value?.offsetHeight ?? 0));

onMounted(() => {
    if (box.value) {
        observer.observe(box.value);
    }

    reload();
});
onBeforeUnmount(() => observer.disconnect());

defineExpose({ reload });
</script>

<style scoped>
/* padding, not margin, so the measured height includes the gap to the grid */
.maturity-notice-box:has(.maturity-notice) {
    padding-block-end: 16px;
}

.maturity-notice {
    display: flex;
    align-items: center;
    gap: 16px;
    padding: 8px 16px;
}

.maturity-notice__list {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 420px), 1fr));
    gap: 8px 32px;
    flex: 1 1 auto;
    min-width: 0;
}

.maturity-notice__item {
    display: flex;
    align-items: center;
    gap: 8px;
    min-width: 0;
}

.maturity-notice__icon {
    flex: none;
    color: rgb(var(--v-theme-primary));
}

.maturity-notice__text {
    flex: 1 1 auto;
    min-width: 0;
    line-height: 1.3;
}

.maturity-notice__title {
    font-size: 14px;
    font-weight: 600;
    overflow-wrap: anywhere;
}

.maturity-notice__amount {
    font-size: 13px;
    font-variant-numeric: tabular-nums;
}

.maturity-notice .v-btn {
    flex: none;
    text-transform: none;
    letter-spacing: 0;
}
</style>
