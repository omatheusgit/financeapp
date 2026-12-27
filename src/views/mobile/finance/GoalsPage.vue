<template>
    <f7-page ptr @ptr:refresh="reload">
        <f7-navbar>
            <f7-nav-left class="destination-title">{{ tt('navSave') }}</f7-nav-left>
            <f7-nav-right>
                <screen-help path="/finance/goals" />
                <f7-link icon-f7="plus" :aria-label="tt('New goal')" @click="openForm()"></f7-link>
            </f7-nav-right>
        </f7-navbar>

        <section-tabs current="/finance/goals" />

        <template #fixed>
            <main-tab-bar active="save" />
        </template>

        <f7-block class="margin-vertical-half" v-if="visibleGoals.length > 1">
            <span class="text-color-gray">{{ tt('Total saved') }}</span> <strong>{{ formatCents(totalSaved) }}</strong>
        </f7-block>

        <f7-list strong inset dividers class="margin-vertical-half" :class="{ 'skeleton-text': loading && !visibleGoals.length }">
            <f7-list-item v-if="!loading && !visibleGoals.length">
                <template #inner>
                    <EmptyState class="finance-empty-state" illustration="target" :title="tt('No goals yet')" :hint="tt('emptyStateGoalsHint')" />
                </template>
            </f7-list-item>
            <f7-list-item swipeout link="#" class="finance-progress-item" :key="goal.id" v-for="goal in visibleGoals" :title="goal.name"
                          @click="openForm(goal)">
                <template #media>
                    <span class="ebk-tone-badge ebk-tone--primary">
                        <ItemIcon icon-type="account" :icon-id="goal.icon" :color="goal.color || DEFAULT_ACCOUNT_COLOR" />
                    </span>
                </template>
                <template #after>
                    <span>{{ formatPercentToLocalizedNumerals(goal.progress?.percent ?? 0, 0, '<1') }}</span>
                </template>
                <template #footer>
                    <div class="goal-top">
                        <div>{{ tt('Saved') }} {{ formatCents(goal.progress?.saved ?? 0, currencyOf(goal.accountId)) }} / {{ formatCents(goal.targetAmount, currencyOf(goal.accountId)) }}</div>
                        <FinanceAssistant character="piggy" :size="56" :mood="goalMood(goal)" />
                    </div>
                    <f7-progressbar class="margin-top-half ebk-tone-bar--primary" :progress="Math.min(goal.progress?.percent ?? 0, 100)" />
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
                    <f7-swipeout-button color="orange" :text="tt('Linked transactions')" @click="openContributionList(goal)"></f7-swipeout-button>
                    <f7-swipeout-button color="red" :text="tt('Delete')" @click="remove(goal)"></f7-swipeout-button>
                </f7-swipeout-actions>
            </f7-list-item>
        </f7-list>

        <f7-block class="margin-vertical-half text-color-gray finance-page-hint">{{ tt('goalsPageHint') }}</f7-block>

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
                    <template v-if="!form.id">
                        <f7-list-input type="text" inputmode="decimal" :label="tt('challengeBase')"
                                       :value="challengeBaseText" @input="challengeBaseText = $event.target.value" />
                        <f7-list-item>
                            <template #inner>
                                <div class="width-100">
                                    <f7-button small tonal :disabled="!challengeBaseCents" :text="tt('challengeUse')" @click="applyChallenge"></f7-button>
                                    <div class="text-color-gray margin-top-half finance-page-hint">{{ challengeHint }}</div>
                                </div>
                            </template>
                        </f7-list-item>
                    </template>
                    <f7-list-input type="date" :label="tt('Target date (optional)')"
                                   :value="form.targetDate" @input="form.targetDate = $event.target.value" />
                    <f7-list-input type="select" :label="tt('Linked account (optional)')"
                                   :value="form.accountId" @change="form.accountId = $event.target.value">
                        <option value="">-</option>
                        <option :key="account.id" :value="account.id" v-for="account in goalAccounts">{{ account.name }}</option>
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

        <f7-popup push swipe-to-close :opened="showContributionList" @popup:closed="showContributionList = false">
            <f7-page>
                <f7-navbar>
                    <f7-nav-left><f7-link popup-close :text="tt('Close')"></f7-link></f7-nav-left>
                    <f7-nav-title :title="tt('Linked transactions')"></f7-nav-title>
                </f7-navbar>
                <f7-block class="text-color-gray">{{ contributionGoal?.name }}</f7-block>
                <f7-block class="text-align-center" v-if="loadingContributions">{{ tt('Loading...') }}</f7-block>
                <f7-block class="text-color-gray" v-else-if="contributions.length < 1">{{ tt('No linked transactions yet') }}</f7-block>
                <template v-else>
                    <f7-block-title>{{ tt('Contributions by month') }}</f7-block-title>
                    <f7-list strong inset dividers>
                        <f7-list-item :key="row.month" :title="formatMonthKey(row.month)" v-for="row in contributionMonths">
                            <template #after><span :class="row.total < 0 ? 'finance-text-over' : ''">{{ formatCents(row.total, currencyOf(contributionGoal?.accountId)) }}</span></template>
                        </f7-list-item>
                    </f7-list>
                    <f7-list strong inset dividers>
                        <f7-list-item swipeout :key="item.id" :title="getContributionTitle(item)" :footer="getContributionSubtitle(item)" v-for="item in contributions">
                            <template #after><span :class="item.amount < 0 ? 'finance-text-over' : ''">{{ formatCents(item.amount, currencyOf(contributionGoal?.accountId)) }}</span></template>
                            <f7-swipeout-actions right>
                                <f7-swipeout-button color="red" :text="tt('Remove')" @click="removeContribution(item)"></f7-swipeout-button>
                            </f7-swipeout-actions>
                        </f7-list-item>
                    </f7-list>
                </template>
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
                    <f7-list-item :title="tt('Withdraw from goal')">
                        <template #after>
                            <f7-toggle :checked="contributionForm.withdraw" @toggle:change="onWithdrawChanged($event)"></f7-toggle>
                        </template>
                    </f7-list-item>
                    <f7-list-input v-if="contributionForm.withdraw" type="select" :label="tt('Withdraw to')"
                                   :value="contributionForm.destination" @change="onDestinationChanged($event.target.value)">
                        <option value="account">{{ tt('To an account') }}</option>
                        <option value="transaction">{{ tt('To a transaction already posted') }}</option>
                    </f7-list-input>
                    <f7-list-input v-if="contributionForm.destination === 'account'" type="select" :label="tt('Where is the money?')"
                                   :value="contributionForm.accountId" @change="contributionForm.accountId = $event.target.value">
                        <option value="">-</option>
                        <option :key="account.id" :value="account.id" v-for="account in accountsStore.allVisiblePlainAccounts">{{ account.name }}</option>
                    </f7-list-input>
                    <f7-list-input v-else type="select" :label="tt('Transaction')"
                                   :value="contributionForm.transactionId" @change="onTransactionSelected($event.target.value)">
                        <option value="">{{ loadingTransactions ? '...' : '-' }}</option>
                        <option :key="option.id" :value="option.id" v-for="option in transactionOptions">{{ option.title }}</option>
                    </f7-list-input>
                </f7-list>
                <f7-block class="text-color-gray" v-if="contributionForm.destination === 'transaction'">{{ tt('withdrawTransactionHint') }}</f7-block>
            </f7-page>
        </f7-popup>
    </f7-page>
</template>

<script setup lang="ts">
import ScreenHelp from '@/components/mobile/ScreenHelp.vue';
import MainTabBar from '@/components/mobile/MainTabBar.vue';
import SectionTabs from '@/components/mobile/SectionTabs.vue';
import EmptyState from '@/components/common/EmptyState.vue';
import FinanceAssistant from '@/components/common/FinanceAssistant.vue';
import { ref, computed } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import { withLinkedAccount } from '@/lib/finance/linked.ts';
import { useI18nUIComponents } from '@/lib/ui/mobile.ts';
import { useMobileFinancePage } from './financePageHelpers.ts';

import { useAccountsStore } from '@/stores/account.ts';
import { KeywordMatchMode } from '@/core/text.ts';
import { TransactionType } from '@/core/transaction.ts';
import type { TransactionInfoResponse } from '@/models/transaction.ts';

import { DEFAULT_ACCOUNT_COLOR } from '@/consts/color.ts';
import { DEFAULT_ACCOUNT_ICON_ID } from '@/consts/icon.ts';
import { TRANSACTION_MAX_AMOUNT } from '@/consts/transaction.ts';
import type { GoalResponse, GoalStatus, GoalContributionResponse } from '@/models/finance_goal.ts';

import services from '@/lib/services.ts';
import { announceGoalSaved } from '@/lib/announce_saved.ts';
import { parseAmountTextToCents } from '@/lib/finance_amount_text.ts';
import { CHALLENGE_WEEKS, getChallengeEndDate, getChallengeTarget, getChallengeWeekAmount } from '@/lib/finance/challenge52.ts';
import { targetDateToUnixTime, unixTimeToTargetDate, buildContributionRequest, groupContributionsByMonth, completesGoal, canSubmitContribution as canSubmitContributionForm } from '@/lib/finance/goals.ts';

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
    destination: 'account' | 'transaction';
    accountId: string;
    transactionId: string;
    withdraw: boolean;
}

interface TransactionOption {
    id: string;
    amount: number;
    title: string;
}

const { formatPercentToLocalizedNumerals } = useI18n();
const { showConfirm } = useI18nUIComponents();
const { tt, showToast, currencyOf, formatCents, formatDate, handleError } = useMobileFinancePage();
const loadingTransactions = ref<boolean>(false);
const recentTransactions = ref<TransactionInfoResponse[]>([]);

const accountsStore = useAccountsStore();

const loading = ref<boolean>(true);
const goals = ref<GoalResponse[]>([]);
const submitting = ref<boolean>(false);
const showForm = ref<boolean>(false);
const form = ref<GoalForm>(emptyForm());

const showContribution = ref<boolean>(false);
const contributionGoal = ref<GoalResponse | null>(null);
const contributionForm = ref<ContributionForm>(emptyContributionForm());

const contributionCents = computed<number | null>(() => parseAmountTextToCents(contributionForm.value.amountText));
const transactionOptions = computed<TransactionOption[]>(() => recentTransactions.value
    .filter(tx => tx.type !== TransactionType.ModifyBalance)
    .map(tx => ({
        id: tx.id,
        amount: Math.abs(tx.sourceAmount),
        title: `${formatDate(tx.time)} · ${tx.comment || getTransactionTypeName(tx.type)} · ${formatCents(tx.sourceAmount, accountsStore.allAccountsMap[tx.sourceAccountId]?.currency)}`
    })));
const selectedTransactionAmount = computed<number>(() => transactionOptions.value.find(option => option.id === contributionForm.value.transactionId)?.amount ?? 0);
const canSubmitContribution = computed<boolean>(() => {
    const f = contributionForm.value;
    return !!contributionGoal.value && canSubmitContributionForm({
        amount: contributionCents.value ?? 0,
        accountId: f.destination === 'account' ? f.accountId : null,
        transactionId: f.destination === 'transaction' ? f.transactionId : null,
        maxAmount: TRANSACTION_MAX_AMOUNT,
        transactionMaxAmount: selectedTransactionAmount.value
    });
});

function emptyContributionForm(): ContributionForm {
    return { amountText: '', destination: 'account', accountId: '', transactionId: '', withdraw: false };
}

function getTransactionTypeName(type: number): string {
    switch (type) {
        case TransactionType.Income:
            return tt('Income');
        case TransactionType.Expense:
            return tt('Expense');
        case TransactionType.Transfer:
            return tt('Transfer');
        default:
            return '';
    }
}

function onWithdrawChanged(value: boolean): void {
    contributionForm.value.withdraw = value;

    // A deposit has no transaction picker.
    if (!value) {
        contributionForm.value.destination = 'account';
        contributionForm.value.transactionId = '';
    }
}

function onDestinationChanged(value: 'account' | 'transaction'): void {
    contributionForm.value.destination = value;
    contributionForm.value.transactionId = '';

    if (value === 'transaction' && recentTransactions.value.length < 1) {
        loadRecentTransactions();
    }
}

function onTransactionSelected(id: string): void {
    contributionForm.value.transactionId = id;

    if (id) {
        const cents = selectedTransactionAmount.value;
        contributionForm.value.amountText = (cents / 100).toFixed(2).replace('.', ',');
    }
}

function loadRecentTransactions(): void {
    loadingTransactions.value = true;

    services.getTransactions({
        maxTime: 0,
        minTime: 0,
        count: 50,
        page: 1,
        withCount: false,
        type: 0,
        categoryIds: '',
        accountIds: '',
        tagFilter: '',
        amountFilter: '',
        keyword: '',
        matchMode: KeywordMatchMode.Default.type
    }).then(response => {
        recentTransactions.value = response.data?.result?.items ?? [];
    }).catch(error => {
        handleError(error, 'Unable to retrieve transaction list');
    }).finally(() => {
        loadingTransactions.value = false;
    });
}

const goalAccounts = computed(() => withLinkedAccount(accountsStore.allVisiblePlainAccounts, form.value.accountId, accountsStore.allAccountsMap));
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

const challengeBaseText = ref<string>('');
const challengeBaseCents = computed<number | null>(() => {
    const cents = parseAmountTextToCents(challengeBaseText.value);
    return cents && cents > 0 ? cents : null;
});
const challengeHint = computed<string>(() => {
    const base = challengeBaseCents.value;

    return base ? tt('challengeHint', {
        first: formatCents(getChallengeWeekAmount(base, 1)),
        last: formatCents(getChallengeWeekAmount(base, CHALLENGE_WEEKS)),
        total: formatCents(getChallengeTarget(base))
    }) : tt('challengeHintEmpty');
});

// Fills the new goal with the 52-week challenge: name, target amount and a date 52 weeks away.
function applyChallenge(): void {
    const base = challengeBaseCents.value;

    if (!base) {
        return;
    }

    form.value = {
        ...form.value,
        name: tt('challengeGoalName'),
        targetText: centsToText(getChallengeTarget(base)),
        targetDate: getChallengeEndDate(new Date())
    };
}

function emptyForm(): GoalForm {
    return { id: '', name: '', icon: DEFAULT_ACCOUNT_ICON_ID, color: DEFAULT_ACCOUNT_COLOR, targetText: '', initialText: '', targetDate: '', accountId: '', status: 'active', displayOrder: 0 };
}

function centsToText(cents: number): string {
    return cents ? (cents / 100).toFixed(2).replace('.', ',') : '';
}

function openForm(goal?: GoalResponse): void {
    challengeBaseText.value = '';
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
    contributionForm.value = { ...emptyContributionForm(), accountId: goal.accountId && goal.accountId !== '0' ? goal.accountId : '' };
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
        accountId: contributionForm.value.destination === 'account' ? contributionForm.value.accountId : null,
        transactionId: contributionForm.value.destination === 'transaction' ? contributionForm.value.transactionId : null
    })).then(() => {
        showContribution.value = false;

        if (contributionForm.value.withdraw || !announceGoalSaved({ completed: completesGoal(goal.progress, amount) })) {
            showToast('Money saved to goal');
        }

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

const showContributionList = ref<boolean>(false);
const loadingContributions = ref<boolean>(false);
const contributions = ref<GoalContributionResponse[]>([]);
const contributionMonths = computed(() => groupContributionsByMonth(contributions.value));

function formatMonthKey(month: string): string {
    const [year, monthNumber] = month.split('-');
    return `${monthNumber}/${year}`;
}

function getContributionTitle(item: GoalContributionResponse): string {
    if (item.transactionFound) {
        return item.comment || formatDate(item.transactionTime);
    }

    if (item.accountId && item.accountId !== '0') {
        return accountsStore.allAccountsMap[item.accountId]?.name ?? '';
    }

    return tt('Transaction not found');
}

function getContributionSubtitle(item: GoalContributionResponse): string {
    const parts: string[] = [formatDate(item.transactionFound ? item.transactionTime : item.createdUnixTime)];

    if (item.transactionFound && item.accountId && item.accountId !== '0') {
        parts.push(accountsStore.allAccountsMap[item.accountId]?.name ?? '');
    }

    return parts.filter(Boolean).join(' · ');
}

function loadContributions(goal: GoalResponse): Promise<void> {
    loadingContributions.value = true;

    return services.getGoalContributions({ goalId: goal.id }).then(response => {
        contributions.value = response.data?.result ?? [];
    }).catch(error => {
        handleError(error, 'Unable to retrieve linked transactions');
    }).finally(() => {
        loadingContributions.value = false;
    });
}

function openContributionList(goal: GoalResponse): void {
    contributionGoal.value = goal;
    contributions.value = [];
    showContributionList.value = true;
    loadContributions(goal);
}

function removeContribution(item: GoalContributionResponse): void {
    const goal = contributionGoal.value;

    if (!goal) {
        return;
    }

    services.deleteGoalContribution({ id: item.id }).then(() => {
        reload();
        return loadContributions(goal);
    }).catch(error => {
        handleError(error, 'Unable to remove linked transaction');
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

const totalSaved = computed<number>(() => visibleGoals.value
    .reduce((sum, goal) => sum + (goal.progress?.saved ?? 0), 0));

// The little pig of each goal: asleep with nothing saved, worried when the date passed.
function goalMood(goal: GoalResponse): 'normal' | 'attention' | 'empty' {
    if (!goal.progress?.saved) {
        return 'empty';
    }

    return goal.progress.overdue && !goal.progress.reached ? 'attention' : 'normal';
}
</script>

<style>
.goal-top {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
}
</style>
