<template>
    <main-page-layout no-navbar>
        <template #page-actions>
            <v-btn density="compact" color="default" variant="text" class="ms-2"
                   :aria-label="tt('Refresh')" :icon="true" :disabled="loading || submitting"
                   :loading="loading" @click="reload">
                <template #loader>
                    <v-progress-circular indeterminate size="20"/>
                </template>
                <v-icon :icon="mdiRefresh" size="24" />
                <v-tooltip activator="parent">{{ tt('Refresh') }}</v-tooltip>
            </v-btn>
            <v-btn color="primary" variant="tonal" rounded="pill" :prepend-icon="mdiPlus"
                   :disabled="loading || submitting" data-tour="new" @click="openAddDialog">{{ tt('New installment purchase') }}</v-btn>
            <v-btn color="default" variant="outlined" :disabled="loading || submitting"
                   @click="generateNow">{{ tt('Post due installments now') }}</v-btn>
        </template>

        <template #content>
            <v-row class="match-height">
                <v-col cols="12">
                    <v-card>
                        <v-card-text>
                            <div class="text-medium-emphasis mb-4">{{ tt('installmentsPageHint') }}</div>

                            <EmptyState illustration="receipt" :title="tt('No installment purchases yet')" :hint="tt('emptyStateInstallmentsHint')"
                                        v-if="!loading && plans.length < 1" />

                            <v-row aria-hidden="true" v-if="loading && plans.length < 1">
                                <v-col cols="12" md="6" lg="4" :key="index" v-for="index in 3">
                                    <v-skeleton-loader class="ebk-inner-card ebk-skeleton" type="list-item-two-line, article" />
                                </v-col>
                            </v-row>

                            <v-card variant="flat" class="ebk-inner-card mb-4" v-if="outlook && outlook.peak">
                                <v-card-item>
                                    <v-card-title>{{ tt('installmentsOutlookTitle') }}</v-card-title>
                                    <v-card-subtitle class="text-wrap">
                                        {{ tt('installmentsOutlookSummary', { total: formatDefault(outlook.totalPending), month: getOutlookMonthLabel(outlook.peak), amount: formatDefault(outlook.peak.total) }) }}
                                    </v-card-subtitle>
                                </v-card-item>
                                <v-card-text>
                                    <div class="d-flex flex-wrap ga-2">
                                        <v-chip :key="`${m.year}-${m.month}`" :color="isOutlookPeak(m) ? 'warning' : 'primary'"
                                                :variant="m.total > 0 ? 'tonal' : 'outlined'" v-for="m in outlook.months">
                                            {{ getOutlookMonthLabel(m) }}: {{ formatDefault(m.total) }}
                                            <v-tooltip activator="parent" v-if="m.items.length">
                                                <div :key="`${item.planId}-${item.number}`" v-for="item in m.items">{{ item.description }} {{ item.number }}/{{ item.count }}: {{ formatDefault(item.amount) }}</div>
                                            </v-tooltip>
                                        </v-chip>
                                    </div>
                                    <div class="text-body-2 mt-3" :key="e.planId" v-for="e in outlook.endings">
                                        {{ tt('installmentsOutlookEnds', { name: e.description, month: getOutlookMonthLabel({ year: e.lastYear, month: e.lastMonth }) }) }}
                                    </div>
                                    <div class="text-caption text-medium-emphasis mt-3">{{ tt('installmentsOutlookHint') }}</div>
                                </v-card-text>
                            </v-card>

                            <v-row class="ebk-grow-once" :class="{ 'ebk-grown': grown }">
                                <v-col cols="12" md="6" lg="4" :key="plan.id" v-for="plan in plans">
                                    <v-card variant="flat" class="ebk-inner-card installment-card h-100">
                                        <v-card-item>
                                            <template #append>
                                                <v-btn density="compact" color="default" variant="text" :icon="true" :aria-label="tt('Edit')"
                                                       :disabled="loading || submitting" @click="openEditDialog(plan)">
                                                    <v-icon :icon="mdiPencilOutline" size="20" />
                                                    <v-tooltip activator="parent">{{ tt('Edit') }}</v-tooltip>
                                                </v-btn>
                                                <v-btn density="compact" color="default" variant="text" class="ms-1" :icon="true" :aria-label="tt('Delete')"
                                                       :disabled="loading || submitting" @click="remove(plan)">
                                                    <v-icon :icon="mdiDeleteOutline" size="20" />
                                                    <v-tooltip activator="parent">{{ tt('Delete') }}</v-tooltip>
                                                </v-btn>
                                            </template>
                                            <v-card-title class="text-wrap">{{ plan.description }}</v-card-title>
                                            <v-card-subtitle>{{ getAccountName(plan.accountId) }} · {{ getCategoryName(plan.categoryId) }}</v-card-subtitle>
                                            <v-chip size="small" class="mt-2" :prepend-icon="mdiTarget" v-if="getPlanGoalName(plan)">{{ tt('Goal (installment)', { name: getPlanGoalName(plan) }) }}</v-chip>
                                        </v-card-item>
                                        <v-card-text>
                                            <div class="d-flex align-center justify-space-between mb-1">
                                                <span class="text-h6">{{ plan.progress?.paid ?? 0 }}/{{ plan.count }}</span>
                                                <span>{{ formatPercent(plan.progress?.percent ?? 0) }}</span>
                                            </div>
                                            <v-progress-linear color="primary" height="6" rounded class="ebk-bar"
                                                               :model-value="plan.progress?.percent ?? 0" />
                                            <div class="d-flex justify-space-between mt-3">
                                                <span class="text-medium-emphasis">{{ tt('Paid') }}</span>
                                                <span>{{ formatCents(plan.progress?.paidAmount ?? 0, plan.accountId) }}</span>
                                            </div>
                                            <div class="d-flex justify-space-between">
                                                <span class="text-medium-emphasis">{{ tt('Remaining') }}</span>
                                                <span>{{ formatCents(plan.progress?.remaining ?? 0, plan.accountId) }}</span>
                                            </div>
                                            <div class="d-flex justify-space-between">
                                                <span class="text-medium-emphasis">{{ tt('Total') }}</span>
                                                <span>{{ formatCents(plan.totalAmount, plan.accountId) }}</span>
                                            </div>
                                            <div class="d-flex justify-space-between mt-2" v-if="plan.progress?.nextNumber">
                                                <span class="text-medium-emphasis">{{ tt('Next installment') }}</span>
                                                <span>{{ plan.progress.nextNumber }}/{{ plan.count }} · {{ formatCents(plan.progress.nextAmount ?? 0, plan.accountId) }} · {{ formatDueDate(plan.progress.nextDueUnixTime, plan.timezoneUtcOffset) }}</span>
                                            </div>
                                            <div class="mt-2 text-success" v-else>{{ tt('Fully paid') }}</div>
                                        </v-card-text>
                                    </v-card>
                                </v-col>
                            </v-row>
                        </v-card-text>
                    </v-card>
                </v-col>
            </v-row>

            <v-dialog width="560" v-model="showAddDialog">
                <v-card class="pa-2">
                    <template #title>{{ editing ? tt('Edit installment purchase') : tt('New installment purchase') }}</template>
                    <v-card-text>
                        <v-form>
                            <v-row>
                                <v-col cols="12">
                                    <v-text-field :label="tt('What did you buy?')" :placeholder="tt('e.g. Fridge')"
                                                  :counter="maxDescriptionLength" v-model="form.description" />
                                </v-col>
                                <v-col cols="12" v-if="!editing">
                                    <v-btn-toggle class="w-100" color="primary" variant="outlined" density="comfortable" divided mandatory v-model="form.amountMode">
                                        <v-btn class="flex-grow-1" value="total">{{ tt('I know the total') }}</v-btn>
                                        <v-btn class="flex-grow-1" value="installment">{{ tt('I know the installment') }}</v-btn>
                                    </v-btn-toggle>
                                </v-col>
                                <v-col cols="12" sm="6">
                                    <amount-input :label="tt(form.amountMode === 'installment' ? 'Installment amount' : 'Total amount')" :currency="selectedCurrency" :show-currency="true" :disabled="locked"
                                                  :persistent-placeholder="true" v-model="form.amount" />
                                </v-col>
                                <v-col cols="6" sm="3">
                                    <v-text-field :label="tt('Installments')" type="number" min="1" max="360" :disabled="locked" v-model.number="form.count" />
                                </v-col>
                                <v-col cols="6" sm="3">
                                    <v-text-field :label="tt('Which one is next?')" type="number" min="1" :max="form.count" v-model.number="form.nextNumber"
                                                  v-if="form.amountMode === 'installment'" />
                                    <v-text-field :label="tt('Already paid')" type="number" min="0" :disabled="locked" v-model.number="form.alreadyPaid" v-else />
                                </v-col>
                                <v-col cols="12">
                                    <v-select :label="tt('Card or account')" item-title="name" item-value="id"
                                              :items="availableAccounts" v-model="form.accountId" />
                                </v-col>
                                <v-col cols="12">
                                    <two-column-select primary-key-field="id" primary-value-field="id" primary-title-field="name"
                                                 primary-icon-field="icon" primary-icon-type-field="iconType" primary-icon-type="category" primary-color-field="color"
                                                 primary-hidden-field="hidden" primary-sub-items-field="subCategories"
                                                 secondary-key-field="id" secondary-value-field="id" secondary-title-field="name"
                                                 secondary-icon-field="icon" secondary-icon-type-field="iconType" secondary-icon-type="category" secondary-color-field="color"
                                                 secondary-hidden-field="hidden"
                                                 :enable-filter="true" :filter-placeholder="tt('Find category')" :filter-no-items-text="tt('No available category')"
                                                 :show-selection-primary-text="true"
                                                 :custom-selection-primary-text="getTransactionPrimaryCategoryName(form.categoryId, categoriesStore.allTransactionCategories[CategoryType.Expense])"
                                                 :custom-selection-secondary-text="getTransactionSecondaryCategoryName(form.categoryId, categoriesStore.allTransactionCategories[CategoryType.Expense])"
                                                 :label="tt('Category')" :placeholder="tt('Category')"
                                                 :items="categoriesStore.allTransactionCategories[CategoryType.Expense] || []"
                                                 v-model="form.categoryId" />
                                <div class="text-caption text-warning" v-if="!locked && !form.categoryId">{{ tt('Choose a category to save.') }}</div>
                                </v-col>
                                <v-col cols="12">
                                    <v-select :label="tt('Is it for a goal?')" item-title="name" item-value="id"
                                              :items="goalOptions" v-model="form.goalId" />
                                </v-col>
                                <v-col cols="6">
                                    <v-text-field :label="tt('Next due date')" type="month" :disabled="locked" v-model="form.nextDueMonth" />
                                </v-col>
                                <v-col cols="6">
                                    <v-text-field :label="tt('Due day')" type="number" min="1" max="31" v-model.number="form.dueDay" @update:model-value="dueDayTyped = true" />
                                </v-col>
                                <v-col cols="12" v-if="fiadoAvailable">
                                    <fiado-mark-fields :disabled="submitting" v-model="fiadoMarked" v-model:person="fiadoPerson" />
                                </v-col>
                            </v-row>
                        </v-form>
                        <v-alert class="mb-3" type="error" variant="tonal" density="compact" v-if="lentAboveTotal !== null">
                            {{ tt('format.misc.loanAbovePurchaseTotal', { amount: formatDefault(lentAboveTotal) }) }}
                        </v-alert>
                        <div class="text-medium-emphasis" v-if="locked">{{ tt('installmentsLockedHint') }}</div>
                        <div class="text-medium-emphasis" v-else-if="previewText">{{ previewText }}</div>
                    </v-card-text>
                    <v-card-actions class="justify-end">
                        <v-btn variant="text" :disabled="submitting" @click="showAddDialog = false">{{ tt('Cancel') }}</v-btn>
                        <v-btn data-enter-submit color="primary" variant="flat" :loading="submitting" :disabled="!canSubmit || submitting" @click="submit">{{ tt('Save') }}</v-btn>
                    </v-card-actions>
                </v-card>
            </v-dialog>
            <confirm-dialog ref="confirmDialog" />
        </template>
    </main-page-layout>
</template>

<script setup lang="ts">
import EmptyState from '@/components/common/EmptyState.vue';
import ConfirmDialog from '@/components/desktop/ConfirmDialog.vue';
import FiadoMarkFields from '@/components/desktop/FiadoMarkFields.vue';
import { ref, computed, watch, onMounted, useTemplateRef } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import { useAccountsStore } from '@/stores/account.ts';
import { useUserStore } from '@/stores/user.ts';
import { useTransactionCategoriesStore } from '@/stores/transactionCategory.ts';
import { useTransactionsStore } from '@/stores/transaction.ts';
import { useOverviewStore } from '@/stores/overview.ts';
import { useStatisticsStore } from '@/stores/statistics.ts';
import { useExplorersStore } from '@/stores/explorer.ts';
import { useDesktopPageStore } from '@/stores/desktopPage.ts';

import { CategoryType } from '@/core/category.ts';
import { getTransactionPrimaryCategoryName, getTransactionSecondaryCategoryName } from '@/lib/category.ts';
import { TRANSACTION_MAX_AMOUNT } from '@/consts/transaction.ts';
import type { InstallmentPlanResponse, InstallmentPlanCreateRequest, InstallmentOutlookResponse, InstallmentOutlookMonth } from '@/models/finance_installment.ts';
import type { GoalResponse } from '@/models/finance_goal.ts';

import type { CardResponse } from '@/models/finance_bills.ts';

import services from '@/lib/services.ts';
import { generateRandomUUID } from '@/lib/misc.ts';
import { parseBigDecimal } from '@/lib/numeral.ts';
import { getBrowserTimezoneOffsetMinutes, getCurrentUnixTime, parseDateTimeFromUnixTimeWithTimezoneOffset, parseDateTimeFromUnixTimeWithBrowserTimezone } from '@/lib/datetime.ts';
import { useGrownOnce } from '@/lib/grown_once.ts';
import { useFiadoMark } from '@/views/base/finance/loans/fiadoMark.ts';
import { getLentAboveTotal } from '@/lib/finance/loans.ts';
import { getInstallmentSplit, getPurchaseFromInstallment, type InstallmentAmountMode, MAX_INSTALLMENT_DESCRIPTION_LENGTH, DEFAULT_INSTALLMENT_DUE_DAY, getDefaultInstallmentDueDay } from '@/lib/finance/installments.ts';

import { mdiPlus, mdiRefresh, mdiTarget, mdiPencilOutline, mdiDeleteOutline } from '@mdi/js';

interface InstallmentForm {
    description: string;
    amountMode: InstallmentAmountMode;
    amount: number; // the total or one installment, depending on amountMode
    count: number;
    alreadyPaid: number;
    nextNumber: number;
    accountId: string;
    categoryId: string;
    goalId: string;
    nextDueMonth: string;
    dueDay: number;
}

const { tt, formatAmountToLocalizedNumeralsWithCurrency, formatPercentToLocalizedNumerals, formatDateTimeToShortDate, formatDateTimeToGregorianLikeLongYearMonth } = useI18n();

const accountsStore = useAccountsStore();
const userStore = useUserStore();
const categoriesStore = useTransactionCategoriesStore();
const transactionsStore = useTransactionsStore();
const overviewStore = useOverviewStore();
const statisticsStore = useStatisticsStore();
const explorersStore = useExplorersStore();
const desktopPageStore = useDesktopPageStore();

const maxDescriptionLength = MAX_INSTALLMENT_DESCRIPTION_LENGTH;

const loading = ref<boolean>(true);
const submitting = ref<boolean>(false);
const plans = ref<InstallmentPlanResponse[]>([]);
const outlook = ref<InstallmentOutlookResponse | null>(null);
const goals = ref<GoalResponse[]>([]);
const cards = ref<CardResponse[]>([]);
// a day the person typed is never replaced by the card's day
const dueDayTyped = ref<boolean>(false);
const showAddDialog = ref<boolean>(false);
const editing = ref<InstallmentPlanResponse | null>(null);
const confirmDialog = useTemplateRef<InstanceType<typeof ConfirmDialog>>('confirmDialog');
const form = ref<InstallmentForm>(emptyForm());
const grown = useGrownOnce(() => plans.value.length > 0);

const availableAccounts = computed(() => accountsStore.allVisiblePlainAccounts.map(account => ({ id: account.id, name: account.name })));

// Only active goals can receive installments; the plan's own goal stays listed even when it is done.
const goalOptions = computed(() => [
    { id: '', name: tt('None') },
    ...goals.value.filter(goal => goal.status === 'active').map(goal => ({ id: goal.id, name: goal.name }))
]);

// after the first posted installment the amounts and months cannot change (the past stays as it is)
const locked = computed<boolean>(() => !!editing.value?.progress?.createdNumbers?.length);

const selectedCurrency = computed<string>(() => accountsStore.allAccountsMap[form.value.accountId]?.currency ?? '');

const fromInstallment = computed(() => form.value.amountMode === 'installment'
    ? getPurchaseFromInstallment(form.value.amount, form.value.count, form.value.nextNumber) : null);

// NaN fails every range check below, so an incomplete installment form cannot be saved
const totalCents = computed<number>(() => form.value.amountMode === 'installment' ? fromInstallment.value?.totalAmount ?? NaN : form.value.amount);
const alreadyPaid = computed<number>(() => form.value.amountMode === 'installment' ? fromInstallment.value?.alreadyPaid ?? NaN : form.value.alreadyPaid);

const nextDue = computed<{ year: number, month: number } | null>(() => {
    const match = /^(\d{4})-(\d{2})$/.exec(form.value.nextDueMonth);

    if (!match) {
        return null;
    }

    const year = Number(match[1]);
    const month = Number(match[2]);

    return year >= 2000 && month >= 1 && month <= 12 ? { year, month } : null;
});

function isIntegerBetween(value: unknown, min: number, max: number): boolean {
    return typeof value === 'number' && Number.isInteger(value) && value >= min && value <= max;
}

const canSubmit = computed<boolean>(() => {
    const f = form.value;
    return !!f.description.trim() && f.description.length <= maxDescriptionLength
        && isIntegerBetween(totalCents.value, 1, TRANSACTION_MAX_AMOUNT)
        && isIntegerBetween(f.count, 1, 360)
        && isIntegerBetween(alreadyPaid.value, 0, f.count)
        && !!f.accountId && !!f.categoryId && !!nextDue.value
        && isIntegerBetween(f.dueDay, 1, 31);
});

const previewText = computed<string>(() => {
    if (!isIntegerBetween(totalCents.value, 1, TRANSACTION_MAX_AMOUNT) || !isIntegerBetween(form.value.count, 1, 360)) {
        return '';
    }

    if (fromInstallment.value) {
        return tt('format.misc.installmentPreviewOngoing', {
            remaining: fromInstallment.value.remaining,
            count: form.value.count,
            next: form.value.nextNumber,
            amount: formatCents(form.value.amount, form.value.accountId),
            total: formatCents(fromInstallment.value.totalAmount, form.value.accountId)
        });
    }

    const parts = getInstallmentSplit(totalCents.value, form.value.count);

    if (!parts.length) {
        return '';
    }

    const first = parts[0] as number;
    const last = parts[parts.length - 1] as number;
    const withExtraCent = parts.filter(part => part === first).length;

    if (first === last) {
        return tt('format.misc.installmentPreviewEqual', { count: form.value.count, amount: formatCents(first, form.value.accountId) });
    }

    return tt('format.misc.installmentPreviewWithRest', {
        count: form.value.count,
        first: withExtraCent,
        firstAmount: formatCents(first, form.value.accountId),
        amount: formatCents(last, form.value.accountId)
    });
});

function emptyForm(): InstallmentForm {
    const now = new Date();
    const next = new Date(now.getFullYear(), now.getMonth() + 1, 1);

    return {
        description: '',
        amountMode: 'total',
        amount: 0,
        count: 12,
        alreadyPaid: 0,
        nextNumber: 1,
        accountId: '',
        categoryId: '',
        goalId: '',
        nextDueMonth: `${next.getFullYear()}-${String(next.getMonth() + 1).padStart(2, '0')}`,
        dueDay: DEFAULT_INSTALLMENT_DUE_DAY
    };
}

function getAccountName(accountId: string): string {
    return accountsStore.allAccountsMap[accountId]?.name ?? '';
}

function getPlanGoalName(plan: InstallmentPlanResponse): string {
    if (!plan.goalId || plan.goalId === '0') {
        return '';
    }

    return goals.value.find(goal => goal.id === plan.goalId)?.name ?? plan.goalName;
}

function getCategoryName(categoryId: string): string {
    return categoriesStore.allTransactionCategoriesMap[categoryId]?.name ?? '';
}

function formatCents(cents: number, accountId: string): string {
    return formatAmountToLocalizedNumeralsWithCurrency(parseBigDecimal(cents), accountsStore.allAccountsMap[accountId]?.currency ?? '');
}

function formatDefault(cents: number): string {
    return formatAmountToLocalizedNumeralsWithCurrency(parseBigDecimal(cents), userStore.currentUserDefaultCurrency);
}

function getOutlookMonthLabel(m: { year: number, month: number }): string {
    return formatDateTimeToGregorianLikeLongYearMonth(parseDateTimeFromUnixTimeWithBrowserTimezone(Math.floor(new Date(m.year, m.month - 1, 15).getTime() / 1000)));
}

function isOutlookPeak(m: InstallmentOutlookMonth): boolean {
    return !!outlook.value?.peak && outlook.value.peak.year === m.year && outlook.value.peak.month === m.month;
}

function formatPercent(percent: number): string {
    return formatPercentToLocalizedNumerals(percent, 1, '<0.1');
}

// The due date is shown in the plan's time zone and the app's date format, not the browser's.
function formatDueDate(unixTime: number | undefined, timezoneUtcOffset: number): string {
    if (!unixTime) {
        return '';
    }

    return formatDateTimeToShortDate(parseDateTimeFromUnixTimeWithTimezoneOffset(unixTime, timezoneUtcOffset));
}

function handleError(error: unknown, fallback: string): void {
    const e = error as { response?: { data?: { errorMessage?: string } }, processed?: boolean };

    if (e?.response?.data?.errorMessage) {
        desktopPageStore.addErrorToast({ error: e.response.data as never });
    } else if (!e?.processed) {
        desktopPageStore.addErrorToast(fallback);
    }
}

function reload(): Promise<void> {
    loading.value = true;

    return Promise.all([
        accountsStore.loadAllAccounts({ force: false }),
        categoriesStore.loadAllCategories({ force: false }),
        services.getAllInstallmentPlans(),
        services.getAllGoals(),
        services.getInstallmentOutlook(12),
        // only to suggest the due day: the page works without it
        services.getFinanceCards({ year: new Date().getFullYear(), month: new Date().getMonth() + 1 }).catch(() => null)
    ]).then(([, , response, goalsResponse, outlookResponse, cardsResponse]) => {
        plans.value = response.data?.result ?? [];
        outlook.value = outlookResponse.data?.result ?? null;
        goals.value = goalsResponse.data?.result ?? [];
        cards.value = cardsResponse?.data?.result ?? [];
    }).catch(error => {
        handleError(error, 'Unable to retrieve installment purchases');
    }).finally(() => {
        loading.value = false;
    });
}

// a new purchase follows the due day of the chosen card; an existing one keeps its own
watch([() => form.value.accountId, cards], () => {
    if (!editing.value && !dueDayTyped.value) {
        form.value.dueDay = getDefaultInstallmentDueDay(form.value.accountId, cards.value);
    }
});

const { marked: fiadoMarked, person: fiadoPerson, available: fiadoAvailable, reset: resetFiado, take: takeFiado, record: recordFiado } = useFiadoMark(
    () => ({ eligible: !editing.value, accountId: form.value.accountId }),
    message => desktopPageStore.addErrorToast({ message }));

// set while the server refuses a total below what was lent in Fiado
const lentAboveTotal = ref<number | null>(null);
watch(showAddDialog, () => lentAboveTotal.value = null);

// one key per form session: a retried or double submit creates the plan once (issue #175)
let idempotencyKey = generateRandomUUID();

function openAddDialog(): void {
    idempotencyKey = generateRandomUUID();
    editing.value = null;
    dueDayTyped.value = false;
    form.value = emptyForm();
    resetFiado();
    showAddDialog.value = true;
}

function openEditDialog(plan: InstallmentPlanResponse): void {
    editing.value = plan;
    form.value = {
        description: plan.description,
        amountMode: 'total',
        amount: plan.totalAmount,
        count: plan.count,
        alreadyPaid: plan.alreadyPaid,
        nextNumber: plan.alreadyPaid + 1,
        accountId: plan.accountId,
        categoryId: plan.categoryId,
        goalId: plan.goalId && plan.goalId !== '0' ? plan.goalId : '',
        nextDueMonth: `${plan.nextDueYear}-${String(plan.nextDueMonth).padStart(2, '0')}`,
        dueDay: plan.dueDay
    };
    showAddDialog.value = true;
}

function remove(plan: InstallmentPlanResponse): void {
    confirmDialog.value?.open('installmentsDeleteConfirm').then(() => {
        submitting.value = true;

        services.deleteInstallmentPlan(plan.id).then(() => {
            desktopPageStore.addToast('Installment purchase deleted');
            return reload();
        }).catch(error => {
            handleError(error, 'Unable to delete installment purchase');
        }).finally(() => {
            submitting.value = false;
        });
    });
}

function submit(): void {
    if (!canSubmit.value) {
        return;
    }

    const f = form.value;
    const due = nextDue.value;

    if (!due) {
        return;
    }

    const req: InstallmentPlanCreateRequest = {
        description: f.description.trim(),
        totalAmount: totalCents.value,
        count: f.count,
        alreadyPaid: alreadyPaid.value,
        accountId: f.accountId,
        categoryId: f.categoryId,
        goalId: f.goalId || '0',
        goalName: '',
        nextDueYear: due.year,
        nextDueMonth: due.month,
        dueDay: f.dueDay,
        timezoneUtcOffset: editing.value ? editing.value.timezoneUtcOffset : getBrowserTimezoneOffsetMinutes(getCurrentUnixTime())
    };
    const plan = editing.value;

    submitting.value = true;
    lentAboveTotal.value = null;

    const save = plan ? services.modifyInstallmentPlan({ ...req, id: plan.id, goalName: plan.goalName }) : services.addInstallmentPlan(req, idempotencyKey);

    save.then(response => {
        const fiado = takeFiado();
        const created = response.data?.result;

        return fiado && created ? recordFiado(fiado, { sourcePlanId: created.id }, req.totalAmount, req.description) : undefined;
    }).then(() => {
        showAddDialog.value = false;
        desktopPageStore.addToast('Installment purchase saved');
        return reload();
    }).catch(error => {
        lentAboveTotal.value = getLentAboveTotal(error);

        if (lentAboveTotal.value === null) {
            handleError(error, 'Unable to save installment purchase');
        }
    }).finally(() => {
        submitting.value = false;
    });
}

function generateNow(): void {
    submitting.value = true;

    services.generateDueInstallments().then(response => {
        const created = response.data?.result?.created ?? 0;
        const failed = response.data?.result?.failed ?? 0;

        if (failed > 0) {
            desktopPageStore.addErrorToast(tt('format.misc.installmentsFailed', { count: failed }));
        } else {
            desktopPageStore.addToast(tt('format.misc.installmentsPosted', { count: created }));
        }

        if (created > 0) {
            accountsStore.updateAccountListInvalidState(true);
            transactionsStore.updateTransactionListInvalidState(true);
            overviewStore.updateTransactionOverviewInvalidState(true);
            statisticsStore.updateTransactionStatisticsInvalidState(true);
            explorersStore.updateTransactionExplorerInvalidState(true);
        }
        return reload();
    }).catch(error => {
        handleError(error, 'Unable to post due installments');
    }).finally(() => {
        submitting.value = false;
    });
}

onMounted(() => {
    reload();
});
</script>
