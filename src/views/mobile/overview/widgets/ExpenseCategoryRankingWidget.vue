<template>
    <f7-list strong inset dividers class="overview-widget-list no-margin-top margin-bottom">
        <f7-list-item group-title v-if="showTitle">
            <small>{{ title || tt('Expense Category Ranking') }}</small>
            <widget-help :title="title || tt('Expense Category Ranking')" />
        </f7-list-item>

        <template v-if="loading && !rankingItems.length">
            <f7-list-item class="statistics-list-item item-no-divider skeleton-text" link="#" :key="itemIdx" v-for="itemIdx in itemCount">
                <template #media>
                    <div class="display-flex no-padding-horizontal">
                        <div class="display-flex align-items-center statistics-icon">
                            <f7-icon f7="app_fill"></f7-icon>
                        </div>
                    </div>
                </template>
                <template #title>
                    <div class="statistics-list-item-text">
                        <span>Category Name</span>
                        <small class="statistics-percent">33.33</small>
                    </div>
                </template>
                <template #after>
                    <span>0.00 USD</span>
                </template>
                <template #inner-end>
                    <div class="statistics-item-end">
                        <div class="statistics-percent-line">
                            <f7-progressbar></f7-progressbar>
                        </div>
                    </div>
                </template>
            </f7-list-item>
        </template>

        <f7-list-item :title="tt('No data')" v-else-if="!loading && !rankingItems.length"></f7-list-item>

        <template v-else-if="rankingItems.length">
            <f7-list-item class="statistics-list-item item-no-divider"
                          link="#"
                          @click="openCategory(item)"
                          :key="item.id"
                          v-for="item in rankingItems"
            >
                <template #media>
                    <div class="display-flex no-padding-horizontal">
                        <div class="display-flex align-items-center statistics-icon ebk-tone-badge" :class="`ebk-tone--${getCategoryTone(CategoryType.Expense)}`">
                            <ItemIcon :icon-type="getCategoryIconType(item.iconType)" :icon-id="item.icon" :color="item.color" v-if="item.icon" />
                            <f7-icon f7="pencil_ellipsis_rectangle" v-else-if="!item.icon"></f7-icon>
                        </div>
                    </div>
                </template>

                <template #title>
                    <div class="statistics-list-item-text">
                        <span>{{ item.name }}</span>
                        <small class="statistics-percent" v-if="item.percent >= 0 && item.value.isPositiveOrZero()">{{ formatPercentToLocalizedNumerals(item.percent, 2, '<0.01') }}</small>
                    </div>
                </template>

                <template #after>
                    <span class="text-expense">{{ getDisplayAmount(item.value, rankingData.incomplete) }}</span>
                </template>

                <template #inner-end>
                    <div class="statistics-item-end">
                        <div class="statistics-percent-line">
                            <f7-progressbar :progress="item.percent >= 0 ? item.percent : 0" class="ebk-tone-bar--primary"></f7-progressbar>
                        </div>
                    </div>
                </template>
            </f7-list-item>
        </template>
    </f7-list>
    <category-drill-sheet-mobile ref="drillSheet" />
</template>

<script setup lang="ts">
import WidgetHelp from './WidgetHelp.vue';
import { CategoryType } from '@/core/category.ts';
import { getCategoryTone } from '@/lib/tone.ts';
import CategoryDrillSheetMobile from '@/components/mobile/CategoryDrillSheetMobile.vue';

import { useTemplateRef } from 'vue';
import { f7 } from 'framework7-vue';

import { useI18n } from '@/locales/helpers.ts';
import {
    type CommonExpenseCategoryRankingWidgetProps,
    type RankingItem,
    useExpenseCategoryRankingWidgetBase
} from '@/views/base/overview/ExpenseCategoryRankingWidgetBase.ts';

import { getCategoryIconType } from '@/lib/icon.ts';

interface MobileExpenseCategoryRankingWidgetProps extends CommonExpenseCategoryRankingWidgetProps {
    showTitle: boolean;
}

const props = defineProps<MobileExpenseCategoryRankingWidgetProps>();

const { tt, formatPercentToLocalizedNumerals } = useI18n();
const {
    rankingData,
    rankingItems,
    getDisplayAmount,
    getDrillRequest,
    getTransactionItemLinkUrl
} = useExpenseCategoryRankingWidgetBase(props);

const drillSheet = useTemplateRef<InstanceType<typeof CategoryDrillSheetMobile>>('drillSheet');

// tapping a category opens its breakdown; the transaction list is the fallback when the period has no breakdown
function openCategory(item: RankingItem): void {
    const request = getDrillRequest(item);

    if (request && drillSheet.value) {
        drillSheet.value.open(request);
    } else {
        f7.views.main?.router.navigate(getTransactionItemLinkUrl(item.id));
    }
}
</script>
