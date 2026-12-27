<template>
    <explain-tip :title="title" :text="tt(text)" v-if="text" />
</template>

<script setup lang="ts">
import { computed, inject, type ComputedRef } from 'vue';

import ExplainTip from '@/components/mobile/ExplainTip.vue';

import { useI18n } from '@/locales/helpers.ts';

import type { OverviewWidgetType } from '@/core/overview_layout.ts';
import { WIDGET_HELP } from '@/lib/screen_help.ts';

// The "i" of a home block: OverviewWidget says which block this is.
defineProps<{ title: string }>();

const { tt } = useI18n();

const type = inject<ComputedRef<OverviewWidgetType> | null>('overviewWidgetType', null);
const text = computed<string | undefined>(() => type ? WIDGET_HELP[type.value] : undefined);
</script>
