<template>
    <main-page-layout no-navbar>
        <template #page-actions>
            <v-btn density="compact" color="default" variant="text" class="ms-2"
                   :aria-label="tt('Refresh')" :icon="true" :loading="loading" @click="reload">
                <template #loader>
                    <v-progress-circular indeterminate size="20"/>
                </template>
                <v-icon :icon="mdiRefresh" size="24" />
                <v-tooltip activator="parent">{{ tt('Refresh') }}</v-tooltip>
            </v-btn>
            <v-btn color="primary" variant="tonal" rounded="pill" :prepend-icon="mdiPlus"
                   :disabled="loading || submitting" data-tour="new" @click="openForm()">{{ tt('New trip') }}</v-btn>
        </template>

        <template #content>
            <v-row class="match-height">
                <v-col cols="12">
                    <v-card>
                        <v-card-text>
                            <div class="text-medium-emphasis mb-4">{{ tt('tripsPageHint') }}</div>

                            <EmptyState illustration="target" :title="tt('No trips yet')" :hint="tt('emptyStateTripsHint')"
                                        v-if="!loading && trips.length < 1" />

                            <v-row aria-hidden="true" v-if="loading && trips.length < 1">
                                <v-col cols="12" md="6" lg="4" :key="index" v-for="index in 3">
                                    <v-skeleton-loader class="ebk-inner-card ebk-skeleton" type="list-item-two-line, article, actions" />
                                </v-col>
                            </v-row>

                            <v-row class="ebk-grow-once" :class="{ 'ebk-grown': grown }">
                                <v-col cols="12" md="6" lg="4" :key="trip.id" v-for="trip in trips">
                                    <v-card variant="flat" class="ebk-inner-card h-100 d-flex flex-column trip-card">
                                        <v-card-item>
                                            <v-card-title class="text-wrap">{{ trip.name }}</v-card-title>
                                            <v-card-subtitle class="text-wrap">{{ getPeriod(trip) }} · {{ getPhaseName(trip) }}</v-card-subtitle>
                                            <template #append>
                                                <v-btn density="compact" variant="text" :icon="true" :aria-label="tt('Edit')"
                                                       :disabled="submitting" @click="openForm(trip)">
                                                    <v-icon :icon="mdiPencilOutline" size="20" />
                                                    <v-tooltip activator="parent">{{ tt('Edit') }}</v-tooltip>
                                                </v-btn>
                                                <v-btn density="compact" variant="text" :icon="true" :aria-label="tt('Delete')"
                                                       :disabled="submitting" @click="remove(trip)">
                                                    <v-icon :icon="mdiDeleteOutline" size="20" />
                                                    <v-tooltip activator="parent">{{ tt('Delete') }}</v-tooltip>
                                                </v-btn>
                                            </template>
                                        </v-card-item>
                                        <v-card-text class="flex-grow-1">
                                            <div class="d-flex align-center justify-space-between mb-1">
                                                <span class="text-h6 text-expense">{{ formatCents(trip.spent) }}</span>
                                                <span>{{ formatPercent(getTripPercent(trip)) }}</span>
                                            </div>
                                            <v-progress-linear height="6" rounded class="ebk-bar" :color="getColor(trip)"
                                                               :model-value="Math.min(getTripPercent(trip), 100)" />
                                            <div class="mt-3">{{ getRemainingText(trip) }}</div>
                                            <div class="text-medium-emphasis">{{ tt('format.misc.tripBudget', { amount: formatCents(trip.budget) }) }}</div>
                                            <div class="text-medium-emphasis mt-1" v-if="trip.otherCurrencyExcluded">{{ tt('tripOtherCurrencyExcluded') }}</div>
                                        </v-card-text>
                                        <v-card-actions>
                                            <v-btn color="primary" variant="flat" :prepend-icon="mdiPlus"
                                                   :disabled="submitting" @click="addExpense(trip)">{{ tt('Add expense') }}</v-btn>
                                            <v-btn variant="text" :disabled="submitting" @click="openExpenses(trip)">
                                                {{ tt('format.misc.tripExpenses', { count: trip.count }) }}
                                            </v-btn>
                                        </v-card-actions>
                                    </v-card>
                                </v-col>
                            </v-row>
                        </v-card-text>
                    </v-card>
                </v-col>
            </v-row>

            <v-dialog width="500" v-model="showForm">
                <v-card class="pa-2">
                    <template #title>{{ form.id ? tt('Edit trip') : tt('New trip') }}</template>
                    <v-card-text>
                        <v-row>
                            <v-col cols="12">
                                <v-text-field :label="tt('Trip name')" :placeholder="tt('e.g. Beach in January')"
                                              :counter="64" maxlength="64" v-model="form.name" />
                            </v-col>
                            <v-col cols="6">
                                <v-text-field type="date" :label="tt('Start date')" v-model="form.startDate" />
                            </v-col>
                            <v-col cols="6">
                                <v-text-field type="date" :label="tt('End date')" :min="form.startDate" v-model="form.endDate" />
                            </v-col>
                            <v-col cols="12">
                                <amount-input :label="tt('Trip budget')" :currency="defaultCurrency" :show-currency="true"
                                              :persistent-placeholder="true" v-model="form.budget" />
                            </v-col>
                        </v-row>
                    </v-card-text>
                    <v-card-actions class="justify-end">
                        <v-btn variant="text" :disabled="submitting" @click="showForm = false">{{ tt('Cancel') }}</v-btn>
                        <v-btn data-enter-submit color="primary" variant="flat" :loading="submitting" :disabled="!request || submitting" @click="submit">{{ tt('Save') }}</v-btn>
                    </v-card-actions>
                </v-card>
            </v-dialog>

            <v-dialog width="600" v-model="showExpenses">
                <v-card class="pa-2">
                    <template #title>{{ detail?.name }}</template>
                    <v-card-text>
                        <div class="text-medium-emphasis" v-if="detail && !detail.expenses.length">{{ tt('No expenses in this trip yet') }}</div>
                        <v-list v-else>
                            <v-list-item :key="expense.id" v-for="expense in detail?.expenses ?? []" @click="editExpense(expense)"
                                         :title="expense.comment || getCategoryName(expense.categoryId)"
                                         :subtitle="`${getCategoryName(expense.categoryId)} · ${formatTime(expense.time)}`">
                                <template #append>
                                    <span class="text-expense">{{ formatCents(expense.amount, expense.currency) }}</span>
                                </template>
                            </v-list-item>
                        </v-list>
                    </v-card-text>
                    <v-card-actions class="justify-end">
                        <v-btn variant="text" @click="showExpenses = false">{{ tt('Close') }}</v-btn>
                    </v-card-actions>
                </v-card>
            </v-dialog>

            <edit-dialog ref="editDialog" :type="TransactionEditPageType.Transaction" />
            <confirm-dialog ref="confirmDialog"/>
        </template>
    </main-page-layout>
</template>

<script setup lang="ts">
import MainPageLayout from '@/components/desktop/MainPageLayout.vue';
import EmptyState from '@/components/common/EmptyState.vue';
import ConfirmDialog from '@/components/desktop/ConfirmDialog.vue';
import EditDialog from '@/views/desktop/transactions/list/dialogs/EditDialog.vue';

import { useTemplateRef, ref } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import { useTripsPageBase } from '@/views/base/finance/TripsPageBase.ts';
import { TransactionEditPageType } from '@/views/base/transactions/TransactionEditPageBase.ts';
import { useDesktopPageStore } from '@/stores/desktopPage.ts';

import { TransactionType } from '@/core/transaction.ts';
import type { TripExpenseResponse, TripSummaryResponse } from '@/models/finance_trip.ts';
import { getTripLevel, getTripPercent } from '@/lib/finance_trips.ts';
import { useGrownOnce } from '@/lib/grown_once.ts';

import { mdiPlus, mdiRefresh, mdiPencilOutline, mdiDeleteOutline } from '@mdi/js';

type ConfirmDialogType = InstanceType<typeof ConfirmDialog>;
type EditDialogType = InstanceType<typeof EditDialog>;

const { tt } = useI18n();
const desktopPageStore = useDesktopPageStore();

const confirmDialog = useTemplateRef<ConfirmDialogType>('confirmDialog');
const editDialog = useTemplateRef<EditDialogType>('editDialog');
const showExpenses = ref<boolean>(false);

const {
    loading, submitting, trips, detail, form, showForm, request, defaultCurrency,
    load, loadDetail, openForm, save, deleteTrip,
    formatCents, formatPercent, formatTime, getPeriod, getPhaseName, getRemainingText, getCategoryName
} = useTripsPageBase();

const grown = useGrownOnce(() => trips.value.length > 0);

function getColor(trip: TripSummaryResponse): string {
    const level = getTripLevel(trip);
    return level === 'over' ? 'error' : level === 'warning' ? 'warning' : 'primary';
}

function handleError(error: unknown, fallback: string): void {
    const e = error as { response?: { data?: { errorMessage?: string } }, processed?: boolean };

    if (e?.response?.data?.errorMessage) {
        desktopPageStore.addErrorToast({ error: e.response.data as never });
    } else if (!e?.processed) {
        desktopPageStore.addErrorToast(fallback);
    }
}

function reload(): void {
    load().catch(error => handleError(error, 'Unable to retrieve trips'));
}

function submit(): void {
    save().then(() => {
        desktopPageStore.addToast('Trip saved');
        reload();
    }).catch(error => handleError(error, 'Unable to save trip'));
}

function remove(trip: TripSummaryResponse): void {
    confirmDialog.value?.open('tripDeleteConfirm').then(() => {
        deleteTrip(trip).then(() => {
            desktopPageStore.addToast('Trip deleted');
            reload();
        }).catch(error => handleError(error, 'Unable to delete trip'));
    }).catch(() => {
        // dialog cancelled
    });
}

function openExpenses(trip: TripSummaryResponse): void {
    loadDetail(trip.id).then(() => {
        showExpenses.value = true;
    }).catch(error => handleError(error, 'Unable to retrieve trips'));
}

function openEntry(options: { id?: string, type: TransactionType, tagIds?: string, noTransactionDraft?: boolean }): void {
    editDialog.value?.open(options).then(result => {
        if (result && result.message) {
            desktopPageStore.addToast(result.message);
        }

        reload();
    }).catch(error => {
        if (error) {
            handleError(error, 'Unable to retrieve trips');
        }
    });
}

function addExpense(trip: TripSummaryResponse): void {
    openEntry({ type: TransactionType.Expense, tagIds: trip.tagId, noTransactionDraft: true });
}

function editExpense(expense: TripExpenseResponse): void {
    showExpenses.value = false;
    openEntry({ id: expense.id, type: TransactionType.Expense });
}

reload();
</script>
