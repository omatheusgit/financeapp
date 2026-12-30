<template>
    <div class="overview-dashboard" :class="{ 'overview-dashboard-empty': !layout.widgets.length }"
         :style="{ '--overview-dashboard-row-height': `${rowHeight}px`, '--overview-dashboard-item-height': `${rowHeight}px`, '--overview-dashboard-gap': `${OVERVIEW_GAP}px` }">
        <template :key="rowIndex" v-for="(row, rowIndex) in rows">
            <div class="overview-dashboard-item"
                 :class="{ 'overview-dashboard-item-fixed-height': isFixedHeightWidget(item.widget) }"
                 :style="{ gridColumn: `span ${item.span}`, pointerEvents: loading ? 'none' : undefined }"
                 :key="item.widget.id" v-for="item in row">
                <overview-widget class="overview-dashboard-widget" :widget="item.widget" :loading="loading"
                                 @refresh="emit('refresh', $event)" />
            </div>
        </template>

        <div class="overview-dashboard-none d-flex flex-column align-center justify-center ga-3" v-if="!layout.widgets.length">
            <v-icon :icon="mdiWidgetsOutline" size="64" color="secondary" />
            <span class="text-title-medium">{{ tt('No widgets') }}</span>
            <v-btn color="primary" variant="tonal" to="/overview/edit">{{ tt('Customize') }}</v-btn>
        </div>
    </div>
</template>

<script setup lang="ts">
import { ref, computed, provide, onMounted, onBeforeUnmount } from 'vue';

import OverviewWidget from './OverviewWidget.vue';

import { useI18n } from '@/locales/helpers.ts';

import {
    type DesktopOverviewLayout,
    type DesktopOverviewWidgetLayout,
    OverviewWidgetType
} from '@/core/overview_layout.ts';

import { arrangeDesktopOverviewWidgets, type DesktopOverviewRowItem } from '@/lib/overview_layout.ts';
import { OVERVIEW_GAP, OVERVIEW_ROW_HEIGHT_KEY, getOverviewRowHeight } from '@/lib/overview_fit.ts';

import {
    mdiWidgetsOutline
} from '@mdi/js';

const props = defineProps<{
    layout: DesktopOverviewLayout;
    loading: boolean;
    // what the home draws above the grid beyond the daily strip
    reservedHeight?: number;
}>();

const emit = defineEmits<{
    (e: 'refresh', force: boolean): void;
}>();

const { tt } = useI18n();

// Below these widths a row has 2 places, then 1.
const TWO_SLOTS_WIDTH: number = 1280;
const ONE_SLOT_WIDTH: number = 960;

const viewportWidth = ref<number>(window.innerWidth);
const viewportHeight = ref<number>(window.innerHeight);

const slotsPerRow = computed<number>(() => viewportWidth.value < ONE_SLOT_WIDTH ? 1 : (viewportWidth.value < TWO_SLOTS_WIDTH ? 2 : 3));
const rowHeight = computed<number>(() => getOverviewRowHeight(viewportHeight.value,
    // with fewer places per row the page scrolls anyway
    slotsPerRow.value === 3 ? props.reservedHeight : 0));
const rows = computed<DesktopOverviewRowItem[][]>(() => arrangeDesktopOverviewWidgets(props.layout.widgets, slotsPerRow.value));

provide(OVERVIEW_ROW_HEIGHT_KEY, rowHeight);

function isFixedHeightWidget(widget: DesktopOverviewWidgetLayout): boolean {
    return widget.type === OverviewWidgetType.IncomeExpenseTrend ||
        widget.type === OverviewWidgetType.NetAssetsTrend ||
        widget.type === OverviewWidgetType.TransactionCalendar ||
        widget.type === OverviewWidgetType.TransactionCalendarHeatmap;
}

function onResize(): void {
    viewportWidth.value = window.innerWidth;
    viewportHeight.value = window.innerHeight;
}

onMounted(() => window.addEventListener('resize', onResize));
onBeforeUnmount(() => window.removeEventListener('resize', onResize));
</script>
