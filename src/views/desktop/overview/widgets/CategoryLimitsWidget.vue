<template>
    <v-card class="overview-widget category-limits-widget h-100" :class="{ disabled: loading }">
        <template #title>
            <overview-widget-header :title="title || tt('Limits')" :icon="mdiSpeedometer">
                <v-btn density="compact" variant="text" size="small" class="text-none" color="primary"
                       to="/finance/limits" :disabled="editing">{{ tt('See all') }}</v-btn>
            </overview-widget-header>
        </template>

        <v-card-text class="overview-widget__body">
            <div class="category-limits-widget__summary text-caption mb-2" v-if="items.length">
                <span class="text-error" v-if="overCount">{{ tt('format.misc.limitsOverCount', { count: overCount }) }}</span>
                <span class="text-warning" v-else-if="warningCount">{{ tt('format.misc.limitsWarningCount', { count: warningCount }) }}</span>
                <span class="text-medium-emphasis" v-else>{{ tt('All limits under control') }}</span>
            </div>

            <div class="category-limits-widget__item link-no-color" role="button" :tabindex="editing ? -1 : 0" :key="item.limitId"
                 :aria-label="tt('format.misc.drillOpenCategory', { category: getCategoryName(item.categoryId) })"
                 @click="openCategory(item)" @keydown.enter.prevent="openCategory(item)" @keydown.space.prevent="openCategory(item)"
                 v-for="item in visibleItems">
                <span class="ebk-tone-badge" :class="`ebk-tone--${getCategoryTone(CategoryType.Expense)}`">
                    <ItemIcon size="22px" :icon-type="getCategoryIconType(getCategory(item.categoryId)?.iconType)"
                              :icon-id="getCategory(item.categoryId)?.icon" :color="getCategory(item.categoryId)?.color" />
                </span>
                <div class="category-limits-widget__content">
                    <div class="category-limits-widget__label-row">
                        <span class="text-truncate" :title="getCategoryName(item.categoryId)">{{ getCategoryName(item.categoryId) }}</span>
                        <span class="category-limits-widget__badge" :class="`category-limits-widget__badge-${getLimitAlertLevel(item)}`"
                              v-if="getLimitAlertLevel(item)">
                            {{ getLimitAlertLevel(item) === 'exceeded' ? tt('Limit exceeded') : tt('Close to the limit') }}
                        </span>
                        <span class="overview-widget__amount category-limits-widget__percent" :class="`text-${getLimitAlertColor(getLimitAlertLevel(item))}`">
                            {{ formatPercent(item.percent) }}
                        </span>
                    </div>
                    <v-progress-linear rounded :height="5" :bg-opacity="0.12" :aria-label="getCategoryName(item.categoryId)"
                                       :color="getLimitAlertLevel(item) ? getLimitAlertColor(getLimitAlertLevel(item)) : 'primary'"
                                       :model-value="getLimitProgressValue(item.percent)" />
                    <div class="category-limits-widget__detail text-caption">
                        <span><span class="text-expense">{{ formatCents(item.spent) }}</span> / {{ formatCents(item.limit) }}</span>
                        <span class="text-error" v-if="item.remaining < 0">{{ tt('format.misc.limitOverBy', { amount: formatCents(-item.remaining) }) }}</span>
                        <span v-else>{{ tt('format.misc.limitRemaining', { amount: formatCents(item.remaining) }) }}</span>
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

import { mdiSpeedometer } from '@mdi/js';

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

const visibleItems = computed<CategoryLimitStatusItem[]>(() => sortLimitItemsByUrgency(items.value).slice(0, props.itemCount || 4));
const overCount = computed<number>(() => items.value.filter(item => item.level === 'over').length);
const warningCount = computed<number>(() => items.value.filter(item => item.level === 'warning').length);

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
    padding-block: 6px;
    text-decoration: none;
    cursor: pointer;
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
    gap: 4px;
    min-width: 0;
}

.category-limits-widget__label-row,
.category-limits-widget__detail {
    display: flex;
    justify-content: space-between;
    gap: 8px;
    min-width: 0;
}

.category-limits-widget__label-row {
    font-weight: 500;
}

.category-limits-widget__label-row > .text-truncate {
    flex: 1 1 auto;
}

.category-limits-widget__badge {
    flex: 0 0 auto;
    padding: 0 8px;
    border-radius: 999px;
    font-size: 0.7rem;
    font-weight: 600;
    line-height: 1.4rem;
}

.category-limits-widget__badge-warning {
    background: #f2b134;
    color: #2c1f00;
}

.category-limits-widget__badge-exceeded {
    background: #c62a2f;
    color: #fff;
}

.category-limits-widget__percent {
    flex: 0 0 auto;
    font-weight: 700;
}

.category-limits-widget__detail {
    opacity: 0.7;
}

/* Amounts are never cut: when both do not fit on one line, the second one goes below. */
.category-limits-widget__detail {
    flex-wrap: wrap;
    column-gap: 8px;
    row-gap: 0;
}

.category-limits-widget__detail > span {
    white-space: nowrap;
}

.category-limits-widget__detail > :last-child {
    margin-inline-start: auto;
}

@media (min-width: 1280px) and (max-height: 880px) {
    .category-limits-widget__item {
        padding-block: 2px;
    }

    .category-limits-widget__content {
        gap: 1px;
    }

    .category-limits-widget__badge {
        line-height: 1.15rem;
    }
}
</style>
