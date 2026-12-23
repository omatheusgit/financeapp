<template>
    <div class="section-tabs">
        <nav ref="nav" :aria-label="tt(section.title)">
            <f7-link class="section-tab" :class="{ 'section-tab-active': tab.path === current }"
                     :href="tab.mobilePath || tab.path" :reload-current="tab.path !== current"
                     :aria-current="tab.path === current ? 'page' : undefined"
                     :key="tab.path" v-for="tab in section.tabs">{{ tt(tab.title) }}</f7-link>
        </nav>
    </div>
</template>

<script setup lang="ts">
import { computed, onMounted, useTemplateRef } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import { type MenuSection, findMenuSection } from '@/lib/menu_sections.ts';

const props = defineProps<{
    current: string;
}>();

const { tt } = useI18n();

const section = computed<MenuSection>(() => findMenuSection(props.current) as MenuSection);

const nav = useTemplateRef<HTMLElement>('nav');

// The tabs that do not fit scroll sideways: bring the open one into view.
onMounted(() => {
    requestAnimationFrame(() => {
        const active = nav.value?.querySelector<HTMLElement>('.section-tab-active');

        if (nav.value && active) {
            nav.value.scrollLeft = active.offsetLeft - (nav.value.clientWidth - active.offsetWidth) / 2;
        }
    });
});
</script>

<style>
.section-tabs {
    border-bottom: 1px solid var(--f7-list-border-color);
}

.section-tabs nav {
    position: relative;
    display: flex;
    gap: 18px;
    padding-inline: calc(16px + var(--f7-safe-area-left)) calc(16px + var(--f7-safe-area-right));
    overflow-x: auto;
    scrollbar-width: none;
}

.section-tabs .section-tab {
    flex: 0 0 auto;
    min-height: 44px;
    font-size: 15px;
    color: var(--f7-text-color);
    border-bottom: 3px solid transparent;
    border-top: 3px solid transparent;
}

.section-tabs .section-tab-active {
    font-weight: 700;
    border-bottom-color: var(--f7-theme-color);
}
</style>
