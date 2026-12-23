<template>
    <f7-list strong inset dividers class="overview-widget-list category-limits-widget no-margin-top margin-bottom">
        <f7-list-item group-title v-if="showTitle">
            <small>{{ title || tt('Limits') }}</small>
        </f7-list-item>

        <f7-list-item class="skeleton-text" :key="idx" title="Category Name" after="000%"
                      v-for="idx in loading && !loaded && !items.length ? itemCount : 0"></f7-list-item>

        <f7-list-item :title="tt('Unable to retrieve limits')"
                      v-if="!loading && loadFailed && !items.length"></f7-list-item>

        <f7-list-item :title="tt('No limits for this month')"
                      v-if="!loading && loaded && !loadFailed && !items.length"></f7-list-item>

        <f7-list-item class="statistics-list-item item-no-divider" link="#" @click="openCategory(item)" :key="item.limitId" v-for="item in visibleItems">
            <template #media>
                <div class="display-flex no-padding-horizontal">
                    <div class="display-flex align-items-center statistics-icon ebk-tone-badge" :class="`ebk-tone--${getCategoryTone(CategoryType.Expense)}`">
                        <ItemIcon :icon-type="getCategoryIconType(getCategory(item.categoryId)?.iconType)"
                                  :icon-id="getCategory(item.categoryId)?.icon" :color="getCategory(item.categoryId)?.color"
                                  v-if="getCategory(item.categoryId)?.icon" />
                        <f7-icon f7="gauge" v-else></f7-icon>
                    </div>
                </div>
            </template>

            <template #title>
                <div class="category-limits-widget-title">
                    <span>
                        {{ getCategoryName(item.categoryId) }}
                        <span class="category-limits-widget-badge" :class="`category-limits-widget-badge-${getLimitAlertLevel(item)}`"
                              v-if="getLimitAlertLevel(item)">
                            {{ getLimitAlertLevel(item) === 'exceeded' ? tt('Limit exceeded') : tt('Close to the limit') }}
                        </span>
                    </span>
                    <small class="category-limits-widget-amounts"><span class="text-expense">{{ formatCents(item.spent) }}</span> / {{ formatCents(item.limit) }}</small>
                </div>
            </template>

            <template #after>
                <span :class="`category-limits-widget-level-${getLimitAlertLevel(item) === 'exceeded' ? 'over' : item.level}`">{{ formatPercent(item.percent) }}</span>
            </template>

            <template #inner-end>
                <div class="statistics-item-end">
                    <div class="statistics-percent-line">
                        <f7-progressbar :progress="getLimitProgressValue(item.percent)"
                                        :class="`category-limits-widget-bar-${getLimitAlertLevel(item) === 'exceeded' ? 'over' : item.level}`"></f7-progressbar>
                    </div>
                </div>
            </template>
        </f7-list-item>
    </f7-list>
    <category-drill-sheet-mobile ref="drillSheet" />
</template>

<script setup lang="ts">
import CategoryDrillSheetMobile from '@/components/mobile/CategoryDrillSheetMobile.vue';

import { computed, useTemplateRef } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import { useCategoryDrillBase } from '@/views/base/finance/CategoryDrillBase.ts';

import { useTransactionCategoriesStore } from '@/stores/transactionCategory.ts';
import { useUserStore } from '@/stores/user.ts';
import { useSettingsStore } from '@/stores/setting.ts';
import { useFinanceLimitStatusStore } from '@/stores/financeLimitStatus.ts';

import { DISPLAY_HIDDEN_AMOUNT } from '@/consts/numeral.ts';

import type { TransactionCategory } from '@/models/transaction_category.ts';
import type { CategoryLimitStatusItem } from '@/models/finance_limit.ts';

import { parseBigDecimal } from '@/lib/numeral.ts';
import { getCategoryIconType } from '@/lib/icon.ts';
import { CategoryType } from '@/core/category.ts';
import { getCategoryTone } from '@/lib/tone.ts';
import {
    getLimitProgressValue,
    sortLimitItemsByUrgency
} from '@/lib/finance/limits.ts';
import { getLimitAlertLevel } from '@/lib/finance_limit_alerts.ts';

const props = defineProps<{
    loading: boolean;
    title?: string;
    showTitle: boolean;
    itemCount: number;
}>();

const { tt, formatAmountToLocalizedNumeralsWithCurrency, formatPercentToLocalizedNumerals } = useI18n();

const categoriesStore = useTransactionCategoriesStore();
const userStore = useUserStore();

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

function getCategoryName(categoryId: string): string {
    return getCategory(categoryId)?.name ?? '';
}

function formatCents(cents: number): string {
    const amount = settingsStore.appSettings.showAmountInHomePage ? parseBigDecimal(cents) : DISPLAY_HIDDEN_AMOUNT;
    return formatAmountToLocalizedNumeralsWithCurrency(amount, userStore.currentUserDefaultCurrency);
}

function formatPercent(percent: number): string {
    return formatPercentToLocalizedNumerals(percent, 0, '<1');
}
</script>

<style>
.category-limits-widget .category-limits-widget-badge {
    display: inline-block;
    margin-left: 6px;
    padding: 0 7px;
    border-radius: 999px;
    font-size: 10px;
    font-weight: 600;
    line-height: 16px;
    vertical-align: middle;
}

.category-limits-widget .category-limits-widget-badge-warning {
    background: #f2b134;
    color: #2c1f00;
}

.category-limits-widget .category-limits-widget-badge-exceeded {
    background: #c62a2f;
    color: #fff;
}

.category-limits-widget .progressbar {
    height: 5px;
    border-radius: 3px;
}

.category-limits-widget .category-limits-widget-title {
    display: flex;
    flex-direction: column;
    padding-bottom: 6px;
    line-height: 1.3;
}

.category-limits-widget .category-limits-widget-amounts {
    opacity: 0.6;
}

.category-limits-widget .category-limits-widget-level-ok {
    color: #047857;
}

.category-limits-widget .category-limits-widget-level-warning {
    color: #a16207;
}

.category-limits-widget .category-limits-widget-level-over {
    color: #c62a2f;
}

.dark .category-limits-widget .category-limits-widget-level-ok {
    color: #2fc18f;
}

.dark .category-limits-widget .category-limits-widget-level-warning {
    color: #f2b134;
}

.dark .category-limits-widget .category-limits-widget-level-over {
    color: #ff6369;
}

.category-limits-widget .category-limits-widget-bar-ok {
    --f7-progressbar-progress-color: #0b7a8f;
}

.dark .category-limits-widget .category-limits-widget-bar-ok {
    --f7-progressbar-progress-color: #4cc3d9;
}

.category-limits-widget .category-limits-widget-bar-warning {
    --f7-progressbar-progress-color: #f2b134;
}

.category-limits-widget .category-limits-widget-bar-over {
    --f7-progressbar-progress-color: #c62a2f;
}

.dark .category-limits-widget .category-limits-widget-bar-over {
    --f7-progressbar-progress-color: #ff6369;
}
</style>
