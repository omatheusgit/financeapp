<template>
    <nav class="section-tabs d-flex flex-wrap ga-2 mb-4" :aria-label="tt(section.title)" v-if="section">
        <v-btn rounded="pill" density="comfortable"
               :color="tab.path === route.path ? 'primary' : 'default'"
               :variant="tab.path === route.path ? 'flat' : 'text'"
               :aria-current="tab.path === route.path ? 'page' : undefined"
               :to="tab.desktopLink || tab.path" :active="false"
               :key="tab.path" v-for="tab in section.tabs">{{ tt(tab.title) }}</v-btn>
    </nav>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import { useRoute } from 'vue-router';

import { useI18n } from '@/locales/helpers.ts';

import { type MenuSection, findMenuSection } from '@/lib/menu_sections.ts';

const route = useRoute();
const { tt } = useI18n();

const section = computed<MenuSection | undefined>(() => findMenuSection(route.path));
</script>
