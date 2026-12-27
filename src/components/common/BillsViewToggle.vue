<template>
    <div class="bills-toggle" role="group" :aria-label="tt('Bills and statements')">
        <button type="button" class="bills-toggle__btn" :class="{ 'bills-toggle__btn--on': modelValue === mode }"
                :aria-pressed="modelValue === mode" :key="mode" v-for="mode in modes"
                @click="emit('update:modelValue', mode)">{{ mode === 'list' ? tt('List view') : tt('Calendar view') }}</button>
    </div>
</template>

<script setup lang="ts">
import { useI18n } from '@/locales/helpers.ts';
import type { BillsViewMode } from '@/lib/bills_calendar.ts';

defineProps<{
    modelValue: BillsViewMode;
}>();

const emit = defineEmits<{
    (e: 'update:modelValue', value: BillsViewMode): void;
}>();

const { tt } = useI18n();
const modes: BillsViewMode[] = ['list', 'calendar'];
</script>

<style>
.bills-toggle {
    display: inline-flex;
    padding: 3px;
    border-radius: 10px;
    background: color-mix(in srgb, currentColor 9%, transparent);
}

.bills-toggle__btn {
    appearance: none;
    border: 0;
    background: transparent;
    color: inherit;
    font: inherit;
    font-size: 14px;
    font-weight: 600;
    padding: 6px 16px;
    border-radius: 8px;
    cursor: pointer;
    transition: background-color 160ms ease, color 160ms ease;
}

.bills-toggle__btn--on {
    background: var(--f7-theme-color, rgb(var(--v-theme-primary, 47, 76, 192)));
    color: #fff;
}

.dark .bills-toggle__btn--on,
.v-theme--dark .bills-toggle__btn--on {
    color: var(--ebk-dark-on-brand);
}

.bills-toggle__btn:focus-visible {
    outline: 2px solid var(--f7-theme-color, rgb(var(--v-theme-primary, 47, 76, 192)));
    outline-offset: 2px;
}

@media (prefers-reduced-motion: reduce) {
    .bills-toggle__btn {
        transition: none;
    }
}
</style>
