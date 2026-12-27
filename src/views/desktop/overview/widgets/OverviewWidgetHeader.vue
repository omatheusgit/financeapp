<template>
    <div class="overview-widget__header">
        <v-icon class="overview-widget__icon" color="primary" :icon="icon" size="20" />
        <span class="overview-widget__title text-title-small" :title="title">{{ title }}</span>
        <slot />
        <ExplainTip :title="title" :text="tt(help)" v-if="help" />
    </div>
</template>

<script setup lang="ts">
import ExplainTip from '@/components/desktop/ExplainTip.vue';

import { inject } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

defineProps<{
    title: string;
    icon: string;
}>();

const { tt } = useI18n();

// given by the widget that holds this header
const help = inject<string | undefined>('overviewWidgetHelp', undefined);
</script>
