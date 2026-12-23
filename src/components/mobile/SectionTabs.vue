<template>
    <f7-block class="section-tabs margin-vertical-half">
        <nav :aria-label="tt(section.title)">
            <f7-link class="section-tab" :class="{ 'section-tab-active': tab.path === current }"
                     :href="tab.mobilePath || tab.path" :reload-current="tab.path !== current"
                     :aria-current="tab.path === current ? 'page' : undefined"
                     :key="tab.path" v-for="tab in section.tabs">{{ tt(tab.title) }}</f7-link>
        </nav>
    </f7-block>
</template>

<script setup lang="ts">
import { computed } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import { type MenuSection, findMenuSection } from '@/lib/menu_sections.ts';

const props = defineProps<{
    current: string;
}>();

const { tt } = useI18n();

const section = computed<MenuSection>(() => findMenuSection(props.current) as MenuSection);
</script>

<style>
.section-tabs nav {
    display: flex;
    gap: 8px;
    overflow-x: auto;
    scrollbar-width: none;
}

.section-tabs .section-tab {
    flex: 0 0 auto;
    padding: 6px 14px;
    border-radius: 999px;
    color: var(--f7-text-color);
    background: var(--f7-list-strong-bg-color);
}

.section-tabs .section-tab-active {
    color: #fff;
    background: var(--f7-theme-color);
    font-weight: 600;
}
</style>
