<template>
    <!-- One root element, so the page can scroll to this block. -->
    <div class="report-builder-mobile">
        <f7-block-title>
            <span data-tour="report-builder">{{ tt('Build your own') }}</span>
            <explain-tip :title="tt('Build your own')" :text="tt('explain.reportBuilder')" />
        </f7-block-title>

        <f7-block strong inset class="margin-vertical-half">
            <div class="report-builder-title">{{ tt('Ready questions') }}</div>
            <div class="report-builder-chips report-builder-scroll">
                <button type="button" class="report-builder-chip" :key="question.kind" v-for="question in readyQuestions"
                        :aria-pressed="question.active" @click="update(question.query)">{{ question.title }}</button>
            </div>

            <div class="report-builder-result" aria-live="polite">
                <template v-if="failed">
                    <p class="text-color-red">{{ tt('Could not load this report.') }}</p>
                    <f7-button tonal @click="retry">{{ tt('Retry') }}</f7-button>
                </template>
                <div class="skeleton-text" aria-hidden="true" v-else-if="loading || !result">
                    <p class="report-builder-answer">You spent 0000,00 in the last months.</p>
                </div>
                <div :class="{ 'report-builder-updating': !ready }" :aria-busy="!ready" v-else>
                    <p class="report-builder-answer">{{ answer }}</p>

                    <template v-if="empty">
                        <p>{{ canWiden ? tt('Nothing to draw here. Try a longer period or every day.') : tt('Nothing to draw here. Add an expense or choose another category.') }}</p>
                        <f7-button fill v-if="canWiden" @click="widen">{{ tt('See 12 months, every day') }}</f7-button>
                    </template>
                    <template v-else-if="query.view === 'total'">
                        <p class="report-builder-total">{{ formatTotal() }}</p>
                        <p>{{ totalDetail }}</p>
                        <f7-progressbar :progress="result.sharePercent" v-if="result.sharePercent !== null" />
                    </template>
                    <ul class="report-builder-bars" v-else>
                        <li :key="bar.key" v-for="bar in bars">
                            <span>{{ bar.label }}</span>
                            <span class="report-builder-value">{{ bar.value }}</span>
                            <span class="report-builder-track"><span :class="{ 'report-builder-highlight': bar.highlight }" :style="{ width: `${bar.percent}%` }"></span></span>
                        </li>
                    </ul>

                    <p class="report-builder-warning" :key="warning" v-for="warning in warnings">{{ warning }}</p>
                    <p class="report-builder-note" :key="note" v-for="note in notes">{{ note }}</p>
                </div>
            </div>

            <div class="report-builder-title">{{ tt('What?') }}</div>
            <div class="report-builder-chips report-builder-scroll" role="group" :aria-label="tt('What?')">
                <button type="button" class="report-builder-chip" :key="option.id" v-for="option in categoryOptions"
                        :aria-pressed="query.categoryId === option.id" @click="update({ categoryId: option.id })">{{ option.name }}</button>
            </div>
            <div class="report-builder-title">{{ tt('When?') }}</div>
            <div class="report-builder-chips" role="group" :aria-label="tt('When?')">
                <button type="button" class="report-builder-chip" :key="option.value" v-for="option in monthOptions"
                        :aria-pressed="query.months === option.value" @click="update({ months: option.value })">{{ option.name }}</button>
            </div>
            <div class="report-builder-title">{{ tt('Which days of the week?') }}</div>
            <div class="report-builder-chips" role="group" :aria-label="tt('Which days of the week?')">
                <button type="button" class="report-builder-chip" :aria-pressed="!query.weekdays.length"
                        @click="update({ weekdays: [] })">{{ tt('Every day') }}</button>
                <button type="button" class="report-builder-chip" :key="day.value" v-for="day in dayOptions"
                        :aria-pressed="query.weekdays.includes(day.value)" @click="toggleDay(day.value)">{{ day.name }}</button>
            </div>
            <div class="report-builder-title">{{ tt('View') }}</div>
            <div class="report-builder-chips" role="group" :aria-label="tt('View')">
                <button type="button" class="report-builder-chip" :key="option.value" v-for="option in viewOptions"
                        :aria-pressed="query.view === option.value" @click="update({ view: option.value })">{{ option.name }}</button>
            </div>
            <template v-if="hasFixedBills && !query.categoryId">
                <div class="report-builder-chips report-builder-fixed">
                    <button type="button" class="report-builder-chip" :aria-pressed="query.withoutFixed"
                            @click="update({ withoutFixed: !query.withoutFixed })">{{ tt('Without fixed bills') }}</button>
                </div>
                <p class="report-builder-note">{{ tt('format.misc.fixedBillCategories', { categories: fixedCategoryNames }) }}</p>
            </template>
            <p class="report-builder-note">{{ tt('Card purchases count on the day of the purchase.') }}</p>
        </f7-block>
    </div>
</template>

<script setup lang="ts">
import ExplainTip from '@/components/mobile/ExplainTip.vue';

import { useI18n } from '@/locales/helpers.ts';
import type { ReportBuilder } from '@/views/base/finance/ReportBuilderBase.ts';

const props = defineProps<{ builder: ReportBuilder, loading: boolean }>();

const { tt } = useI18n();
const {
    query, categoryOptions, monthOptions, dayOptions, viewOptions, readyQuestions, hasFixedBills, fixedCategoryNames,
    ready, failed, result, empty, canWiden, answer, bars, totalDetail, warnings, notes,
    update, toggleDay, widen, retry, formatTotal
} = props.builder;
</script>

<style scoped>
/* the "i" is taller than the title line */
.report-builder-mobile .block-title {
    overflow: visible;
}

.report-builder-title {
    margin: 14px 0 8px;
    font-weight: 600;
}

.report-builder-title:first-child {
    margin-top: 0;
}

.report-builder-chips {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
}

.report-builder-scroll {
    flex-wrap: nowrap;
    overflow-x: auto;
    padding-bottom: 4px;
}

.report-builder-chip {
    flex: none;
    width: auto;
    min-height: 40px;
    padding: 6px 12px;
    border: 1px solid rgba(127, 127, 127, 0.4);
    border-radius: 999px;
    background: transparent;
    color: inherit;
    font: inherit;
    font-size: 0.9rem;
    white-space: nowrap;
    cursor: pointer;
}

.report-builder-chip[aria-pressed='true'] {
    border-color: var(--f7-button-fill-bg-color, var(--f7-theme-color));
    background-color: var(--f7-button-fill-bg-color, var(--f7-theme-color));
    color: var(--f7-button-fill-text-color, #fff);
    font-weight: 600;
}

.report-builder-result {
    margin-top: 12px;
    padding: 12px;
    border-radius: 16px;
    background-color: rgba(127, 127, 127, 0.08);
}

.report-builder-result p {
    margin: 8px 0;
}

.report-builder-result p.report-builder-answer {
    margin-top: 0;
    font-family: var(--ebk-heading-font);
    font-size: 1.05rem;
    font-weight: 600;
    line-height: 1.35;
}

.report-builder-result p.report-builder-total {
    font-size: 1.6rem;
    font-weight: 700;
}

.report-builder-bars {
    list-style: none;
    padding: 0;
    margin: 12px 0 0;
}

.report-builder-bars li {
    display: flex;
    flex-wrap: wrap;
    justify-content: space-between;
    gap: 4px 8px;
    padding: 5px 0;
}

.report-builder-value {
    margin-inline-start: auto;
    white-space: nowrap;
    font-variant-numeric: tabular-nums;
    font-weight: 600;
}

.report-builder-track {
    width: 100%;
    height: 8px;
    border-radius: 4px;
    background-color: rgba(127, 127, 127, 0.15);
}

.report-builder-track span {
    display: block;
    height: 100%;
    border-radius: 4px;
    background-color: var(--f7-theme-color);
}

.report-builder-track span.report-builder-highlight {
    background-color: var(--ebk-lime);
}

.dark .report-builder-track span.report-builder-highlight {
    background-color: #c2dcf8;
}

.report-builder-warning {
    border-inline-start: 4px solid var(--f7-color-orange);
    padding: 4px 10px;
}

.report-builder-note {
    margin: 8px 0 0;
    font-size: 0.8rem;
    opacity: 0.7;
}

.report-builder-fixed {
    margin-top: 14px;
}

.report-builder-updating {
    opacity: 0.55;
}

@media (prefers-reduced-motion: no-preference) {
    :global(:root:not(.ebk-still)) .report-builder-track span {
        transition: width 500ms var(--ebk-glide);
    }
}
</style>
