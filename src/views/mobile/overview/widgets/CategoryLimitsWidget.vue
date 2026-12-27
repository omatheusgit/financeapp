<template>
    <overview-block class="category-limits-widget" :title="title || tt('Limits')" href="/finance/limits"
                    :link-text="tt('See all')" :loading="loading && !loaded">
        <a href="#" class="home-row" :key="item.limitId" :style="{ '--ebk-bar': Math.min(index, 4) }"
           v-for="(item, index) in visibleItems" @click.prevent="openCategory(item)">
            <span class="ebk-tone-badge" :class="`ebk-tone--${getCategoryTone(CategoryType.Expense)}`">
                <ItemIcon :icon-type="getCategoryIconType(getCategory(item.categoryId)?.iconType)"
                          :icon-id="getCategory(item.categoryId)?.icon" :color="getCategory(item.categoryId)?.color"
                          v-if="getCategory(item.categoryId)?.icon" />
                <f7-icon f7="gauge" v-else></f7-icon>
            </span>
            <div class="home-row-main home-limit">
                <div class="home-limit-head">
                    <span class="home-row-name">{{ getCategory(item.categoryId)?.name ?? '' }}</span>
                    <span class="home-limit-state" :class="{ 'home-note-over': item.remaining < 0, 'home-note-warning': item.remaining >= 0 && getLimitAlertLevel(item) }">
                        {{ item.remaining < 0 ? tt('format.misc.limitOverBy', { amount: formatCents(-item.remaining) }) : tt('format.misc.limitRemaining', { amount: formatCents(item.remaining) }) }}
                    </span>
                </div>
                <f7-progressbar :progress="getLimitProgressValue(item.percent)"
                                :class="`home-limit-bar-${getLimitAlertLevel(item) ?? 'ok'}`"></f7-progressbar>
                <div class="home-row-note">{{ tt('format.misc.limitSpentOf', { spent: formatCents(item.spent), limit: formatCents(item.limit) }) }}</div>
            </div>
        </a>
        <div class="home-empty" v-if="loaded && !items.length">
            {{ loadFailed ? tt('Unable to retrieve limits') : tt('No limits for this month') }}
        </div>
    </overview-block>
    <category-drill-sheet-mobile ref="drillSheet" />
</template>

<script setup lang="ts">
import OverviewBlock from './OverviewBlock.vue';
import CategoryDrillSheetMobile from '@/components/mobile/CategoryDrillSheetMobile.vue';

import { computed, useTemplateRef } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import { useCategoryDrillBase } from '@/views/base/finance/CategoryDrillBase.ts';
import { useHomeAmount } from './useHomeAmount.ts';

import { useTransactionCategoriesStore } from '@/stores/transactionCategory.ts';
import { useSettingsStore } from '@/stores/setting.ts';
import { useFinanceLimitStatusStore } from '@/stores/financeLimitStatus.ts';

import type { TransactionCategory } from '@/models/transaction_category.ts';
import type { CategoryLimitStatusItem } from '@/models/finance_limit.ts';

import { getCategoryIconType } from '@/lib/icon.ts';
import { CategoryType } from '@/core/category.ts';
import { getCategoryTone } from '@/lib/tone.ts';
import { getLimitProgressValue, sortLimitItemsByUrgency } from '@/lib/finance/limits.ts';
import { getLimitAlertLevel } from '@/lib/finance_limit_alerts.ts';

const props = defineProps<{
    loading: boolean;
    title?: string;
    itemCount: number;
}>();

const { tt } = useI18n();
const { formatCents } = useHomeAmount();

const categoriesStore = useTransactionCategoriesStore();
const settingsStore = useSettingsStore();
const limitStatusStore = useFinanceLimitStatusStore();

const { getLimitRequest } = useCategoryDrillBase();
const drillSheet = useTemplateRef<InstanceType<typeof CategoryDrillSheetMobile>>('drillSheet');

function openCategory(item: CategoryLimitStatusItem): void {
    drillSheet.value?.open(getLimitRequest(item, !settingsStore.appSettings.showAmountInHomePage));
}

const items = computed<CategoryLimitStatusItem[]>(() => limitStatusStore.currentMonthItems);
const loaded = computed<boolean>(() => limitStatusStore.loaded);
const loadFailed = computed<boolean>(() => limitStatusStore.loadFailed);

const visibleItems = computed<CategoryLimitStatusItem[]>(() => sortLimitItemsByUrgency(items.value).slice(0, props.itemCount || 3));

function getCategory(categoryId: string): TransactionCategory | undefined {
    return categoriesStore.allTransactionCategoriesMap[categoryId];
}
</script>

<style>
.home-limit {
    padding: 6px 0;
}

.home-limit-head {
    display: flex;
    justify-content: space-between;
    gap: 8px;
}

.home-limit-head .home-row-name {
    min-width: 0;
}

.home-limit-state {
    font-size: 13px;
    white-space: nowrap;
}

.home-limit .progressbar {
    height: 6px;
    margin: 4px 0 2px;
    border-radius: 3px;
}

.home-limit .home-limit-bar-ok {
    --f7-progressbar-progress-color: var(--f7-theme-color);
}

.home-limit .home-limit-bar-warning {
    --f7-progressbar-progress-color: #f2b134;
}

.home-limit .home-limit-bar-exceeded {
    --f7-progressbar-progress-color: var(--f7-color-red);
}

/* one bar after the other */
:root:not(.ebk-still) .page:not([data-ebk-left]) .home-limit .progressbar > span {
    animation-delay: calc(var(--ebk-bar) * 50ms);
}
</style>
