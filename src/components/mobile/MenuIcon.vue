<template>
    <!-- "icon" keeps the sizes and spacing Framework7 gives to its own icons. -->
    <i class="icon menu-icon" aria-hidden="true">
        <svg viewBox="0 0 24 24"><path :d="MENU_ICON_PATHS[name]" fill="currentColor" /></svg>
    </i>
</template>

<script setup lang="ts">
import { MENU_ICON_PATHS, type MenuIconName } from '@/consts/menu_icon.ts';

defineProps<{ name: MenuIconName }>();
</script>

<style>
.menu-icon {
    display: inline-block;
    width: 24px;
    height: 24px;
}

.menu-icon svg {
    display: block;
    width: 100%;
    height: 100%;
}
</style>
