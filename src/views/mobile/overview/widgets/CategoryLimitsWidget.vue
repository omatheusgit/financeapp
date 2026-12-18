<template>
    <f7-list strong inset dividers class="overview-widget-list category-limits-widget no-margin-top margin-bottom">
        <f7-list-item group-title v-if="showTitle">
            <small>{{ title || tt('Limits') }}</small>
        </f7-list-item>

        <f7-list-item class="skeleton-text" :key="idx" title="Category Name" after="000%"
                      v-for="idx in (loading || loadingLimits) && !items.length ? itemCount : 0"></f7-list-item>

        <f7-list-item :title="tt('No limits for this month')"
                      v-if="!loading && !loadingLimits && !items.length"></f7-list-item>

        <f7-list-item class="statistics-list-item item-no-divider" :key="item.limitId" v-for="item in visibleItems">
            <template #media>
                <div class="display-flex no-padding-horizontal">
                    <div class="display-flex align-items-center statistics-icon">
                        <ItemIcon :icon-type="getCategoryIconType(getCategory(item.categoryId)?.iconType)"
                                  :icon-id="getCategory(item.categoryId)?.icon" :color="getCategory(item.categoryId)?.color"
                                  v-if="getCategory(item.categoryId)?.icon" />
                        <f7-icon f7="gauge" v-else></f7-icon>
                    </div>
                </div>
            </template>

            <template #title>
                <div class="category-limits-widget-title">
                    <span>{{ getCategoryName(item.categoryId) }}</span>
                    <small class="category-limits-widget-amounts">{{ formatCents(item.spent) }} / {{ formatCents(item.limit) }}</small>
                </div>
            </template>

            <template #after>
                <span :class="`category-limits-widget-level-${item.level}`">{{ formatPercent(item.percent) }}</span>
            </template>

            <template #inner-end>
                <div class="statistics-item-end">
                    <div class="statistics-percent-line">
                        <f7-progressbar :progress="getLimitProgressValue(item.percent)"
                                        :class="`category-limits-widget-bar-${item.level}`"></f7-progressbar>
                    </div>
                </div>
            </template>
        </f7-list-item>
    </f7-list>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import { useTransactionCategoriesStore } from '@/stores/transactionCategory.ts';
import { useUserStore } from '@/stores/user.ts';

import type { TransactionCategory } from '@/models/transaction_category.ts';
import type { CategoryLimitStatusItem } from '@/models/finance_limit.ts';

import services from '@/lib/services.ts';
import { parseBigDecimal } from '@/lib/numeral.ts';
import { getCategoryIconType } from '@/lib/icon.ts';
import logger from '@/lib/logger.ts';
import {
    getCurrentLimitYearMonth,
    getLimitProgressValue,
    sortLimitItemsByUrgency
} from '@/lib/finance/limits.ts';

const props = defineProps<{
    loading: boolean;
    title?: string;
    showTitle: boolean;
    itemCount: number;
}>();

const { tt, formatAmountToLocalizedNumeralsWithCurrency, formatPercentToLocalizedNumerals } = useI18n();

const categoriesStore = useTransactionCategoriesStore();
const userStore = useUserStore();

const loadingLimits = ref<boolean>(true);
const items = ref<CategoryLimitStatusItem[]>([]);

const visibleItems = computed<CategoryLimitStatusItem[]>(() => sortLimitItemsByUrgency(items.value).slice(0, props.itemCount || 3));

function getCategory(categoryId: string): TransactionCategory | undefined {
    return categoriesStore.allTransactionCategoriesMap[categoryId];
}

function getCategoryName(categoryId: string): string {
    return getCategory(categoryId)?.name ?? '';
}

function formatCents(cents: number): string {
    return formatAmountToLocalizedNumeralsWithCurrency(parseBigDecimal(cents), userStore.currentUserDefaultCurrency);
}

function formatPercent(percent: number): string {
    return formatPercentToLocalizedNumerals(percent, 0, '<1');
}

function reloadLimits(): void {
    loadingLimits.value = true;

    services.getCategoryLimitMonthStatus(getCurrentLimitYearMonth()).then(response => {
        items.value = response.data?.result?.items ?? [];
    }).catch(error => {
        logger.warn('failed to load category limits for the home dashboard', error);
        items.value = [];
    }).finally(() => {
        loadingLimits.value = false;
    });
}

// The home page toggles "loading" on every refresh, so the limits follow the other widgets.
watch(() => props.loading, (loading, wasLoading) => {
    if (!loading && wasLoading) {
        reloadLimits();
    }
});

onMounted(() => {
    reloadLimits();
});
</script>

<style>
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
    color: #12a378;
}

.category-limits-widget .category-limits-widget-level-warning {
    color: #d98a06;
}

.category-limits-widget .category-limits-widget-level-over {
    color: #e5484d;
}

.category-limits-widget .category-limits-widget-bar-ok {
    --f7-progressbar-progress-color: #12a378;
}

.category-limits-widget .category-limits-widget-bar-warning {
    --f7-progressbar-progress-color: #f59e0b;
}

.category-limits-widget .category-limits-widget-bar-over {
    --f7-progressbar-progress-color: #e5484d;
}
</style>
