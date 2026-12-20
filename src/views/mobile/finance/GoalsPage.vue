<template>
    <f7-page ptr @ptr:refresh="reload">
        <f7-navbar>
            <f7-nav-left :back-link="tt('Back')"></f7-nav-left>
            <f7-nav-title :title="tt('Goals')"></f7-nav-title>
            <f7-nav-right>
                <f7-link icon-f7="plus" :aria-label="tt('New goal')" @click="openForm()"></f7-link>
            </f7-nav-right>
        </f7-navbar>

        <f7-list strong inset dividers class="margin-vertical-half" :class="{ 'skeleton-text': loading && !visibleGoals.length }">
            <f7-list-item v-if="!loading && !visibleGoals.length">
                <template #inner>
                    <EmptyState class="finance-empty-state" illustration="target" :title="tt('No goals yet')" :hint="tt('emptyStateGoalsHint')" />
                </template>
            </f7-list-item>
            <f7-list-item swipeout link="#" class="finance-progress-item" :key="goal.id" v-for="goal in visibleGoals" :title="goal.name"
                          @click="openForm(goal)">
                <template #media>
                    <ItemIcon icon-type="account" :icon-id="goal.icon" :color="goal.color || DEFAULT_ACCOUNT_COLOR" />
                </template>
                <template #after>
                    <span>{{ formatPercentToLocalizedNumerals(goal.progress?.percent ?? 0, 0, '<1') }}</span>
                </template>
                <template #footer>
                    <div>{{ tt('Saved') }} {{ formatCents(goal.progress?.saved ?? 0, currencyOf(goal.accountId)) }} / {{ formatCents(goal.targetAmount, currencyOf(goal.accountId)) }}</div>
                    <f7-progressbar class="margin-top-half" :progress="Math.min(goal.progress?.percent ?? 0, 100)"
                                    :style="{ '--f7-progressbar-progress-color': goal.progress?.reached ? 'var(--f7-color-green)' : '' }" />
                    <div class="margin-top-half finance-text-ok" v-if="goal.progress?.reached">{{ tt('Goal reached') }}</div>
                    <div class="margin-top-half finance-text-over" v-else-if="goal.progress?.overdue">
                        {{ tt('format.misc.goalOverdue', { date: formatDate(goal.targetUnixTime) }) }}
                    </div>
                    <div class="margin-top-half" v-else-if="goal.progress?.hasTargetDate">
                        {{ tt('format.misc.goalMonthlyNeeded', { amount: formatCents(goal.progress.monthlyNeeded, currencyOf(goal.accountId)), date: formatDate(goal.targetUnixTime) }) }}
                        <span :class="goal.progress.onTrack ? 'finance-text-ok' : 'finance-text-warning'">· {{ goal.progress.onTrack ? tt('On track') : tt('Behind') }}</span>
                    </div>
                </template>
                <f7-swipeout-actions right>
                    <f7-swipeout-button color="blue" :text="tt('Save money')" @click="openContribution(goal)"></f7-swipeout-button>
                    <f7-swipeout-button color="red" :text="tt('Delete')" @click="remove(goal)"></f7-swipeout-button>
                </f7-swipeout-actions>
            </f7-list-item>
        </f7-list>

        <f7-block class="margin-vertical-half text-color-gray">{{ tt('goalsPageHint') }}</f7-block>

        <f7-popup push swipe-to-close :opened="showForm" @popup:closed="showForm = false">
            <f7-page>
                <f7-navbar>
                    <f7-nav-left><f7-link popup-close :text="tt('Cancel')"></f7-link></f7-nav-left>
                    <f7-nav-title :title="form.id ? tt('Edit goal') : tt('New goal')"></f7-nav-title>
                    <f7-nav-right>
                        <f7-link :class="{ disabled: !canSubmit || submitting }" :text="tt('Save')" @click="submit"></f7-link>
                    </f7-nav-right>
                </f7-navbar>
                <f7-list strong inset dividers>
                    <f7-list-input type="text" :label="tt('Goal name')" :placeholder="tt('e.g. Trip')" maxlength="255"
                                   :value="form.name" @input="form.name = $event.target.value" />
                    <f7-list-input type="text" inputmode="decimal" :label="tt('Target amount')"
                                   :value="form.targetText" @input="form.targetText = $event.target.value" />
                    <f7-list-input type="text" inputmode="decimal" :label="tt('Already saved')"
                                   :value="form.initialText" @input="form.initialText = $event.target.value" />
                    <f7-list-input type="date" :label="tt('Target date (optional)')"
                                   :value="form.targetDate" @input="form.targetDate = $event.target.value" />
                    <f7-list-input type="select" :label="tt('Linked account (optional)')"
                                   :value="form.accountId" @change="form.accountId = $event.target.value">
                        <option value="">-</option>
                        <option :key="account.id" :value="account.id" v-for="account in accountsStore.allVisiblePlainAccounts">{{ account.name }}</option>
                    </f7-list-input>
                    <f7-list-input type="select" :label="tt('Status')" v-if="form.id"
                                   :value="form.status" @change="form.status = $event.target.value">
                        <option value="active">{{ tt('Goal status active') }}</option>
                        <option value="done">{{ tt('Goal status done') }}</option>
                        <option value="archived">{{ tt('Goal status archived') }}</option>
                    </f7-list-input>
                </f7-list>
            </f7-page>
        </f7-popup>

        <f7-popup push swipe-to-close :opened="showContribution" @popup:closed="showContribution = false">
            <f7-page>
                <f7-navbar>
                    <f7-nav-left><f7-link popup-close :text="tt('Cancel')"></f7-link></f7-nav-left>
                    <f7-nav-title :title="contributionForm.withdraw ? tt('Withdraw from goal') : tt('Save money')"></f7-nav-title>
                    <f7-nav-right>
                        <f7-link :class="{ disabled: !canSubmitContribution || submitting }" :text="tt('Save')" @click="submitContribution"></f7-link>
                    </f7-nav-right>
                </f7-navbar>
                <f7-block class="text-color-gray">{{ contributionGoal?.name }} · {{ tt('saveMoneyHint') }}</f7-block>
                <f7-list strong inset dividers>
                    <f7-list-input type="text" inputmode="decimal" :label="tt('Amount')"
                                   :value="contributionForm.amountText" @input="contributionForm.amountText = $event.target.value" />
                    <f7-list-input type="select" :label="tt('Where is the money?')"
                                   :value="contributionForm.accountId" @change="contributionForm.accountId = $event.target.value">
                        <option value="">-</option>
                        <option :key="account.id" :value="account.id" v-for="account in accountsStore.allVisiblePlainAccounts">{{ account.name }}</option>
                    </f7-list-input>
                    <f7-list-item :title="tt('Withdraw from goal')">
                        <template #after>
                            <f7-toggle :checked="contributionForm.withdraw" @toggle:change="contributionForm.withdraw = $event"></f7-toggle>
                        </template>
                    </f7-list-item>
                </f7-list>
            </f7-page>
        </f7-popup>
    </f7-page>
</template>

<script setup lang="ts">
import EmptyState from '@/components/common/EmptyState.vue';
import { ref, computed } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import { useI18nUIComponents } from '@/lib/ui/mobile.ts';
import { useMobileFinancePage } from './financePageHelpers.ts';

import { useAccountsStore } from '@/stores/account.ts';

import { DEFAULT_ACCOUNT_COLOR } from '@/consts/color.ts';
import { DEFAULT_ACCOUNT_ICON_ID } from '@/consts/icon.ts';
import { TRANSACTION_MAX_AMOUNT } from '@/consts/transaction.ts';
import type { GoalResponse, GoalStatus } from '@/models/finance_goal.ts';

import services from '@/lib/services.ts';
import { parseAmountTextToCents } from '@/lib/finance_amount_text.ts';
import { targetDateToUnixTime, unixTimeToTargetDate, buildContributionRequest, canSubmitContribution as canSubmitContributionForm } from '@/lib/finance/goals.ts';

interface GoalForm {
    id: string;
    name: string;
    icon: string;
    color: string;
    targetText: string;
    initialText: string;
    targetDate: string;
    accountId: string;
    status: GoalStatus;
    displayOrder: number;
}

interface ContributionForm {
    amountText: string;
    accountId: string;
    withdraw: boolean;
}

const { formatPercentToLocalizedNumerals } = useI18n();
const { showConfirm } = useI18nUIComponents();
const { tt, showToast, currencyOf, formatCents, formatDate, handleError } = useMobileFinancePage();

const accountsStore = useAccountsStore();

const loading = ref<boolean>(true);
const goals = ref<GoalResponse[]>([]);
const submitting = ref<boolean>(false);
const showForm = ref<boolean>(false);
const form = ref<GoalForm>(emptyForm());

const showContribution = ref<boolean>(false);
const contributionGoal = ref<GoalResponse | null>(null);
const contributionForm = ref<ContributionForm>({ amountText: '', accountId: '', withdraw: false });

const contributionCents = computed<number | null>(() => parseAmountTextToCents(contributionForm.value.amountText));
const canSubmitContribution = computed<boolean>(() => !!contributionGoal.value && canSubmitContributionForm({
    amount: contributionCents.value ?? 0,
    accountId: contributionForm.value.accountId,
    maxAmount: TRANSACTION_MAX_AMOUNT
}));

const targetCents = computed<number | null>(() => parseAmountTextToCents(form.value.targetText));
const initialCents = computed<number | null>(() => form.value.initialText.trim() ? parseAmountTextToCents(form.value.initialText) : 0);
const canSubmit = computed<boolean>(() => {
    const f = form.value;
    const target = targetCents.value;
    const initial = initialCents.value;
    return !!f.name.trim() && f.name.trim().length <= 255
        && target !== null && target >= 1 && target <= TRANSACTION_MAX_AMOUNT
        && initial !== null && initial <= TRANSACTION_MAX_AMOUNT
        && (!f.targetDate || targetDateToUnixTime(f.targetDate) > 0);
});

function emptyForm(): GoalForm {
    return { id: '', name: '', icon: DEFAULT_ACCOUNT_ICON_ID, color: DEFAULT_ACCOUNT_COLOR, targetText: '', initialText: '', targetDate: '', accountId: '', status: 'active', displayOrder: 0 };
}

function centsToText(cents: number): string {
    return cents ? (cents / 100).toFixed(2).replace('.', ',') : '';
}

function openForm(goal?: GoalResponse): void {
    form.value = goal ? {
        id: goal.id,
        name: goal.name,
        icon: goal.icon && goal.icon !== '0' ? goal.icon : DEFAULT_ACCOUNT_ICON_ID,
        color: goal.color || DEFAULT_ACCOUNT_COLOR,
        targetText: centsToText(goal.targetAmount),
        initialText: centsToText(goal.initialAmount),
        targetDate: unixTimeToTargetDate(goal.targetUnixTime),
        accountId: goal.accountId && goal.accountId !== '0' ? goal.accountId : '',
        status: goal.status,
        displayOrder: goal.displayOrder
    } : emptyForm();
    showForm.value = true;
}

function submit(): void {
    const f = form.value;
    const target = targetCents.value;
    const initial = initialCents.value;

    if (!canSubmit.value || target === null || initial === null) {
        return;
    }

    const req = {
        id: f.id || undefined,
        name: f.name.trim(),
        icon: f.icon || '0',
        color: f.color,
        targetAmount: target,
        initialAmount: initial,
        targetUnixTime: f.targetDate ? targetDateToUnixTime(f.targetDate) : 0,
        accountId: f.accountId || '0',
        status: f.status,
        displayOrder: f.displayOrder
    };

    submitting.value = true;

    (f.id ? services.modifyGoal(req) : services.addGoal(req)).then(() => {
        showForm.value = false;
        showToast('Goal saved');
        reload();
    }).catch(error => {
        handleError(error, 'Unable to save goal');
    }).finally(() => {
        submitting.value = false;
    });
}

function openContribution(goal: GoalResponse): void {
    if (goal.status === 'archived') {
        return;
    }

    contributionGoal.value = goal;
    contributionForm.value = { amountText: '', accountId: goal.accountId && goal.accountId !== '0' ? goal.accountId : '', withdraw: false };
    showContribution.value = true;
}

function submitContribution(): void {
    const goal = contributionGoal.value;
    const amount = contributionCents.value;

    if (!canSubmitContribution.value || !goal || amount === null) {
        return;
    }

    submitting.value = true;

    services.addGoalContribution(buildContributionRequest({
        goalId: goal.id,
        amount,
        withdraw: contributionForm.value.withdraw,
        accountId: contributionForm.value.accountId
    })).then(() => {
        showContribution.value = false;
        showToast('Money saved to goal');
        reload();
    }).catch(error => {
        handleError(error, 'Unable to save money to goal');
    }).finally(() => {
        submitting.value = false;
    });
}

function remove(goal: GoalResponse): void {
    showConfirm('Are you sure you want to delete this goal?', () => {
        services.deleteGoal({ id: goal.id }).then(() => {
            showToast('Goal deleted');
            reload();
        }).catch(error => {
            handleError(error, 'Unable to delete goal');
        });
    });
}

// Archived goals stay on the computer screen only; the phone shows what is in progress or done.
const visibleGoals = computed<GoalResponse[]>(() => goals.value.filter(goal => goal.status !== 'archived'));

function reload(done?: () => void): void {
    loading.value = true;

    Promise.all([
        accountsStore.loadAllAccounts({ force: false }),
        services.getAllGoals()
    ]).then(([, response]) => {
        goals.value = response.data?.result ?? [];
    }).catch(error => {
        handleError(error, 'Unable to retrieve goals');
    }).finally(() => {
        loading.value = false;
        done?.();
    });
}

reload();
</script>
