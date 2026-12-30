<template>
    <f7-page ptr class="installments-page" @ptr:refresh="reload">
        <f7-navbar>
            <f7-nav-left :back-link="tt('Back')"></f7-nav-left>
            <f7-nav-title :title="tt('Bills and statements')"></f7-nav-title>
            <f7-nav-right>
                <screen-help path="/finance/installments" />
                <f7-link icon-f7="plus" :aria-label="tt('New installment purchase')" data-tour="new" @click="openForm"></f7-link>
            </f7-nav-right>
        </f7-navbar>

        <section-tabs current="/finance/installments" />

        <template #fixed>
            <main-tab-bar active="menu" />
        </template>

        <f7-list strong inset dividers class="installments-list margin-vertical-half" :class="{ 'skeleton-text': loading && !plans.length, 'installments-grown': grown }">
            <template v-if="loading && !plans.length">
                <f7-list-item aria-hidden="true" class="installments-skeleton" title="Purchase name" :key="index" v-for="index in 3">
                    <template #media><span class="ebk-tone-badge"></span></template>
                    <template #footer>
                        <div>Account · 0000,00</div>
                        <f7-progressbar class="margin-top-half" :progress="0" />
                        <div class="margin-top-half">Next installment: 00/00</div>
                    </template>
                </f7-list-item>
            </template>
            <f7-list-item v-if="!loading && !plans.length">
                <template #inner>
                    <EmptyState class="finance-empty-state" illustration="receipt" :title="tt('No installment purchases yet')" :hint="tt('emptyStateInstallmentsHint')" />
                </template>
            </f7-list-item>
            <f7-list-item class="finance-progress-item installments-row" link="#" no-chevron swipeout
                          :key="plan.id" v-for="plan in plans" :title="plan.description" @click="openActions(plan)">
                <template #media>
                    <span class="ebk-tone-badge" :class="`ebk-tone--${getCategoryTone(getCategory(plan.categoryId)?.type ?? CategoryType.Expense)}`">
                        <ItemIcon :icon-type="getCategoryIconType(getCategory(plan.categoryId)?.iconType)"
                                  :icon-id="getCategory(plan.categoryId)?.icon ?? ''" :color="getCategory(plan.categoryId)?.color"
                                  v-if="getCategory(plan.categoryId)?.icon" />
                        <f7-icon f7="calendar_badge_plus" v-else></f7-icon>
                    </span>
                </template>
                <template #after>
                    <span>{{ plan.progress?.paid ?? 0 }}/{{ plan.count }}</span>
                </template>
                <template #footer>
                    <div v-if="getPlanGoalName(plan)">{{ tt('Goal (installment)', { name: getPlanGoalName(plan) }) }}</div>
                    <div>{{ getAccountName(plan.accountId) }} · {{ tt('Total') }} {{ formatCents(plan.totalAmount, currencyOf(plan.accountId)) }}</div>
                    <f7-progressbar class="margin-top-half" :progress="plan.progress?.percent ?? 0" />
                    <div class="margin-top-half" v-if="plan.progress?.nextNumber">
                        {{ tt('Next installment') }}: {{ plan.progress.nextNumber }}/{{ plan.count }} · {{ formatCents(plan.progress.nextAmount ?? 0, currencyOf(plan.accountId)) }} · {{ formatDate(plan.progress.nextDueUnixTime) }}
                    </div>
                    <div class="margin-top-half finance-text-ok" v-else>{{ tt('Fully paid') }}</div>
                    <div>{{ tt('Remaining') }}: {{ formatCents(plan.progress?.remaining ?? 0, currencyOf(plan.accountId)) }}</div>
                </template>
                <f7-swipeout-actions right>
                    <f7-swipeout-button color="red" :text="tt('Delete')" @click="remove(plan)"></f7-swipeout-button>
                </f7-swipeout-actions>
            </f7-list-item>
        </f7-list>

        <f7-block-title v-if="outlook && outlook.peak">{{ tt('installmentsOutlookTitle') }}</f7-block-title>
        <f7-block class="margin-vertical-half" v-if="outlook && outlook.peak">
            {{ tt('installmentsOutlookSummary', { total: formatCents(outlook.totalPending), month: getOutlookMonthLabel(outlook.peak), amount: formatCents(outlook.peak.total) }) }}
        </f7-block>
        <f7-list strong inset dividers class="margin-vertical-half" v-if="outlook && outlook.peak">
            <f7-list-item :key="`${m.year}-${m.month}`" :title="getOutlookMonthLabel(m)"
                          :footer="m.items.length ? tt('installmentsOutlookItems', { count: m.items.length }) : ''"
                          :class="{ 'finance-text-over': isOutlookPeak(m) }" v-for="m in outlook.months.filter(x => x.total > 0)">
                <template #after><span class="text-expense">{{ formatCents(m.total) }}</span></template>
                <template #text v-if="isOutlookPeak(m)">{{ tt('installmentsOutlookPeakTag') }}</template>
            </f7-list-item>
            <f7-list-item :key="e.planId" :title="tt('installmentsOutlookEnds', { name: e.description, month: getOutlookMonthLabel({ year: e.lastYear, month: e.lastMonth }) })" v-for="e in outlook.endings"></f7-list-item>
        </f7-list>
        <f7-block class="margin-vertical-half text-color-gray finance-page-hint" v-if="outlook && outlook.peak">{{ tt('installmentsOutlookHint') }}</f7-block>

        <f7-block class="margin-vertical-half">
            <f7-button large round tonal :class="{ disabled: loading || submitting }" @click="generateNow">{{ tt('Post due installments now') }}</f7-button>
        </f7-block>
        <f7-block class="margin-vertical-half text-color-gray finance-page-hint">{{ tt('installmentsPageHint') }}</f7-block>

        <f7-actions :opened="showActions" @actions:closed="showActions = false">
            <f7-actions-group>
                <f7-actions-label>{{ actionPlan?.description }}</f7-actions-label>
                <f7-actions-button @click="openEditForm(actionPlan)">{{ tt('Edit') }}</f7-actions-button>
                <f7-actions-button color="red" @click="remove(actionPlan)">{{ tt('Delete') }}</f7-actions-button>
            </f7-actions-group>
            <f7-actions-group>
                <f7-actions-button bold>{{ tt('Cancel') }}</f7-actions-button>
            </f7-actions-group>
        </f7-actions>

        <f7-popup push swipe-to-close :opened="showForm" @popup:closed="showForm = false">
            <f7-page>
                <f7-navbar>
                    <f7-nav-left><f7-link popup-close :text="tt('Cancel')"></f7-link></f7-nav-left>
                    <f7-nav-title :title="editing ? tt('Edit installment purchase') : tt('New installment purchase')"></f7-nav-title>
                    <f7-nav-right>
                        <f7-link :class="{ disabled: !canSubmit || submitting }" :text="tt('Save')" @click="submit"></f7-link>
                    </f7-nav-right>
                </f7-navbar>
                <f7-block class="margin-vertical-half" v-if="!editing">
                    <f7-segmented strong tag="div">
                        <f7-button :active="form.amountMode === 'total'" @click="form.amountMode = 'total'">{{ tt('I know the total') }}</f7-button>
                        <f7-button :active="form.amountMode === 'installment'" @click="form.amountMode = 'installment'">{{ tt('I know the installment') }}</f7-button>
                    </f7-segmented>
                </f7-block>
                <f7-list strong inset dividers>
                    <f7-list-input type="text" :label="tt('What did you buy?')" :placeholder="tt('e.g. Fridge')"
                                   :maxlength="maxDescriptionLength"
                                   :value="form.description" @input="form.description = $event.target.value" />
                    <f7-list-input type="text" inputmode="decimal" :label="tt(form.amountMode === 'installment' ? 'Installment amount' : 'Total amount')" :disabled="locked"
                                   :value="form.amountText" @input="form.amountText = $event.target.value" />
                    <f7-list-input type="number" inputmode="numeric" :label="tt('Installments')" min="1" max="360" :disabled="locked"
                                   :value="form.count" @input="form.count = Number($event.target.value)" />
                    <f7-list-input type="number" inputmode="numeric" :label="tt('Which one is next?')" min="1" :max="form.count" key="next-number"
                                   :value="form.nextNumber" @input="form.nextNumber = Number($event.target.value)"
                                   v-if="form.amountMode === 'installment'" />
                    <f7-list-input type="number" inputmode="numeric" :label="tt('Already paid')" min="0" :disabled="locked" key="already-paid"
                                   :value="form.alreadyPaid" @input="form.alreadyPaid = Number($event.target.value)" v-else />
                    <f7-list-input type="select" :label="tt('Card or account')"
                                   :value="form.accountId" @change="form.accountId = $event.target.value">
                        <option value="">-</option>
                        <option :key="account.id" :value="account.id" v-for="account in accountsStore.allVisiblePlainAccounts">{{ account.name }}</option>
                    </f7-list-input>
                    <f7-list-item class="list-item-with-header-and-title list-item-title-hide-overflow" link="#" no-chevron
                                  :header="tt('Category')" @click="showCategorySheet = true">
                        <template #title>
                            <div class="list-item-custom-title" v-if="form.categoryId">
                                <span>{{ getTransactionPrimaryCategoryName(form.categoryId, categoriesStore.allTransactionCategories[CategoryType.Expense]) }}</span>
                                <f7-icon class="category-separate-icon icon-with-direction" f7="chevron_right"></f7-icon>
                                <span>{{ getTransactionSecondaryCategoryName(form.categoryId, categoriesStore.allTransactionCategories[CategoryType.Expense]) }}</span>
                            </div>
                            <div class="list-item-custom-title" v-else>
                                <span>{{ tt('None') }}</span>
                            </div>
                        </template>
                        <tree-view-selection-sheet primary-key-field="id" primary-title-field="name"
                                                   primary-icon-field="icon" primary-icon-type-field="iconType" primary-icon-type="category" primary-color-field="color"
                                                   primary-hidden-field="hidden" primary-sub-items-field="subCategories"
                                                   secondary-key-field="id" secondary-value-field="id" secondary-title-field="name"
                                                   secondary-icon-field="icon" secondary-icon-type-field="iconType" secondary-icon-type="category" secondary-color-field="color"
                                                   secondary-hidden-field="hidden"
                                                   :enable-filter="true" :filter-placeholder="tt('Find category')" :filter-no-items-text="tt('No available category')"
                                                   :items="categoriesStore.allTransactionCategories[CategoryType.Expense] || []"
                                                   v-model:show="showCategorySheet"
                                                   v-model="form.categoryId">
                        </tree-view-selection-sheet>
                    </f7-list-item>
                    <f7-list-input type="select" :label="tt('Is it for a goal?')"
                                   :value="form.goalId" @change="form.goalId = $event.target.value">
                        <option value="">{{ tt('None') }}</option>
                        <option :key="goal.id" :value="goal.id" v-for="goal in activeGoals">{{ goal.name }}</option>
                    </f7-list-input>
                    <f7-list-input type="month" :label="tt('Next due date')" :disabled="locked"
                                   :value="form.nextDueMonth" @input="form.nextDueMonth = $event.target.value" />
                    <f7-list-input type="number" inputmode="numeric" :label="tt('Due day')" min="1" max="31"
                                   :value="form.dueDay" @input="form.dueDay = Number($event.target.value); dueDayTyped = true" />
                </f7-list>
                <f7-block class="margin-vertical-half" v-if="fiadoAvailable">
                    <fiado-mark-fields v-model="fiadoMarked" v-model:person="fiadoPerson" />
                </f7-block>
                <f7-block class="text-color-orange margin-bottom-half" v-if="!locked && !form.categoryId">{{ tt('Choose a category to save.') }}</f7-block>
                <f7-block class="text-color-gray" v-if="locked">{{ tt('installmentsLockedHint') }}</f7-block>
                <f7-block class="text-color-gray" v-else-if="previewText">{{ previewText }}</f7-block>
            </f7-page>
        </f7-popup>
    </f7-page>
</template>

<script setup lang="ts">
import ScreenHelp from '@/components/mobile/ScreenHelp.vue';
import MainTabBar from '@/components/mobile/MainTabBar.vue';
import SectionTabs from '@/components/mobile/SectionTabs.vue';
import EmptyState from '@/components/common/EmptyState.vue';
import FiadoMarkFields from '@/components/mobile/FiadoMarkFields.vue';
import { ref, computed, watch } from 'vue';

import { useMobileFinancePage } from './financePageHelpers.ts';
import { useI18nUIComponents } from '@/lib/ui/mobile.ts';

import { useAccountsStore } from '@/stores/account.ts';
import { useTransactionCategoriesStore } from '@/stores/transactionCategory.ts';
import { useTransactionsStore } from '@/stores/transaction.ts';
import { useOverviewStore } from '@/stores/overview.ts';
import { useStatisticsStore } from '@/stores/statistics.ts';

import type { TransactionCategory } from '@/models/transaction_category.ts';
import { CategoryType } from '@/core/category.ts';
import { TRANSACTION_MAX_AMOUNT } from '@/consts/transaction.ts';
import type { InstallmentPlanResponse, InstallmentOutlookResponse, InstallmentOutlookMonth } from '@/models/finance_installment.ts';
import type { GoalResponse } from '@/models/finance_goal.ts';

import type { CardResponse } from '@/models/finance_bills.ts';

import services from '@/lib/services.ts';
import { generateRandomUUID } from '@/lib/misc.ts';
import { getCategoryIconType } from '@/lib/icon.ts';
import { getTransactionPrimaryCategoryName, getTransactionSecondaryCategoryName } from '@/lib/category.ts';
import { getBrowserTimezoneOffsetMinutes, getCurrentUnixTime, parseDateTimeFromUnixTimeWithBrowserTimezone } from '@/lib/datetime.ts';
import { useI18n } from '@/locales/helpers.ts';
import { getInstallmentSplit, getPurchaseFromInstallment, type InstallmentAmountMode, MAX_INSTALLMENT_DESCRIPTION_LENGTH, DEFAULT_INSTALLMENT_DUE_DAY, getDefaultInstallmentDueDay } from '@/lib/finance/installments.ts';
import { parseAmountTextToCents } from '@/lib/finance_amount_text.ts';
import { getCategoryTone } from '@/lib/tone.ts';
import { useGrownOnce } from '@/lib/grown_once.ts';
import { useFiadoMark } from '@/views/base/finance/loans/fiadoMark.ts';
import { getLentAboveTotal } from '@/lib/finance/loans.ts';

interface InstallmentForm {
    description: string;
    amountMode: InstallmentAmountMode;
    amountText: string; // the total or one installment, depending on amountMode
    count: number;
    alreadyPaid: number;
    nextNumber: number;
    accountId: string;
    categoryId: string;
    goalId: string;
    nextDueMonth: string; // yyyy-MM
    dueDay: number;
}

const { tt, showToast, currencyOf, formatCents, formatDate, getAccountName, handleError } = useMobileFinancePage();

const accountsStore = useAccountsStore();
const categoriesStore = useTransactionCategoriesStore();
const transactionsStore = useTransactionsStore();
const overviewStore = useOverviewStore();
const statisticsStore = useStatisticsStore();

const loading = ref<boolean>(true);
const submitting = ref<boolean>(false);
const { formatDateTimeToGregorianLikeLongYearMonth } = useI18n();
const { showAlert, showConfirm } = useI18nUIComponents();
const showActions = ref<boolean>(false);
const actionPlan = ref<InstallmentPlanResponse | null>(null);
const editing = ref<InstallmentPlanResponse | null>(null);
// after the first posted installment the amounts and months cannot change (the past stays as it is)
const locked = computed<boolean>(() => !!editing.value?.progress?.createdNumbers?.length);
const plans = ref<InstallmentPlanResponse[]>([]);
// the bars fill once; after that they only go from the old value to the new one
const grown = useGrownOnce(() => plans.value.length > 0);
const outlook = ref<InstallmentOutlookResponse | null>(null);
const goals = ref<GoalResponse[]>([]);
const cards = ref<CardResponse[]>([]);
// a day the person typed is never replaced by the card's day
const dueDayTyped = ref<boolean>(false);
const activeGoals = computed<GoalResponse[]>(() => goals.value.filter(goal => goal.status === 'active'));
const showForm = ref<boolean>(false);
const showCategorySheet = ref<boolean>(false);
const form = ref<InstallmentForm>(emptyForm());
const maxDescriptionLength = MAX_INSTALLMENT_DESCRIPTION_LENGTH;

const amountCents = computed<number | null>(() => parseAmountTextToCents(form.value.amountText));
const fromInstallment = computed(() => form.value.amountMode === 'installment' && amountCents.value !== null
    ? getPurchaseFromInstallment(amountCents.value, form.value.count, form.value.nextNumber) : null);
const totalCents = computed<number | null>(() => form.value.amountMode === 'installment' ? fromInstallment.value?.totalAmount ?? null : amountCents.value);
const alreadyPaid = computed<number | null>(() => form.value.amountMode === 'installment' ? fromInstallment.value?.alreadyPaid ?? null : form.value.alreadyPaid);
const nextDue = computed<{ year: number, month: number } | null>(() => {
    const match = /^(\d{4})-(\d{2})$/.exec(form.value.nextDueMonth);
    const y = match ? Number(match[1]) : 0;
    const m = match ? Number(match[2]) : 0;
    return y >= 2000 && m >= 1 && m <= 12 ? { year: y, month: m } : null;
});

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
    const total = totalCents.value;
    const currency = currencyOf(form.value.accountId);

    if (!isIntegerBetween(total, 1, TRANSACTION_MAX_AMOUNT) || !isIntegerBetween(form.value.count, 1, 360)) {
        return '';
    }

    if (fromInstallment.value) {
        return tt('format.misc.installmentPreviewOngoing', {
            remaining: fromInstallment.value.remaining,
            count: form.value.count,
            next: form.value.nextNumber,
            amount: formatCents(amountCents.value as number, currency),
            total: formatCents(fromInstallment.value.totalAmount, currency)
        });
    }

    const parts = getInstallmentSplit(total as number, form.value.count);
    const first = parts[0];
    const last = parts[parts.length - 1];

    if (first === undefined || last === undefined) {
        return '';
    } else if (first === last) {
        return tt('format.misc.installmentPreviewEqual', { count: form.value.count, amount: formatCents(first, currency) });
    }

    return tt('format.misc.installmentPreviewWithRest', {
        count: form.value.count,
        first: parts.filter(part => part === first).length,
        firstAmount: formatCents(first, currency),
        amount: formatCents(last, currency)
    });
});

function isIntegerBetween(value: unknown, min: number, max: number): boolean {
    return typeof value === 'number' && Number.isInteger(value) && value >= min && value <= max;
}

function emptyForm(): InstallmentForm {
    const now = new Date();
    const next = new Date(now.getFullYear(), now.getMonth() + 1, 1);

    return {
        description: '',
        amountMode: 'total',
        amountText: '',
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

// a new purchase follows the due day of the chosen card; an existing one keeps its own
watch([() => form.value.accountId, cards], () => {
    if (!editing.value && !dueDayTyped.value) {
        form.value.dueDay = getDefaultInstallmentDueDay(form.value.accountId, cards.value);
    }
});

const { marked: fiadoMarked, person: fiadoPerson, available: fiadoAvailable, reset: resetFiado, take: takeFiado, record: recordFiado } = useFiadoMark(
    () => ({ eligible: !editing.value, accountId: form.value.accountId }),
    message => showAlert(message));

// one key per form session: a retried or double submit creates the plan once (issue #175)
let idempotencyKey = generateRandomUUID();

function openForm(): void {
    idempotencyKey = generateRandomUUID();
    editing.value = null;
    dueDayTyped.value = false;
    form.value = emptyForm();
    resetFiado();
    showForm.value = true;
}

function openActions(plan: InstallmentPlanResponse): void {
    actionPlan.value = plan;
    showActions.value = true;
}

function openEditForm(plan: InstallmentPlanResponse | null): void {
    if (!plan) {
        return;
    }

    editing.value = plan;
    form.value = {
        description: plan.description,
        amountMode: 'total',
        amountText: (plan.totalAmount / 100).toFixed(2).replace('.', ','),
        count: plan.count,
        alreadyPaid: plan.alreadyPaid,
        nextNumber: plan.alreadyPaid + 1,
        accountId: plan.accountId,
        categoryId: plan.categoryId,
        goalId: plan.goalId && plan.goalId !== '0' ? plan.goalId : '',
        nextDueMonth: `${plan.nextDueYear}-${String(plan.nextDueMonth).padStart(2, '0')}`,
        dueDay: plan.dueDay
    };
    showForm.value = true;
}

function remove(plan: InstallmentPlanResponse | null): void {
    if (!plan) {
        return;
    }

    showConfirm('installmentsDeleteConfirm', () => {
        submitting.value = true;

        services.deleteInstallmentPlan(plan.id).then(() => {
            showToast('Installment purchase deleted');
            return reload();
        }).catch(error => {
            handleError(error, 'Unable to delete installment purchase');
        }).finally(() => {
            submitting.value = false;
        });
    });
}

function submit(): void {
    const f = form.value;
    const due = nextDue.value;
    const total = totalCents.value;
    const paid = alreadyPaid.value;

    if (!canSubmit.value || !due || total === null || paid === null) {
        return;
    }

    submitting.value = true;

    const plan = editing.value;
    const req = {
        description: f.description.trim(),
        totalAmount: total,
        count: f.count,
        alreadyPaid: paid,
        accountId: f.accountId,
        categoryId: f.categoryId,
        goalId: f.goalId || '0',
        goalName: plan?.goalName ?? '',
        nextDueYear: due.year,
        nextDueMonth: due.month,
        dueDay: f.dueDay,
        timezoneUtcOffset: plan ? plan.timezoneUtcOffset : getBrowserTimezoneOffsetMinutes(getCurrentUnixTime())
    };
    const save = plan ? services.modifyInstallmentPlan({ ...req, id: plan.id }) : services.addInstallmentPlan(req, idempotencyKey);

    save.then(response => {
        const fiado = takeFiado();
        const created = response.data?.result;

        return fiado && created ? recordFiado(fiado, { sourcePlanId: created.id }, req.totalAmount, req.description) : undefined;
    }).then(() => {
        showForm.value = false;
        showToast('Installment purchase saved');
        return reload();
    }).catch(error => {
        const lent = getLentAboveTotal(error);

        if (lent !== null) {
            // an alert, not a toast: it says what to do and stays until read
            showAlert(tt('format.misc.loanAbovePurchaseTotal', { amount: formatCents(lent) }));
        } else {
            handleError(error, 'Unable to save installment purchase');
        }
    }).finally(() => {
        submitting.value = false;
    });
}

function getPlanGoalName(plan: InstallmentPlanResponse): string {
    if (!plan.goalId || plan.goalId === '0') {
        return '';
    }

    return goals.value.find(goal => goal.id === plan.goalId)?.name ?? plan.goalName;
}

function getCategory(categoryId: string): TransactionCategory | undefined {
    return categoriesStore.allTransactionCategoriesMap[categoryId];
}

function reload(done?: () => void): Promise<void> {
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
        done?.();
    });
}

function getOutlookMonthLabel(m: { year: number, month: number }): string {
    return formatDateTimeToGregorianLikeLongYearMonth(parseDateTimeFromUnixTimeWithBrowserTimezone(Math.floor(new Date(m.year, m.month - 1, 15).getTime() / 1000)));
}

function isOutlookPeak(m: InstallmentOutlookMonth): boolean {
    return !!outlook.value?.peak && outlook.value.peak.year === m.year && outlook.value.peak.month === m.month;
}

function generateNow(): void {
    submitting.value = true;

    services.generateDueInstallments().then(response => {
        const created = response.data?.result?.created ?? 0;
        const failed = response.data?.result?.failed ?? 0;

        showToast(failed > 0 ? tt('format.misc.installmentsFailed', { count: failed }) : tt('format.misc.installmentsPosted', { count: created }), 3000);

        if (created > 0) {
            accountsStore.updateAccountListInvalidState(true);
            transactionsStore.updateTransactionListInvalidState(true);
            overviewStore.updateTransactionOverviewInvalidState(true);
            statisticsStore.updateTransactionStatisticsInvalidState(true);
        }

        return reload();
    }).catch(error => {
        handleError(error, 'Unable to post due installments');
    }).finally(() => {
        submitting.value = false;
    });
}

reload();
</script>

<style>
@media (prefers-reduced-motion: no-preference) {
    :root:not(.ebk-still) .installments-page .installments-list .progressbar > span {
        transition: transform 500ms var(--ebk-glide);
    }

    :root:not(.ebk-still) .installments-page .installments-grown .progressbar > span {
        animation: none;
    }
}
</style>
