<template>
    <div class="home-block" :class="{ 'skeleton-text': loading }">
        <div class="home-block-head">
            <span class="home-block-title">{{ title }}<widget-help :title="title" /></span>
            <a :href="href" class="home-block-link" v-if="href && linkText">{{ linkText }}</a>
        </div>
        <slot></slot>
    </div>
</template>

<script setup lang="ts">
import WidgetHelp from './WidgetHelp.vue';

defineProps<{
    title: string;
    href?: string;
    linkText?: string;
    loading?: boolean;
}>();
</script>

<style>
.home-block {
    margin: 0 16px;
    padding: 14px 16px;
    border-radius: 16px;
    background: var(--f7-list-strong-bg-color);
}

.home-block-head {
    display: flex;
    align-items: baseline;
    justify-content: space-between;
    gap: 8px;
    margin-bottom: 8px;
}

.home-block-title {
    font-size: 15px;
    font-weight: 700;
}

.home-block-link {
    font-size: 14px;
    font-weight: 600;
    white-space: nowrap;
    /* a 44px touch area without changing the height of the header */
    padding: 12px 0;
    margin: -12px 0;
}

.home-row {
    display: flex;
    align-items: center;
    gap: 12px;
    min-height: 56px;
    color: var(--f7-text-color);
}

/* a row that opens something gives in while pressed; Framework7 sets "active-state" on touch */
@media (prefers-reduced-motion: no-preference) {
    a.home-row {
        transition: transform 120ms ease-out;
    }

    a.home-row.active-state {
        transform: scale(0.98);
    }
}

.home-row + .home-row {
    border-top: 1px solid var(--f7-list-item-border-color);
}

.home-row-main {
    flex: 1;
    min-width: 0;
}

.home-row-name,
.home-row-note {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
}

.home-row-note {
    font-size: 13px;
    color: var(--f7-list-item-footer-text-color);
}

.home-row-amount {
    font-weight: 600;
    white-space: nowrap;
}

.home-empty {
    font-size: 14px;
    color: var(--f7-list-item-footer-text-color);
}

.home-note-over {
    color: var(--f7-color-red);
}

.home-note-warning {
    color: #8a5a00;
}

.dark .home-note-warning {
    color: #f2b134;
}

.home-note-link {
    color: var(--f7-theme-color);
}
</style>
