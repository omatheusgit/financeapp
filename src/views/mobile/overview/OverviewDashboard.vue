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
.mobile-overview-dashboard {
    display: flex;
    flex-direction: column;
    gap: 12px;
    padding-block: 0 4px;
    font-variant-numeric: tabular-nums;
}

.mobile-overview-dashboard-item:empty {
    display: none;
}

.mobile-overview-dashboard-item > .card,
.mobile-overview-dashboard-item > .list.inset {
    --f7-card-border-radius: 16px;
    --f7-list-inset-border-radius: 16px;
    border-radius: 16px;
    margin-block: 0 !important;
}
</style>
