<template>
    <v-card class="overview-widget category-limits-widget h-100" :class="{ disabled: loading }">
        <template #title>
            <overview-widget-header :title="title || tt('Limits')" :icon="mdiSpeedometer">
                <v-btn density="compact" variant="text" size="small" class="text-none" color="primary"
                       to="/finance/limits" :disabled="editing">{{ tt('See all') }}</v-btn>
            </overview-widget-header>
        </template>

        <v-card-text class="overview-widget__body">
            <div class="category-limits-widget__item link-no-color" role="button" :tabindex="editing ? -1 : 0" :key="item.limitId"
                 :aria-label="tt('format.misc.drillOpenCategory', { category: getCategoryName(item.categoryId) })"
                 @click="openCategory(item)" @keydown.enter.prevent="openCategory(item)" @keydown.space.prevent="openCategory(item)"
                 :style="{ '--ebk-bar': Math.min(index, 4) }" v-for="(item, index) in visibleItems">
                <span class="ebk-tone-badge" :class="`ebk-tone--${getCategoryTone(CategoryType.Expense)}`">
                    <ItemIcon size="22px" :icon-type="getCategoryIconType(getCategory(item.categoryId)?.iconType)"
                              :icon-id="getCategory(item.categoryId)?.icon" :color="getCategory(item.categoryId)?.color" />
                </span>
                <div class="category-limits-widget__content">
                    <div class="category-limits-widget__label-row">
                        <span class="text-truncate" :title="getCategoryName(item.categoryId)">{{ getCategoryName(item.categoryId) }}</span>
                        <span class="category-limits-widget__state text-caption" :class="`category-limits-widget__state-${getLimitAlertLevel(item) ?? 'ok'}`">
                            <v-icon class="category-limits-widget__attention" size="14" :icon="mdiAlertOutline"
                                    :aria-label="tt('Close to the limit')" v-if="getLimitAlertLevel(item) === 'warning'" />
                            <span v-if="item.remaining < 0">{{ tt('format.misc.limitOverBy', { amount: formatCents(-item.remaining) }) }}</span>
                            <span v-else>{{ tt('format.misc.limitRemaining', { amount: formatCents(item.remaining) }) }}</span>
                        </span>
                    </div>
                    <v-progress-linear class="category-limits-widget__bar" rounded :height="6" :bg-opacity="1"
                                       :aria-label="getCategoryName(item.categoryId)" :aria-valuetext="formatPercent(item.percent)"
                                       :color="getBarColor(item)" :model-value="getLimitProgressValue(item.percent)" />
                    <div class="category-limits-widget__detail text-caption">
                        {{ tt('format.misc.limitSpentOf', { spent: formatCents(item.spent), limit: formatCents(item.limit) }) }}
                    </div>
                </div>
            </div>

            <div class="overview-widget__empty" v-if="!loading && loadFailed && !items.length">
                <v-icon :icon="mdiSpeedometer" size="32" />
                <span>{{ tt('Unable to retrieve limits') }}</span>
            </div>

            <div v-if="loading && !loaded && !items.length">
                <v-skeleton-loader class="skeleton-no-margin py-3" type="text" :key="idx" :loading="true" v-for="idx in itemCount"></v-skeleton-loader>
            </div>

            <div class="overview-widget__empty" v-if="!loading && loaded && !loadFailed && !items.length">
                <v-icon :icon="mdiSpeedometer" size="32" />
                <span>{{ tt('No limits for this month') }}</span>
                <v-btn size="small" variant="tonal" color="primary" class="text-none" to="/finance/limits" :disabled="editing">{{ tt('New limit') }}</v-btn>
            </div>
        </v-card-text>
        <category-drill-dialog ref="drillDialog" />
    </v-card>
</template>

<script setup lang="ts">
import OverviewWidgetHeader from './OverviewWidgetHeader.vue';
import CategoryDrillDialog from '@/components/desktop/CategoryDrillDialog.vue';

import { computed, useTemplateRef } from 'vue';
import { useRouter } from 'vue-router';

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
import { getLimitAlertColor, getLimitAlertLevel } from '@/lib/finance_limit_alerts.ts';
import { useOverviewItemLimit } from '@/lib/overview_fit.ts';

import { mdiAlertOutline, mdiSpeedometer } from '@mdi/js';

const props = defineProps<{
    loading: boolean;
    editing?: boolean;
    title?: string;
    itemCount: number;
}>();

const { tt, formatAmountToLocalizedNumeralsWithCurrency, formatPercentToLocalizedNumerals } = useI18n();

const categoriesStore = useTransactionCategoriesStore();
const userStore = useUserStore();

const settingsStore = useSettingsStore();
const limitStatusStore = useFinanceLimitStatusStore();

const router = useRouter();
const { getLimitRequest } = useCategoryDrillBase();
const drillDialog = useTemplateRef<InstanceType<typeof CategoryDrillDialog>>('drillDialog');

// tapping a limit opens the breakdown of its category; the limits page is the fallback while editing the layout
function openCategory(item: CategoryLimitStatusItem): void {
    if (props.editing) {
        return;
    }

    if (drillDialog.value) {
        drillDialog.value.open(getLimitRequest(item, !settingsStore.appSettings.showAmountInHomePage));
    } else {
        router.push('/finance/limits');
    }
}

const items = computed<CategoryLimitStatusItem[]>(() => limitStatusStore.currentMonthItems);
const loaded = computed<boolean>(() => limitStatusStore.loaded);
const loadFailed = computed<boolean>(() => limitStatusStore.loadFailed);

const limit = useOverviewItemLimit(() => props.itemCount || 4, 52, 72);
const visibleItems = computed<CategoryLimitStatusItem[]>(() => sortLimitItemsByUrgency(items.value).slice(0, limit.value));

function getBarColor(item: CategoryLimitStatusItem): string {
    const level = getLimitAlertLevel(item);
    return level ? getLimitAlertColor(level) : 'primary';
}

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

<style scoped>
.category-limits-widget__item {
    display: flex;
    align-items: center;
    gap: 12px;
    padding-block: 2px;
    min-height: 52px;
    text-decoration: none;
    cursor: pointer;
    transition: transform 120ms ease;
}

.category-limits-widget__item:active {
    transform: scale(0.985);
}

/* one bar after the other */
.category-limits-widget__item :deep(.v-progress-linear__determinate) {
    animation-delay: calc(var(--ebk-bar) * 50ms);
}

.category-limits-widget__item:focus-visible {
    outline: 2px solid rgb(var(--v-theme-primary));
    outline-offset: 2px;
    border-radius: 6px;
}

.category-limits-widget__content {
    display: flex;
    flex: 1 1 auto;
    flex-direction: column;
    gap: 2px;
    min-width: 0;
}

.category-limits-widget__label-row {
    display: flex;
    justify-content: space-between;
    gap: 8px;
    min-width: 0;
    font-weight: 500;
    line-height: 1.25rem;
}

.category-limits-widget__state {
    display: flex;
    flex: 0 0 auto;
    align-items: center;
    gap: 4px;
    white-space: nowrap;
}

.category-limits-widget__state-ok,
.category-limits-widget__state-warning,
.category-limits-widget__detail {
    color: rgba(var(--v-theme-on-surface), var(--v-medium-emphasis-opacity));
}

.category-limits-widget__state-exceeded {
    color: rgb(var(--v-theme-error));
}

.category-limits-widget__attention {
    color: #8a5a00;
}

.v-theme--dark .category-limits-widget__attention {
    color: #f2b134;
}

.category-limits-widget__bar :deep(.v-progress-linear__background) {
    background: #ebe8df !important;
}

.v-theme--dark .category-limits-widget__bar :deep(.v-progress-linear__background) {
    background: var(--ebk-dark-track) !important;
}

.category-limits-widget__detail {
    overflow: hidden;
    line-height: 1rem;
    text-overflow: ellipsis;
    white-space: nowrap;
}
</style>
