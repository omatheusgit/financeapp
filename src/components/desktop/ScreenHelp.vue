<template>
    <!-- always in the same place of the top bar: the name of the screen and its "i" -->
    <div class="screen-help d-flex align-center ga-4" v-if="help">
        <span class="screen-help__title d-none d-md-inline">{{ tt(help.title) }}</span>
        <ExplainTip :key="help.text" :title="tt(help.title)" :text="tt(help.text)" />
    </div>
</template>

<script setup lang="ts">
import ExplainTip from './ExplainTip.vue';

import { computed } from 'vue';
import { useRoute } from 'vue-router';

import { useI18n } from '@/locales/helpers.ts';

import { getScreenHelp } from '@/lib/screen_help.ts';

const route = useRoute();
const { tt } = useI18n();

const help = computed(() => getScreenHelp(route.path, route.query['pageType'] as string | undefined));
</script>

<style scoped>
.screen-help__title {
    font-weight: 700;
    white-space: nowrap;
}
</style>
