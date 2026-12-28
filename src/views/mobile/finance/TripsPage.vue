<template>
    <f7-page ptr class="trips-page" @ptr:refresh="reload" @page:afterin="reload()">
        <f7-navbar>
            <f7-nav-left :back-link="tt('Back')"></f7-nav-left>
            <f7-nav-title :title="tt('Spending limits')"></f7-nav-title>
            <f7-nav-right>
                <screen-help path="/finance/trips" />
                <f7-link icon-f7="plus" :aria-label="tt('New trip')" data-tour="new" @click="openForm()"></f7-link>
            </f7-nav-right>
        </f7-navbar>

        <section-tabs current="/finance/trips" />

        <template #fixed>
            <main-tab-bar active="menu" />
        </template>

        <f7-list strong inset dividers class="trips-list margin-vertical-half skeleton-text" aria-hidden="true" v-if="loading && !trips.length">
            <f7-list-item class="trips-skeleton" title="Trip name" after="00%" :key="index" v-for="index in 2">
                <template #footer>
                    <div>00/00/0000 – 00/00/0000</div>
                    <f7-progressbar class="margin-top-half" :progress="0" />
                    <div class="margin-top-half">Remaining amount</div>
                </template>
            </f7-list-item>
        </f7-list>

        <f7-list strong inset dividers class="margin-vertical-half" v-if="!loading && !trips.length">
            <f7-list-item>
                <template #inner>
                    <EmptyState class="finance-empty-state" illustration="target" :title="tt('No trips yet')" :hint="tt('emptyStateTripsHint')" />
                </template>
            </f7-list-item>
        </f7-list>

        <f7-list strong inset dividers class="trips-list margin-vertical-half" :class="{ 'trips-grown': grown }" :key="trip.id" v-for="trip in trips">
            <f7-list-item class="finance-progress-item" link="#" no-chevron :title="trip.name" @click="openDetail(trip)">
                <template #after>
                    <span :class="`finance-text-${getTripLevel(trip)}`">{{ formatPercent(getTripPercent(trip)) }}</span>
                </template>
                <template #footer>
                    <div>{{ getPeriod(trip) }} · {{ getPhaseName(trip) }}</div>
                    <div>{{ formatCents(trip.spent) }} / {{ formatCents(trip.budget) }}</div>
                    <f7-progressbar class="margin-top-half" :progress="Math.min(getTripPercent(trip), 100)"
                                    :style="{ '--f7-progressbar-progress-color': getBarColor(trip) }" />
                    <div class="margin-top-half" :class="{ 'finance-text-over': trip.spent > trip.budget }">{{ getRemainingText(trip) }}</div>
                    <div class="margin-top-half" v-if="trip.otherCurrencyExcluded">{{ tt('tripOtherCurrencyExcluded') }}</div>
                </template>
            </f7-list-item>
            <f7-list-button :title="tt('Add expense')" @click="addExpense(trip)"></f7-list-button>
        </f7-list>

        <f7-block class="margin-vertical-half text-color-gray finance-page-hint">{{ tt('tripsPageHint') }}</f7-block>

        <f7-popup push swipe-to-close :opened="showForm" @popup:closed="showForm = false">
            <f7-page>
                <f7-navbar>
                    <f7-nav-left><f7-link popup-close :text="tt('Cancel')"></f7-link></f7-nav-left>
                    <f7-nav-title :title="form.id ? tt('Edit trip') : tt('New trip')"></f7-nav-title>
                    <f7-nav-right>
                        <f7-link :class="{ disabled: !request || submitting }" :text="tt('Save')" @click="submit"></f7-link>
                    </f7-nav-right>
                </f7-navbar>
                <f7-list strong inset dividers>
                    <f7-list-input type="text" maxlength="64" :label="tt('Trip name')" :placeholder="tt('e.g. Beach in January')"
                                   :value="form.name" @input="form.name = $event.target.value" />
                    <f7-list-input type="date" :label="tt('Start date')"
                                   :value="form.startDate" @input="form.startDate = $event.target.value" />
                    <f7-list-input type="date" :label="tt('End date')" :min="form.startDate"
                                   :value="form.endDate" @input="form.endDate = $event.target.value" />
                    <f7-list-input type="text" inputmode="decimal" :label="tt('Trip budget')"
                                   :value="budgetText" @input="setBudget($event.target.value)" />
                </f7-list>
            </f7-page>
        </f7-popup>

        <f7-popup push swipe-to-close :opened="showDetail" @popup:closed="showDetail = false">
            <f7-page>
                <f7-navbar>
                    <f7-nav-left><f7-link popup-close :text="tt('Close')"></f7-link></f7-nav-left>
                    <f7-nav-title :title="detail?.name ?? ''"></f7-nav-title>
                </f7-navbar>
                <f7-list strong inset dividers>
                    <f7-list-item :title="tt('No expenses in this trip yet')" v-if="detail && !detail.expenses.length"></f7-list-item>
                    <f7-list-item link="#" no-chevron :key="expense.id" v-for="expense in detail?.expenses ?? []"
                                  :title="expense.comment || getCategoryName(expense.categoryId)"
                                  :footer="`${getCategoryName(expense.categoryId)} · ${formatTime(expense.time)}`"
                                  @click="editExpense(expense.id)">
                        <template #after><span class="text-expense">{{ formatCents(expense.amount, expense.currency) }}</span></template>
                    </f7-list-item>
                </f7-list>
                <f7-list strong inset dividers v-if="detail">
                    <f7-list-button :title="tt('Edit trip')" @click="editTrip"></f7-list-button>
                    <f7-list-button color="red" :title="tt('Delete trip')" @click="remove"></f7-list-button>
                </f7-list>
            </f7-page>
        </f7-popup>
    </f7-page>
</template>

<script setup lang="ts">
import ScreenHelp from '@/components/mobile/ScreenHelp.vue';
import MainTabBar from '@/components/mobile/MainTabBar.vue';
import SectionTabs from '@/components/mobile/SectionTabs.vue';
import EmptyState from '@/components/common/EmptyState.vue';
import { ref } from 'vue';
import type { Router } from 'framework7/types';

import { useI18nUIComponents } from '@/lib/ui/mobile.ts';
import { useTripsPageBase } from '@/views/base/finance/TripsPageBase.ts';

import { TransactionType } from '@/core/transaction.ts';
import type { TripSummaryResponse } from '@/models/finance_trip.ts';
import { getTripLevel, getTripPercent } from '@/lib/finance_trips.ts';
import { parseAmountTextToCents } from '@/lib/finance_amount_text.ts';
import { useGrownOnce } from '@/lib/grown_once.ts';

const props = defineProps<{
    f7router: Router.Router;
}>();

const { showToast, showConfirm } = useI18nUIComponents();
const {
    tt, loading, submitting, trips, detail, form, showForm, request,
    load, loadDetail, openForm: openTripForm, save, deleteTrip,
    formatCents, formatPercent, formatTime, getPeriod, getPhaseName, getRemainingText, getCategoryName
} = useTripsPageBase();

// the bars fill once; after that they only go from the old value to the new one
const grown = useGrownOnce(() => trips.value.length > 0);

const budgetText = ref<string>('');
const showDetail = ref<boolean>(false);

function handleError(error: unknown, fallback: string): void {
    const e = error as { response?: { data?: { errorMessage?: string } }, processed?: boolean };

    if (!e?.processed) {
        showToast(e?.response?.data?.errorMessage || fallback);
    }
}

function reload(done?: () => void): void {
    load().catch(error => handleError(error, 'Unable to retrieve trips')).finally(() => done?.());
}

function getBarColor(trip: TripSummaryResponse): string {
    const level = getTripLevel(trip);
    // green is only for money that came in: a healthy bar keeps the theme color (direcao-visual.md)
    return level === 'over' ? 'var(--f7-color-red)' : level === 'warning' ? '#f2b134' : '';
}

function openForm(trip?: TripSummaryResponse): void {
    budgetText.value = trip ? (trip.budget / 100).toFixed(2).replace('.', ',') : '';
    openTripForm(trip);
}

function setBudget(text: string): void {
    budgetText.value = text;
    form.value.budget = parseAmountTextToCents(text) ?? 0;
}

function submit(): void {
    save().then(() => {
        showToast('Trip saved');
        reload();
    }).catch(error => handleError(error, 'Unable to save trip'));
}

function openDetail(trip: TripSummaryResponse): void {
    loadDetail(trip.id).then(() => {
        showDetail.value = true;
    }).catch(error => handleError(error, 'Unable to retrieve trips'));
}

function editTrip(): void {
    const trip = detail.value;
    showDetail.value = false;

    if (trip) {
        openForm(trip);
    }
}

function remove(): void {
    const trip = detail.value;

    if (!trip) {
        return;
    }

    showConfirm('tripDeleteConfirm', () => {
        deleteTrip(trip).then(() => {
            showDetail.value = false;
            showToast('Trip deleted');
            reload();
        }).catch(error => handleError(error, 'Unable to delete trip'));
    });
}

function addExpense(trip: TripSummaryResponse): void {
    props.f7router.navigate(`/transaction/add?type=${TransactionType.Expense}&tagIds=${trip.tagId}&noTransactionDraft=true`);
}

function editExpense(id: string): void {
    showDetail.value = false;
    props.f7router.navigate(`/transaction/edit?id=${id}&type=${TransactionType.Expense}`);
}
</script>

<style>
@media (prefers-reduced-motion: no-preference) {
    :root:not(.ebk-still) .trips-page .trips-list .progressbar > span {
        transition: transform 500ms var(--ebk-glide);
    }

    :root:not(.ebk-still) .trips-page .trips-grown .progressbar > span {
        animation: none;
    }
}
</style>
