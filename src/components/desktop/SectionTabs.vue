<template>
    <div class="section-bar d-flex align-center flex-wrap ga-2" v-if="section">
        <nav class="section-tabs d-flex flex-wrap" data-tour="section-tabs" :aria-label="tt(section.title)">
            <router-link custom :key="tab.title" :to="tab.desktopLink || tab.path" v-slot="{ href, navigate }"
                         v-for="tab in section.tabs">
                <a class="section-tab" :href="href"
                   :class="{ 'section-tab-active': isActive(tab) }"
                   :aria-current="isActive(tab) ? 'page' : undefined" :data-tour="tab.tour"
                   @click="select(tab, $event, navigate)">{{ tt(tab.title) }}</a>
            </router-link>
        </nav>
        <v-spacer />
        <slot name="actions" />
    </div>
    <div class="section-filters d-flex align-center flex-wrap ga-2" v-if="$slots['filters']">
        <slot name="filters" />
    </div>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import { useRoute } from 'vue-router';

import { useI18n } from '@/locales/helpers.ts';

import { type MenuSection, type MenuSectionTab, findMenuSection, isActiveTab } from '@/lib/menu_sections.ts';

// A page that keeps state between its views handles the tab itself and calls preventDefault.
const emit = defineEmits<{
    (e: 'select', tab: MenuSectionTab, event: MouseEvent): void;
}>();

const route = useRoute();
const { tt } = useI18n();

const section = computed<MenuSection | undefined>(() => findMenuSection(route.path));

function isActive(tab: MenuSectionTab): boolean {
    return isActiveTab(tab, route.path, route.query['pageType'] as string | undefined);
}

function select(tab: MenuSectionTab, event: MouseEvent, navigate: (e: MouseEvent) => void): void {
    emit('select', tab, event);

    if (!event.defaultPrevented) {
        navigate(event);
    }
}
</script>

<style>
.section-bar {
    min-height: 48px;
    margin-block-end: 16px;
    border-block-end: 1px solid rgba(var(--ebk-border), 0.12);
}

.section-tabs {
    column-gap: 32px;
}

.section-tabs .section-tab {
    display: flex;
    align-items: center;
    height: 48px;
    border-block-end: 3px solid transparent;
    border-block-start: 3px solid transparent;
    color: rgba(var(--v-theme-on-surface), var(--v-medium-emphasis-opacity));
    font-size: 1rem;
    font-weight: 500;
}

.section-tabs .section-tab:hover {
    color: rgb(var(--v-theme-on-surface));
}

.section-tabs .section-tab-active {
    border-block-end-color: rgb(var(--v-theme-primary));
    color: rgb(var(--v-theme-on-surface));
    font-weight: 700;
}

.section-tabs .section-tab:focus-visible {
    outline: 2px solid rgb(var(--v-theme-primary));
}

.section-filters {
    min-height: 36px;
    margin-block-end: 16px;
}
</style>
