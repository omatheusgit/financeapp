<template>
    <div class="section-tabs" data-tour="section-tabs">
        <nav ref="nav" :aria-label="tt(section.title)">
            <f7-link class="section-tab" :class="{ 'section-tab-active': isActive(tab) }"
                     :href="getHref(tab)" :reload-current="!isActive(tab)"
                     :aria-current="isActive(tab) ? 'page' : undefined" :data-tour="tab.tour"
                     @click="onClick(tab)"
                     :key="tab.title" v-for="tab in getMobileTabs(section)">{{ tt(tab.title) }}</f7-link>
        </nav>
    </div>
</template>

<script setup lang="ts">
import { computed, onMounted, useTemplateRef } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import { DateRange } from '@/core/datetime.ts';
import { type MenuSection, type MenuSectionTab, findMenuSection, getMobileTabs, isActiveTab } from '@/lib/menu_sections.ts';

const props = defineProps<{
    current: string;
    pageType?: string;
}>();

// Views of the screen already open are switched in place.
const emit = defineEmits<{
    select: [pageType: number];
}>();

const { tt } = useI18n();

const section = computed<MenuSection>(() => findMenuSection(props.current) as MenuSection);

const nav = useTemplateRef<HTMLElement>('nav');

function isActive(tab: MenuSectionTab): boolean {
    return isActiveTab(tab, props.current, props.pageType);
}

function getHref(tab: MenuSectionTab): string {
    if (!tab.pageType) {
        return tab.mobilePath || tab.path;
    }

    return tab.path === props.current ? '#' : `${tab.path}?root=1&pageType=${tab.pageType}&dateType=${DateRange.ThisMonth.type}`;
}

function onClick(tab: MenuSectionTab): void {
    if (tab.pageType && tab.path === props.current && !isActive(tab)) {
        emit('select', parseInt(tab.pageType));
    }
}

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
