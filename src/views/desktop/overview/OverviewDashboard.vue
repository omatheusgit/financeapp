<template>
    <div ref="grid" class="overview-dashboard"
         :class="{ 'overview-dashboard-editing': editing, 'overview-dashboard-empty': !layout.widgets.length }"
         :style="gridStyle">
        <div class="overview-dashboard-drop-placeholder" :style="getGridPositionStyle(draggingWidget)"
             v-if="draggingWidget"></div>
        <div class="overview-dashboard-item"
             :class="{ 'overview-dashboard-item-editing': editing, 'overview-dashboard-item-dragging': draggingWidget?.id === widget.id, 'overview-dashboard-item-fixed-height': isFixedHeightWidget(widget) }"
             :style="getWidgetStyle(widget)" :key="widget.id" v-for="widget in sortedWidgets">
            <overview-widget class="overview-dashboard-widget" :widget="widget" :loading="loading" :editing="editing"
                             @refresh="refresh" />
            <template v-if="editing">
                <div class="overview-dashboard-title-drag-area" :aria-label="tt('Move')"
                     @pointerdown="startPointerAction($event, widget, 'move')"></div>
                <div class="overview-dashboard-editor-toolbar">
                    <v-btn density="comfortable" color="default" variant="text" class="ma-1"
                           :aria-label="tt('More')" :disabled="loading" :icon="true">
                        <v-icon :icon="mdiDotsVertical" />
                        <v-tooltip activator="parent">{{ tt('More') }}</v-tooltip>
                        <v-menu activator="parent">
                            <v-list>
                                <template v-if="DESKTOP_OVERVIEW_WIDGET_DEFINITIONS[widget.type]?.supportsSettings?.length">
                                    <v-list-item :prepend-icon="mdiCogOutline" :title="tt('Settings')"
                                                 @click="emit('configure', widget)" />
                                    <v-divider class="my-2" />
                                </template>
                                <v-list-item :prepend-icon="mdiContentDuplicate" :title="tt('Duplicate')"
                                             @click="emit('duplicate', widget)" />
                                <v-list-item :prepend-icon="mdiDeleteOutline" :title="tt('Delete')"
                                             @click="emit('remove', widget.id)" />
                            </v-list>
                        </v-menu>
                    </v-btn>
                </div>
            </template>
        </div>

        <div class="d-flex flex-column align-center justify-center ga-3" v-if="!layout.widgets.length">
            <v-icon :icon="mdiWidgetsOutline" size="64" color="secondary" />
            <span class="text-title-medium">{{ tt('No widgets') }}</span>
            <v-btn color="primary" variant="tonal" @click="emit('add')" v-if="editing">{{ tt('Add Widget') }}</v-btn>
        </div>
    </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, nextTick, onMounted, onBeforeUnmount } from 'vue';

import OverviewWidget from './OverviewWidget.vue';

import { useI18n } from '@/locales/helpers.ts';

import {
    type DesktopOverviewLayout,
    type DesktopOverviewWidgetLayout,
    OverviewWidgetType
} from '@/core/overview_layout.ts';
import {
    DESKTOP_OVERVIEW_LAYOUT_COLUMNS,
    DESKTOP_OVERVIEW_WIDGET_DEFINITIONS
} from '@/consts/overview_layout.ts';

import { packDesktopOverviewWidgets } from '@/lib/overview_layout.ts';

import {
    mdiCogOutline,
    mdiContentDuplicate,
    mdiDeleteOutline,
    mdiDotsVertical,
        mdiWidgetsOutline
} from '@mdi/js';

interface PointerActionState {
    pointerId: number;
    action: 'move';
    widget: DesktopOverviewWidgetLayout;
    startX: number;
    startY: number;
    startRect: {
        left: number;
        top: number;
        width: number;
        height: number;
    };
}

interface DraggingPreview {
    id: string;
    left: number;
    top: number;
    width: number;
    height: number;
}

const props = defineProps<{
    layout: DesktopOverviewLayout;
    loading: boolean;
    editing?: boolean;
    // Shrink or grow the rows (between FIT_MIN_ROW_HEIGHT and FIT_MAX_ROW_HEIGHT) so the whole
    // layout fits the window without scrolling. Only on wide screens and outside the editor.
    fitViewport?: boolean;
    // Pixels kept free under the dashboard, e.g. for a floating button.
    fitViewportBottomOffset?: number;
}>();

const emit = defineEmits<{
    (e: 'update:layout', value: DesktopOverviewLayout): void;
    (e: 'add'): void;
    (e: 'configure', value: DesktopOverviewWidgetLayout): void;
    (e: 'duplicate', value: DesktopOverviewWidgetLayout): void;
    (e: 'remove', value: string): void;
    (e: 'refresh', force: boolean): void;
}>();

const { tt } = useI18n();

const ROW_HEIGHT: number = 60;
const GAP: number = 16;
const FIT_MIN_ROW_HEIGHT: number = 56; // below this the widgets clip their content: the page scrolls instead
const FIT_MAX_ROW_HEIGHT: number = 100;
const FIT_MIN_VIEWPORT_WIDTH: number = 1280; // below this the widgets stack in one column

const grid = ref<HTMLElement | null>(null);
const pointerAction = ref<PointerActionState | null>(null);
const draggingPreview = ref<DraggingPreview | null>(null);

const rowCount = computed<number>(() => Math.max(1, ...props.layout.widgets.map(widget => widget.y + widget.h)));
const fittedRowHeight = ref<number | null>(null);
const rowHeight = computed<number>(() => (!props.editing && fittedRowHeight.value) || ROW_HEIGHT);
const sortedWidgets = computed<DesktopOverviewWidgetLayout[]>(() => [...props.layout.widgets].sort((a, b) => a.y - b.y || a.x - b.x || a.id.localeCompare(b.id)));
const draggingWidget = computed<DesktopOverviewWidgetLayout | null>(() => draggingPreview.value ? props.layout.widgets.find(widget => widget.id === draggingPreview.value?.id) || null : null);

const gridStyle = computed<Record<string, string>>(() => ({
    '--overview-dashboard-row-height': `${rowHeight.value}px`,
    '--overview-dashboard-gap': `${GAP}px`,
    minHeight: props.layout.widgets.length ? `${rowCount.value * rowHeight.value + (rowCount.value - 1) * GAP}px` : '360px'
}));

function updateFittedRowHeight(): void {
    if (!props.fitViewport || props.editing || !grid.value || window.innerWidth < FIT_MIN_VIEWPORT_WIDTH) {
        fittedRowHeight.value = null;
        return;
    }

    const top: number = grid.value.getBoundingClientRect().top + window.scrollY;
    const available: number = window.innerHeight - top - (props.fitViewportBottomOffset ?? 0);
    const rows: number = rowCount.value;
    const height: number = Math.floor((available - (rows - 1) * GAP) / rows);

    fittedRowHeight.value = Math.min(FIT_MAX_ROW_HEIGHT, Math.max(FIT_MIN_ROW_HEIGHT, height));

    // Paddings of the page around the dashboard are not known here: if the page still
    // scrolls after the first pass, take the overflow out of the rows once.
    nextTick(() => {
        const overflow: number = document.documentElement.scrollHeight - window.innerHeight;

        if (overflow > 0 && fittedRowHeight.value) {
            fittedRowHeight.value = Math.max(FIT_MIN_ROW_HEIGHT, fittedRowHeight.value - Math.ceil(overflow / rows));
        }
    });
}

function isFixedHeightWidget(widget: DesktopOverviewWidgetLayout): boolean {
    return widget.type === OverviewWidgetType.IncomeExpenseTrend ||
        widget.type === OverviewWidgetType.NetAssetsTrend ||
        widget.type === OverviewWidgetType.TransactionCalendar ||
        widget.type === OverviewWidgetType.TransactionCalendarHeatmap;
}

function getGridPositionStyle(widget: DesktopOverviewWidgetLayout): Record<string, string> {
    return {
        gridColumn: `${widget.x + 1} / span ${widget.w}`,
        gridRow: `${widget.y + 1} / span ${widget.h}`
    };
}

function getWidgetStyle(widget: DesktopOverviewWidgetLayout): Record<string, string> {
    const style: Record<string, string> = getGridPositionStyle(widget);
    const preview: DraggingPreview | null = draggingPreview.value;

    style['--overview-dashboard-item-height'] = `${widget.h * rowHeight.value + (widget.h - 1) * GAP}px`;

    if (preview?.id === widget.id) {
        style['position'] = 'fixed';
        style['left'] = `${preview.left}px`;
        style['top'] = `${preview.top}px`;
        style['width'] = `${preview.width}px`;
        style['height'] = `${preview.height}px`;
    }

    if (props.loading) {
        style['pointerEvents'] = 'none';
    }

    return style;
}

function startPointerAction(event: PointerEvent, widget: DesktopOverviewWidgetLayout, action: 'move'): void {
    if (props.loading || !props.editing || !grid.value) {
        return;
    }

    event.preventDefault();

    if (!event.currentTarget || !(event.currentTarget instanceof HTMLElement)) {
        return;
    }

    const target: HTMLElement = event.currentTarget;
    target.setPointerCapture?.(event.pointerId);

    const itemElement = target.closest('.overview-dashboard-item') as HTMLElement | null;
    const itemRect = itemElement?.getBoundingClientRect();

    if (!itemRect) {
        return;
    }

    pointerAction.value = {
        pointerId: event.pointerId,
        action,
        widget: { ...widget, settings: { ...widget.settings } },
        startX: event.clientX,
        startY: event.clientY,
        startRect: {
            left: itemRect.left,
            top: itemRect.top,
            width: itemRect.width,
            height: itemRect.height
        }
    };

    if (action === 'move') {
        draggingPreview.value = {
            id: widget.id,
            left: itemRect.left,
            top: itemRect.top,
            width: itemRect.width,
            height: itemRect.height
        };
    }

    window.addEventListener('pointermove', handlePointerMove);
    window.addEventListener('pointerup', finishPointerAction);
    window.addEventListener('pointercancel', finishPointerAction);
}

function handlePointerMove(event: PointerEvent): void {
    const state = pointerAction.value;

    if (!state || event.pointerId !== state.pointerId || !grid.value) {
        return;
    }

    draggingPreview.value = {
        id: state.widget.id,
        left: state.startRect.left + event.clientX - state.startX,
        top: state.startRect.top + event.clientY - state.startY,
        width: state.startRect.width,
        height: state.startRect.height
    };

    // The widget keeps its size: only its place in the order changes. The cell under the top left
    // corner of the dragged widget decides which widgets come before it.
    const gridRect: DOMRect = grid.value.getBoundingClientRect();
    const columnWidth: number = (gridRect.width - GAP * (DESKTOP_OVERVIEW_LAYOUT_COLUMNS - 1)) / DESKTOP_OVERVIEW_LAYOUT_COLUMNS;
    const cellX: number = Math.max(0, Math.round((draggingPreview.value.left - gridRect.left) / (columnWidth + GAP)));
    const cellY: number = Math.max(0, Math.round((draggingPreview.value.top - gridRect.top) / (ROW_HEIGHT + GAP)));

    const others = [...props.layout.widgets]
        .filter(widget => widget.id !== state.widget.id)
        .sort((a, b) => a.y - b.y || a.x - b.x || a.id.localeCompare(b.id));
    let index: number = others.findIndex(widget => widget.y > cellY || (widget.y === cellY && widget.x >= cellX));

    if (index < 0) {
        index = others.length;
    }

    const current = props.layout.widgets.find(widget => widget.id === state.widget.id);

    if (!current) {
        return;
    }

    const next = packDesktopOverviewWidgets([...others.slice(0, index), current, ...others.slice(index)]);
    const changed: boolean = next.some(widget => {
        const old = props.layout.widgets.find(item => item.id === widget.id);
        return !old || old.x !== widget.x || old.y !== widget.y;
    });

    if (changed) {
        emit('update:layout', { ...props.layout, widgets: next });
    }
}

function finishPointerAction(event: PointerEvent): void {
    if (!pointerAction.value || event.pointerId !== pointerAction.value.pointerId) {
        return;
    }

    pointerAction.value = null;
    draggingPreview.value = null;

    window.removeEventListener('pointermove', handlePointerMove);
    window.removeEventListener('pointerup', finishPointerAction);
    window.removeEventListener('pointercancel', finishPointerAction);

    
}

function refresh(force: boolean): void {
    emit('refresh', force);
}

watch(() => [props.fitViewport, props.editing, rowCount.value], () => {
    nextTick(updateFittedRowHeight);
});

onMounted(() => {
    window.addEventListener('resize', updateFittedRowHeight);
    nextTick(updateFittedRowHeight);
});

onBeforeUnmount(() => {
    window.removeEventListener('resize', updateFittedRowHeight);
    window.removeEventListener('pointermove', handlePointerMove);
    window.removeEventListener('pointerup', finishPointerAction);
    window.removeEventListener('pointercancel', finishPointerAction);
});
</script>
