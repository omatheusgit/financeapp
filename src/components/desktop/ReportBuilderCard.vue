<template>
    <v-card>
        <template #title>
            <div data-tour="report-builder" class="title-and-toolbar d-flex align-center">
                <v-icon :icon="mdiTuneVariant" class="me-2" />
                <span>{{ tt('Build your own') }}</span>
                <explain-tip :title="tt('Build your own')" :text="tt('explain.reportBuilder')" />
            </div>
        </template>

        <v-card-text class="report-builder">
            <div class="text-title-small mb-2">{{ tt('Ready questions') }}</div>
            <div class="report-builder-chips">
                <v-chip :key="question.kind" v-for="question in readyQuestions" :color="question.active ? 'primary' : undefined"
                        :variant="question.active ? 'flat' : 'tonal'" role="button" :aria-pressed="question.active"
                        @click="update(question.query)">{{ question.title }}</v-chip>
            </div>

            <v-row class="mt-2">
                <v-col cols="12" md="5">
                    <div class="text-title-small mt-2 mb-2">{{ tt('What?') }}</div>
                    <div class="report-builder-chips" role="group" :aria-label="tt('What?')">
                        <v-chip :key="option.id" v-for="option in categoryOptions" v-bind="chipState(query.categoryId === option.id)"
                                @click="update({ categoryId: option.id })">{{ option.name }}</v-chip>
                    </div>
                    <div class="text-title-small mt-4 mb-2">{{ tt('When?') }}</div>
                    <div class="report-builder-chips" role="group" :aria-label="tt('When?')">
                        <v-chip :key="option.value" v-for="option in monthOptions" v-bind="chipState(query.months === option.value)"
                                @click="update({ months: option.value })">{{ option.name }}</v-chip>
                    </div>
                    <div class="text-title-small mt-4 mb-2">{{ tt('Which days of the week?') }}</div>
                    <div class="report-builder-chips" role="group" :aria-label="tt('Which days of the week?')">
                        <v-chip v-bind="chipState(!query.weekdays.length)" @click="update({ weekdays: [] })">{{ tt('Every day') }}</v-chip>
                        <v-chip :key="day.value" v-for="day in dayOptions" v-bind="chipState(query.weekdays.includes(day.value))"
                                @click="toggleDay(day.value)">{{ day.name }}</v-chip>
                    </div>
                    <div class="text-title-small mt-4 mb-2">{{ tt('View') }}</div>
                    <div class="report-builder-chips" role="group" :aria-label="tt('View')">
                        <v-chip :key="option.value" v-for="option in viewOptions" v-bind="chipState(query.view === option.value)"
                                @click="update({ view: option.value })">{{ option.name }}</v-chip>
                    </div>
                    <div class="mt-4" v-if="hasFixedBills && !query.categoryId">
                        <v-chip v-bind="chipState(query.withoutFixed)" @click="update({ withoutFixed: !query.withoutFixed })">{{ tt('Without fixed bills') }}</v-chip>
                        <p class="text-body-small text-medium-emphasis mt-2">{{ tt('format.misc.fixedBillCategories', { categories: fixedCategoryNames }) }}</p>
                    </div>
                    <p class="text-body-small text-medium-emphasis mt-2">{{ tt('Card purchases count on the day of the purchase.') }}</p>
                </v-col>

                <v-col cols="12" md="7">
                    <div class="report-builder-result" aria-live="polite">
                        <template v-if="failed">
                            <p class="text-body-medium text-error">{{ tt('Could not load this report.') }}</p>
                            <v-btn class="mt-2" variant="tonal" @click="retry">{{ tt('Retry') }}</v-btn>
                        </template>
                        <v-skeleton-loader type="heading, list-item@3" v-else-if="loading || !result" />
                        <div :class="{ 'report-builder-updating': !ready }" :aria-busy="!ready" v-else>
                            <p class="report-builder-answer">{{ answer }}</p>

                            <div class="text-center py-6" v-if="empty">
                                <p class="text-body-medium">{{ canWiden ? tt('Nothing to draw here. Try a longer period or every day.') : tt('Nothing to draw here. Add an expense or choose another category.') }}</p>
                                <v-btn class="mt-3" color="primary" v-if="canWiden" @click="widen">{{ tt('See 12 months, every day') }}</v-btn>
                            </div>
                            <template v-else-if="query.view === 'total'">
                                <p class="text-headline-medium font-weight-bold text-expense mt-3">{{ formatTotal() }}</p>
                                <p class="text-body-medium">{{ totalDetail }}</p>
                                <v-progress-linear rounded height="8" color="primary" class="ebk-bar mt-2" :model-value="result.sharePercent" v-if="result.sharePercent !== null" />
                            </template>
                            <ul class="report-builder-bars" v-else>
                                <li :key="bar.key" v-for="bar in bars">
                                    <span class="report-builder-label">{{ bar.label }}</span>
                                    <span class="report-builder-track"><span :class="{ 'report-builder-highlight': bar.highlight }" :style="{ width: `${bar.percent}%` }"></span></span>
                                    <span class="report-builder-value">{{ bar.value }}</span>
                                </li>
                            </ul>

                            <p class="report-builder-warning text-body-medium mt-3" :key="warning" v-for="warning in warnings">{{ warning }}</p>
                            <p class="text-body-small text-medium-emphasis mt-2" :key="note" v-for="note in notes">{{ note }}</p>
                        </div>
                    </div>
                </v-col>
            </v-row>
        </v-card-text>
    </v-card>
</template>

<script setup lang="ts">
import ExplainTip from '@/components/desktop/ExplainTip.vue';

import { useI18n } from '@/locales/helpers.ts';
import type { ReportBuilder } from '@/views/base/finance/ReportBuilderBase.ts';

import { mdiTuneVariant } from '@mdi/js';

const props = defineProps<{ builder: ReportBuilder, loading: boolean }>();

const { tt } = useI18n();
const {
    query, categoryOptions, monthOptions, dayOptions, viewOptions, readyQuestions, hasFixedBills, fixedCategoryNames,
    ready, failed, result, empty, canWiden, answer, bars, totalDetail, warnings, notes,
    update, toggleDay, widen, retry, formatTotal
} = props.builder;

function chipState(selected: boolean) {
    return {
        color: selected ? 'primary' : undefined,
        variant: selected ? 'flat' as const : 'outlined' as const,
        role: 'button',
        'aria-pressed': selected
    };
}
</script>

<style scoped>
.report-builder-chips {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
}

.report-builder-result {
    padding: 16px;
    border-radius: 16px;
    background-color: rgb(var(--v-theme-background));
}

.report-builder-answer {
    font-family: var(--ebk-heading-font);
    font-size: 1.2rem;
    font-weight: 600;
    line-height: 1.35;
}

.report-builder-bars {
    list-style: none;
    padding: 0;
    margin-top: 12px;
}

.report-builder-bars li {
    display: grid;
    grid-template-columns: minmax(40px, max-content) minmax(0, 1fr) 110px;
    align-items: center;
    gap: 12px;
    min-height: 30px;
}

.report-builder-label {
    min-width: 112px;
}

.report-builder-track {
    height: 10px;
    border-radius: 8px;
    background-color: rgba(var(--v-theme-on-surface), 0.08);
}

.report-builder-track span {
    display: block;
    height: 100%;
    border-radius: 8px;
    background-color: rgb(var(--v-theme-primary));
}

.report-builder-track span.report-builder-highlight {
    background-color: var(--ebk-lime);
}

.v-theme--dark .report-builder-track span.report-builder-highlight {
    background-color: #c2dcf8;
}

.report-builder-value {
    text-align: end;
    white-space: nowrap;
    font-variant-numeric: tabular-nums;
    font-weight: 600;
}

.report-builder-warning {
    border-inline-start: 4px solid rgb(var(--v-theme-warning));
    padding: 4px 10px;
}

.report-builder-updating {
    opacity: 0.55;
}

@media (prefers-reduced-motion: no-preference) {
    .report-builder-track span {
        transition: width 500ms var(--ebk-ease-slide);
    }
}
</style>
