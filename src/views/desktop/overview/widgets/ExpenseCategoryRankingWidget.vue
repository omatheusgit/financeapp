<template>
    <v-card class="overview-widget expense-ranking-widget h-100" :class="{ disabled: loading }">
        <template #title>
            <overview-widget-header :title="title || tt('Expense Category Ranking')" :icon="mdiSortVariant" />
        </template>

        <v-card-text class="overview-widget__body">
            <v-list class="py-0" lines="two" v-if="rankingItems.length">
                <template :key="item.id" v-for="item in visibleItems">
                    <v-list-item class="px-0 py-1 mb-1 no-min-height" density="compact">
                        <template #prepend>
                            <div class="overview-widget__item-icon" :class="`ebk-tone--${getCategoryTone(CategoryType.Expense)}`">
                                <ItemIcon size="26px" :icon-type="getCategoryIconType(item.iconType)"
                                          :icon-id="item.icon" :color="item.color" />
                            </div>
                        </template>
                        <div class="ranking-list-item link-no-color" role="button" tabindex="0"
                             :aria-label="tt('format.misc.drillOpenCategory', { category: item.name })"
                             @click="openCategory(item)" @keydown.enter.prevent="openCategory(item)" @keydown.space.prevent="openCategory(item)">
                            <div class="d-flex flex-column">
                                <div class="expense-ranking-widget__label-row">
                                    <span class="text-truncate" :title="item.name">{{ item.name }}</span>
                                    <span class="overview-widget__amount ranking-amount text-expense">{{ getDisplayAmount(item.value, rankingData.incomplete) }}</span>
                                </div>
                                <div class="expense-ranking-widget__progress">
                                    <v-progress-linear rounded color="primary"
                                                       :bg-opacity="0.1" :aria-label="item.name"
                                                       :model-value="item.percent" :height="5" />
                                    <small class="ranking-percent">{{ formatPercentToLocalizedNumerals(item.percent, 2, '<0.01') }}</small>
                                </div>
                            </div>
                        </div>
                    </v-list-item>
                </template>
            </v-list>
            <div v-if="loading && !rankingItems.length">
                <v-skeleton-loader class="skeleton-no-margin py-4 mb-1" type="text" :key="idx" :loading="true" v-for="idx in props.itemCount"></v-skeleton-loader>
            </div>
            <div class="overview-widget__empty" v-if="!loading && !rankingItems.length">
                <v-icon :icon="mdiRhombusSplitOutline" size="32" />
                <span>{{ tt('No data') }}</span>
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
import {
    type CommonExpenseCategoryRankingWidgetProps,
    type RankingItem,
    useExpenseCategoryRankingWidgetBase
} from '@/views/base/overview/ExpenseCategoryRankingWidgetBase.ts';

import { getCategoryIconType } from '@/lib/icon.ts';
import { CategoryType } from '@/core/category.ts';
import { getCategoryTone } from '@/lib/tone.ts';
import { useOverviewItemLimit } from '@/lib/overview_fit.ts';


import {
    mdiSortVariant,
    mdiRhombusSplitOutline
} from '@mdi/js';

const props = defineProps<CommonExpenseCategoryRankingWidgetProps>();

const { tt, formatPercentToLocalizedNumerals } = useI18n();
const {
    rankingData,
    rankingItems,
    getDisplayAmount,
    getDrillRequest,
    getTransactionItemLinkUrl
} = useExpenseCategoryRankingWidgetBase(props);

const limit = useOverviewItemLimit(() => props.itemCount, 52, 72);
const visibleItems = computed<RankingItem[]>(() => rankingItems.value.slice(0, limit.value));

const router = useRouter();
const drillDialog = useTemplateRef<InstanceType<typeof CategoryDrillDialog>>('drillDialog');

// tapping a category opens its breakdown; the transaction list is the fallback when the period has no breakdown
function openCategory(item: RankingItem): void {
    const request = getDrillRequest(item);

    if (request && drillDialog.value) {
        drillDialog.value.open(request);
    } else {
        router.push(getTransactionItemLinkUrl(item.id));
    }
}
</script>

<style scoped>
.ranking-list-item {
    cursor: pointer;
    display: block;
    width: 100%;
    overflow: hidden;
    text-decoration: none;
}

.ranking-list-item:focus-visible {
    outline: 2px solid rgb(var(--v-theme-primary));
    outline-offset: 2px;
    border-radius: 6px;
}

.ranking-percent {
    flex: 0 0 auto;
    font-size: 0.75rem;
    opacity: 0.7;
    margin-inline-start: 6px;
}

.ranking-amount {
    flex: 0 0 auto;
    font-weight: 600;
}
</style>
