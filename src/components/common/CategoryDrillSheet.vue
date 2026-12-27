<template>
    <div class="drill-sheet" role="region" :aria-label="view?.name || tt('Biggest entries')" aria-live="polite">
        <template v-if="view">
            <div class="drill-sheet__head">
                <span class="ebk-tone-badge ebk-tone--primary" v-if="view.icon">
                    <ItemIcon :icon-type="getCategoryIconType(view.iconType)" :icon-id="view.icon" :color="view.color" />
                </span>
                <div class="drill-sheet__title">
                    <span class="drill-sheet__name">{{ view.name }}</span>
                    <span class="drill-sheet__period">{{ periodText }}</span>
                </div>
            </div>

            <div class="drill-sheet__total">
                <span class="drill-sheet__amount">{{ formatCents(view.request.categoryCents, view.request.hideAmounts) }}</span>
                <span class="drill-sheet__share">{{ shareText }}</span>
            </div>

            <div class="drill-sheet__bar" aria-hidden="true">
                <div class="drill-sheet__bar-fill" :style="{ width: Math.max(2, Math.min(100, view.summary.sharePercent)) + '%' }"></div>
            </div>

            <div class="drill-sheet__section">{{ tt('Biggest entries') }}</div>
            <p class="drill-sheet__empty" v-if="!view.summary.entries.length">{{ tt('No entries in this period') }}</p>
            <ul class="drill-sheet__list" v-else>
                <li class="drill-sheet__row" :key="entry.id" v-for="entry in view.summary.entries">
                    <span class="drill-sheet__date">{{ formatEntryDate(entry) }}</span>
                    <span class="drill-sheet__desc" :title="entry.description">{{ entry.description || '-' }}</span>
                    <span class="drill-sheet__entry-amount">{{ formatCents(entry.cents, view.request.hideAmounts) }}</span>
                </li>
            </ul>

            <button type="button" class="drill-sheet__all" @click="emit('view-all', view.listRoute)">
                {{ view.summary.count > view.summary.entries.length ? tt('format.misc.drillSeeAllCount', { count: view.summary.count }) : tt('See all entries') }}
            </button>
        </template>

        <div class="drill-sheet__skeleton" aria-busy="true" v-else-if="loading">
            <span class="drill-sheet__skeleton-line" :key="idx" v-for="idx in 5"></span>
        </div>
    </div>
</template>

<script setup lang="ts">
import { computed } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import { type CategoryDrillView, useCategoryDrillBase } from '@/views/base/finance/CategoryDrillBase.ts';

import { getCategoryIconType } from '@/lib/icon.ts';

const props = defineProps<{
    view: CategoryDrillView | null;
    loading?: boolean;
}>();

const emit = defineEmits<{
    (e: 'view-all', route: string): void;
}>();

const { tt, formatPercentToLocalizedNumerals } = useI18n();
const { formatCents, formatEntryDate, formatUnixDate } = useCategoryDrillBase();

const periodText = computed<string>(() => props.view ? `${formatUnixDate(props.view.request.minTime)} - ${formatUnixDate(props.view.request.maxTime)}` : '');

const shareText = computed<string>(() => {
    if (!props.view) {
        return '';
    }

    const percent = formatPercentToLocalizedNumerals(props.view.summary.sharePercent, 1, '<0.1');
    return tt(props.view.request.shareOf === 'limit' ? 'format.misc.drillShareOfLimit' : 'format.misc.drillShareOfSpending', { percent });
});
</script>

<style>
.drill-sheet {
    --drill-expense: #c62a2f;
    --drill-expense-bar: #e5484d;
    display: flex;
    flex-direction: column;
    gap: 8px;
    min-width: 0;
}

.dark .drill-sheet,
.theme-dark .drill-sheet,
.v-theme--dark .drill-sheet {
    --drill-expense: var(--ebk-dark-expense);
    --drill-expense-bar: var(--ebk-dark-expense);
}

.drill-sheet__head {
    display: flex;
    align-items: center;
    gap: 12px;
}

.drill-sheet__title {
    display: flex;
    flex-direction: column;
    min-width: 0;
}

.drill-sheet__name {
    font-size: 1.125rem;
    font-weight: 700;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
}

.drill-sheet__period,
.drill-sheet__share,
.drill-sheet__date {
    font-size: 0.8125rem;
    opacity: 0.75;
}

.drill-sheet__date {
    white-space: nowrap;
}

.drill-sheet__total {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    gap: 4px 12px;
}

.drill-sheet__amount {
    font-size: 1.5rem;
    font-weight: 700;
    font-variant-numeric: tabular-nums;
    color: var(--drill-expense);
}

.drill-sheet__bar {
    height: 6px;
    border-radius: 3px;
    background: rgba(127, 127, 127, 0.18);
    overflow: hidden;
}

.drill-sheet__bar-fill {
    height: 100%;
    border-radius: 3px;
    background: var(--drill-expense-bar);
}

.drill-sheet__section {
    margin-top: 8px;
    font-size: 0.75rem;
    font-weight: 600;
    letter-spacing: 0.04em;
    text-transform: uppercase;
    opacity: 0.75;
}

.drill-sheet__list {
    margin: 0;
    padding: 0;
    list-style: none;
}

.drill-sheet__row {
    display: grid;
    grid-template-columns: auto minmax(0, 1fr) auto;
    align-items: baseline;
    gap: 8px;
    padding: 8px 0;
}

.drill-sheet__row + .drill-sheet__row {
    border-top: 1px solid rgba(127, 127, 127, 0.18);
}

.drill-sheet__desc {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
}

.drill-sheet__entry-amount {
    font-variant-numeric: tabular-nums;
    font-weight: 600;
}

.drill-sheet__empty {
    margin: 0;
    opacity: 0.75;
}

.drill-sheet__all {
    margin-top: 8px;
    min-height: 44px;
    border: 0;
    border-radius: 8px;
    background: #2f4cc0;
    color: #fff;
    font: inherit;
    font-weight: 600;
    cursor: pointer;
}

.dark .drill-sheet__all,
.theme-dark .drill-sheet__all,
.v-theme--dark .drill-sheet__all {
    background: var(--ebk-dark-brand);
    color: var(--ebk-dark-on-brand);
}

.drill-sheet__all:focus-visible {
    outline: 2px solid currentColor;
    outline-offset: 2px;
}

.drill-sheet__skeleton {
    display: flex;
    flex-direction: column;
    gap: 12px;
    padding: 8px 0;
}

.drill-sheet__skeleton-line {
    height: 18px;
    border-radius: 6px;
    background: rgba(127, 127, 127, 0.18);
}

@media (prefers-reduced-motion: no-preference) {
    .drill-sheet__bar-fill {
        transition: width 180ms ease;
    }
}
</style>
