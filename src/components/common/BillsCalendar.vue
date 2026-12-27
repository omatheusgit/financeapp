<template>
    <div class="bills-cal">
        <div class="bills-cal__head" aria-hidden="true">
            <span :key="weekday" v-for="(label, weekday) in weekdayLabels" class="bills-cal__weekday">{{ label }}</span>
        </div>
        <div class="bills-cal__week" :key="weekIndex" v-for="(week, weekIndex) in weeks">
            <template :key="`${cell.month}-${cell.day}`" v-for="cell in week">
                <span class="bills-cal__cell bills-cal__cell--outside" v-if="!cell.inMonth"></span>
                <button type="button" class="bills-cal__cell" v-else
                        :class="{
                            'bills-cal__cell--selected': cell.day === selectedDay,
                            'bills-cal__cell--today': cell.day === todayDay,
                            'bills-cal__cell--overdue': hasOverdue(cell.day)
                        }"
                        :aria-label="cellLabel(cell.day)"
                        :aria-pressed="cell.day === selectedDay"
                        @click="emit('select', cell.day)">
                    <span class="bills-cal__day">{{ cell.day }}</span>
                    <span class="bills-cal__dots">
                        <span :key="kind" v-for="kind in getDayKinds(itemsByDay[cell.day])"
                              class="bills-dot" :class="`bills-dot--${kind}`"></span>
                    </span>
                </button>
            </template>
        </div>
        <div class="bills-cal__legend">
            <span :key="kind" v-for="kind in kinds" class="bills-cal__legend-item">
                <span class="bills-dot" :class="`bills-dot--${kind}`"></span>{{ kindLabel(kind) }}
            </span>
        </div>
    </div>
</template>

<script setup lang="ts">
import { computed } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import { arrangeArrayWithNewStartIndex } from '@/lib/common.ts';
import {
    buildMonthGrid,
    getDayKinds,
    type BillsCalendarItem,
    type BillsCalendarItemKind
} from '@/lib/bills_calendar.ts';

const props = defineProps<{
    year: number;
    month: number;
    firstDayOfWeek: number;
    itemsByDay: Record<number, BillsCalendarItem[]>;
    selectedDay: number | null;
    todayDay: number | null;
}>();

const emit = defineEmits<{
    (e: 'select', day: number): void;
}>();

const { tt, getAllShortWeekdayNames } = useI18n();

const kinds: BillsCalendarItemKind[] = ['bill', 'statement', 'installment'];

const weeks = computed(() => buildMonthGrid(props.year, props.month, props.firstDayOfWeek));
const weekdayLabels = computed<string[]>(() => arrangeArrayWithNewStartIndex(getAllShortWeekdayNames(), props.firstDayOfWeek));

function kindLabel(kind: BillsCalendarItemKind): string {
    return kind === 'bill' ? tt('Bill') : kind === 'statement' ? tt('Statement') : tt('Installment');
}

function hasOverdue(day: number): boolean {
    return !!props.itemsByDay[day]?.some(item => item.overdue);
}

function cellLabel(day: number): string {
    const count = props.itemsByDay[day]?.length ?? 0;
    return count > 0 ? `${day} · ${count}` : `${day}`;
}
</script>

<style>
.bills-dot {
    display: inline-block;
    width: 7px;
    height: 7px;
    border-radius: 50%;
    flex: none;
}

.bills-dot--bill {
    background: #2f4cc0;
}

.bills-dot--statement {
    background: #0ea5e9;
}

.bills-dot--installment {
    background: #c026d3;
}

.dark .bills-dot--bill,
.v-theme--dark .bills-dot--bill {
    background: var(--ebk-dark-brand);
}

.dark .bills-dot--statement,
.v-theme--dark .bills-dot--statement {
    background: #38bdf8;
}

.dark .bills-dot--installment,
.v-theme--dark .bills-dot--installment {
    background: #e879f9;
}

.bills-cal {
    width: 100%;
    max-width: 520px;
    user-select: none;
}

.bills-cal__head,
.bills-cal__week {
    display: grid;
    grid-template-columns: repeat(7, minmax(0, 1fr));
    gap: 4px;
}

.bills-cal__week {
    margin-top: 4px;
}

.bills-cal__weekday {
    text-align: center;
    font-size: 12px;
    font-weight: 600;
    padding: 4px 0;
    opacity: 0.65;
}

.bills-cal__cell {
    appearance: none;
    border: 0;
    background: transparent;
    color: inherit;
    font: inherit;
    border-radius: 12px;
    height: 48px;
    padding: 4px 0 3px;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: space-between;
    cursor: pointer;
    transition: background-color 160ms ease, transform 160ms var(--ebk-spring, ease);
}

.bills-cal__cell--outside {
    cursor: default;
}

button.bills-cal__cell:hover {
    background: color-mix(in srgb, currentColor 8%, transparent);
}

button.bills-cal__cell:focus-visible {
    outline: 2px solid var(--f7-theme-color, rgb(var(--v-theme-primary, 47, 76, 192)));
    outline-offset: 1px;
}

.bills-cal__day {
    font-size: 14px;
    font-variant-numeric: tabular-nums;
    min-width: 26px;
    height: 26px;
    line-height: 26px;
    text-align: center;
    border-radius: 13px;
}

.bills-cal__cell--today .bills-cal__day {
    box-shadow: inset 0 0 0 1.5px var(--f7-theme-color, rgb(var(--v-theme-primary, 47, 76, 192)));
}

.bills-cal__cell--overdue .bills-cal__day {
    color: #c62a2f;
    font-weight: 700;
}

.dark .bills-cal__cell--overdue .bills-cal__day,
.v-theme--dark .bills-cal__cell--overdue .bills-cal__day {
    color: var(--ebk-dark-expense);
}

.bills-cal__cell--selected {
    background: color-mix(in srgb, var(--f7-theme-color, rgb(var(--v-theme-primary, 47, 76, 192))) 16%, transparent);
}

.bills-cal__cell--selected .bills-cal__day {
    background: var(--f7-theme-color, rgb(var(--v-theme-primary, 47, 76, 192)));
    color: #fff;
    box-shadow: none;
}

.dark .bills-cal__cell--selected .bills-cal__day,
.v-theme--dark .bills-cal__cell--selected .bills-cal__day {
    color: var(--ebk-dark-on-brand);
}

.bills-cal__dots {
    display: flex;
    gap: 3px;
    height: 7px;
}

.bills-cal__legend {
    display: flex;
    flex-wrap: wrap;
    justify-content: center;
    gap: 6px 16px;
    margin-top: 12px;
    font-size: 12px;
    opacity: 0.75;
}

.bills-cal__legend-item {
    display: inline-flex;
    align-items: center;
    gap: 6px;
}

@media (max-width: 480px) {
    .bills-cal__cell {
        height: 44px;
    }

    .bills-cal__legend {
        margin-top: 8px;
    }
}

@media (prefers-reduced-motion: reduce) {
    .bills-cal__cell {
        transition: none;
    }
}
</style>
