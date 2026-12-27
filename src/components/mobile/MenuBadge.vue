<template>
    <span class="menu-badge ebk-tone-badge" :class="`ebk-tone--${tone || 'slate'}`">
        <menu-icon :name="icon" />
    </span>
</template>

<script setup lang="ts">
import MenuIcon from './MenuIcon.vue';

import type { MenuIconName } from '@/consts/menu_icon.ts';

defineProps<{ icon: MenuIconName, tone?: 'primary' | 'slate' }>();
</script>

<style>
/* Rows of the Menu and of its groups. */
.menu-list {
    --f7-list-item-min-height: 56px;
}

.menu-list .item-title {
    white-space: normal;
    font-weight: 600;
}

.menu-list .item-footer {
    white-space: normal;
    font-weight: 400;
}

/* Rows with a switch are not links: they line up with the ones that are. */
.menu-list > ul > li > .item-content {
    margin-inline: 8px;
}

.menu-list .menu-badge {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 40px;
    height: 40px;
    border-radius: 12px;
}

.menu-list .menu-badge .menu-icon {
    width: 22px;
    height: 22px;
}

.menu-list .menu-status {
    color: var(--f7-color-red);
    font-size: 13px;
    font-weight: 700;
    white-space: nowrap;
}
</style>
