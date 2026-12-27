<template>
    <explain-tip :title="tt(help.title)" :text="tt(help.text)" v-if="help" />
</template>

<script setup lang="ts">
import { computed } from 'vue';

import ExplainTip from '@/components/mobile/ExplainTip.vue';

import { useI18n } from '@/locales/helpers.ts';

import { MOBILE_SCREEN_HELP, getScreenHelp } from '@/lib/screen_help.ts';

// The "i" of a phone screen, next to its title; the texts live in lib/screen_help.ts.
const props = defineProps<{ path: string, pageType?: string }>();

const { tt } = useI18n();

const help = computed(() => getScreenHelp(props.path, props.pageType, MOBILE_SCREEN_HELP));
</script>
