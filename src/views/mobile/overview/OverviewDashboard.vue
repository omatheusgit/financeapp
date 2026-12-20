<template>
    <div class="mobile-overview-dashboard">
        <div class="mobile-overview-dashboard-item" :key="widget.id" v-for="widget in layout.widgets">
            <overview-widget :widget="widget" :loading="loading" @navigate="onNavigate" />
        </div>

        <f7-block class="text-align-center text-color-gray padding-vertical" v-if="!layout.widgets.length">
            {{ tt('No widgets') }}
        </f7-block>
    </div>
</template>

<script setup lang="ts">
import OverviewWidget from './OverviewWidget.vue';

import { useI18n } from '@/locales/helpers.ts';

import { type MobileOverviewLayout, MobileOverviewWidgetNavigationType } from '@/core/overview_layout.ts';

defineProps<{
    layout: MobileOverviewLayout;
    loading: boolean;
}>();

const emit = defineEmits<{
    (e: 'navigate', type: MobileOverviewWidgetNavigationType, path?: string): void;
}>();

const { tt } = useI18n();

function onNavigate(type: MobileOverviewWidgetNavigationType, path?: string): void {
    emit('navigate', type, path);
}
</script>

<style>
.mobile-overview-dashboard-item:empty {
    display: none;
}

.mobile-overview-dashboard {
    padding-block: 4px 24px;
    font-variant-numeric: tabular-nums;
}

.mobile-overview-dashboard-item > .card,
.mobile-overview-dashboard-item > .list.inset,
.mobile-overview-dashboard-item > .list.inset ul {
    --f7-card-border-radius: 16px;
    --f7-list-inset-border-radius: 16px;
    border-radius: 16px;
}

.mobile-overview-dashboard-item .list li.list-group-title,
.mobile-overview-dashboard-item .list .list-group-title {
    background: transparent;
    color: var(--f7-text-color);
    opacity: 0.6;
    text-transform: none;
    letter-spacing: 0.01em;
    font-weight: 600;
}

.mobile-overview-dashboard-item .item-after,
.mobile-overview-dashboard-item .card-header {
    font-variant-numeric: tabular-nums;
}

.mobile-overview-dashboard-item:not(:empty) ~ .mobile-overview-dashboard-item:not(:empty) {
    margin-block-start: 20px;
}

.mobile-overview-dashboard-item > .card,
.mobile-overview-dashboard-item > .list {
    margin-block-start: 0 !important;
    margin-block-end: 0 !important;
}
</style>
