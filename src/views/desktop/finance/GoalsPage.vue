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
                   :disabled="loading || submitting" data-tour="new" @click="openGoalDialog()">{{ tt('New goal') }}</v-btn>
        </template>

        <template #content>
            <v-row class="match-height">
                <v-col cols="12">
                    <v-card>
                        <v-card-text>
                            <EmptyState illustration="target" :title="tt('No goals yet')" :hint="tt('emptyStateGoalsHint')"
                                        v-if="!loading && goals.length < 1" />

                            <div class="d-flex align-baseline ga-2 mb-4" v-if="goals.length > 1">
                                <span class="text-medium-emphasis">{{ tt('Total saved') }}</span>
                                <span class="text-h5">{{ formatCents(totalSaved) }}</span>
                            </div>

                            <v-row>
                                <v-col cols="12" md="6" lg="4" :key="goal.id" v-for="goal in goals">
                                    <v-card variant="flat" class="ebk-inner-card h-100 d-flex flex-column">
                                        <v-card-item>
                                            <template #prepend>
                                                <span class="ebk-tone-badge ebk-tone-badge--sm ebk-tone--primary">
                                                    <ItemIcon size="32px" icon-type="account" :icon-id="goal.icon" />
                                                </span>
                                            </template>
                                            <v-card-title class="text-wrap">{{ goal.name }}</v-card-title>
                                            <v-card-subtitle v-if="goal.accountId && goal.accountId !== '0'">{{ getAccountName(goal.accountId) }}</v-card-subtitle>
                                            <template #append>
                                                <v-chip size="small" class="me-1" v-if="goal.status !== 'active'">{{ getStatusName(goal.status) }}</v-chip>
                                                <v-btn density="compact" variant="text" :icon="true" :aria-label="tt('Edit')"
                                                       :disabled="submitting" @click="openGoalDialog(goal)">
                                                    <v-icon :icon="mdiPencilOutline" size="20" />
                                                    <v-tooltip activator="parent">{{ tt('Edit') }}</v-tooltip>
                                                </v-btn>
                                                <v-btn density="compact" variant="text" :icon="true" :aria-label="tt('Delete')"
                                                       :disabled="submitting" @click="removeGoal(goal)">
                                                    <v-icon :icon="mdiDeleteOutline" size="20" />
                                                    <v-tooltip activator="parent">{{ tt('Delete') }}</v-tooltip>
                                                </v-btn>
                                            </template>
                                        </v-card-item>
                                        <v-card-text class="flex-grow-1">
                                            <div class="d-flex align-center justify-space-between ga-3 mb-1">
                                                <div>
                                                    <div class="text-h5">{{ formatCents(goal.progress?.saved ?? 0) }}</div>
                                                    <div class="text-medium-emphasis">{{ goal.progress?.percent ?? 0 }}%</div>
                                                </div>
                                                <FinanceAssistant character="piggy" :size="64" :mood="goalMood(goal)" />
                                            </div>
                                            <v-progress-linear height="6" rounded class="ebk-bar"
                                                               color="primary"
                                                               :model-value="goal.progress?.percent ?? 0" />
                                            <div class="d-flex justify-space-between mt-3">
                                                <span class="text-medium-emphasis">{{ tt('Saved') }}</span>
                                                <span>{{ formatCents(goal.progress?.saved ?? 0) }} / {{ formatCents(goal.targetAmount) }}</span>
                                            </div>
                                            <div class="d-flex justify-space-between">
                                                <span class="text-medium-emphasis">{{ tt('Remaining') }}</span>
                                                <span>{{ formatCents(goal.progress?.remaining ?? 0) }}</span>
                                            </div>
                                            <div class="d-flex align-center mt-2 text-primary" v-if="goal.progress?.reached"><v-icon size="18" class="me-1" :icon="mdiCheckCircleOutline" />{{ tt('Goal reached') }}</div>
                                            <template v-else-if="goal.progress?.hasTargetDate">
                                                <div class="mt-2 text-error" v-if="goal.progress.overdue">
                                                    {{ tt('format.misc.goalOverdue', { date: formatDate(goal.targetUnixTime) }) }}
                                                </div>
                                                <div class="mt-2" v-else>
                                                    {{ tt('format.misc.goalMonthlyNeeded', { amount: formatCents(goal.progress.monthlyNeeded), date: formatDate(goal.targetUnixTime) }) }}
                                                    <v-chip size="x-small" class="ms-1" :color="goal.progress.onTrack ? 'primary' : 'warning'">
                                                        {{ goal.progress.onTrack ? tt('On track') : tt('Behind') }}
                                                    </v-chip>
                                                </div>
                                            </template>
                                        </v-card-text>
                                        <v-card-actions>
                                            <v-btn color="primary" variant="flat" :prepend-icon="mdiPiggyBankOutline"
                                                   :disabled="submitting || goal.status === 'archived'"
                                                   @click="openContributionDialog(goal)">{{ tt('Save money') }}</v-btn>
                                            <v-btn variant="text" :disabled="submitting" @click="openContributionList(goal)">{{ tt('Linked transactions') }}</v-btn>
                                        </v-card-actions>
                                    </v-card>
                                </v-col>
                            </v-row>

                            <div class="text-caption text-medium-emphasis mt-4">{{ tt('goalsPageHint') }}</div>
                        </v-card-text>
                    </v-card>
                </v-col>
            </v-row>

            <v-dialog width="600" v-model="showGoalDialog">
                <v-card class="pa-2">
                    <template #title>{{ goalForm.id ? tt('Edit goal') : tt('New goal') }}</template>
                    <v-card-text>
                        <v-form>
                            <v-row>
                                <v-col cols="12">
                                    <v-text-field :label="tt('Goal name')" :placeholder="tt('e.g. Trip')"
                                                  :counter="255" v-model="goalForm.name" />
                                </v-col>
                                <v-col cols="12" sm="6">
                                    <amount-input :label="tt('Target amount')" :currency="defaultCurrency" :show-currency="true"
                                                  :persistent-placeholder="true" v-model="goalForm.targetAmount" />
                                </v-col>
                                <v-col cols="12" sm="6">
                                    <amount-input :label="tt('Already saved')" :currency="defaultCurrency" :show-currency="true"
                                                  :persistent-placeholder="true" v-model="goalForm.initialAmount" />
                                </v-col>
                                <v-col cols="12" v-if="!goalForm.id">
                                    <div class="d-flex align-center flex-wrap ga-2">
                                        <v-text-field class="challenge-base" density="compact" variant="outlined" hide-details inputmode="decimal"
                                                      :label="tt('challengeBase')" v-model="challengeBaseText" />
                                        <v-btn variant="tonal" :disabled="!challengeBaseCents" @click="applyChallenge">{{ tt('challengeUse') }}</v-btn>
                                    </div>
                                    <div class="text-caption text-medium-emphasis mt-1">{{ challengeHint }}</div>
                                </v-col>
                                <v-col cols="12" sm="6">
                                    <v-text-field :label="tt('Target date (optional)')" type="date" clearable v-model="goalForm.targetDate" />
                                </v-col>
                                <v-col cols="12" sm="6">
                                    <v-select :label="tt('Linked account (optional)')" item-title="name" item-value="id" clearable
                                              :items="availableAccounts" v-model="goalForm.accountId" />
                                </v-col>
                                <v-col cols="12" sm="6">
                                    <icon-select type="account"
                                                 :all-system-icon-infos="ALL_ACCOUNT_ICONS"
                                                 :label="tt('Icon')"
                                                 :color="goalForm.color"
                                                 :icon-type="IconType.System"
                                                 @update:icon-type="onIconTypeChanged"
                                                 v-model="goalForm.icon" />
                                </v-col>
                                <v-col cols="12" v-if="goalForm.id">
                                    <v-select :label="tt('Status')" item-title="title" item-value="value"
                                              :items="statusOptions" v-model="goalForm.status" />
                                </v-col>
                            </v-row>
                        </v-form>
                    </v-card-text>
                    <v-card-actions class="justify-end">
                        <v-btn variant="text" :disabled="submitting" @click="showGoalDialog = false">{{ tt('Cancel') }}</v-btn>
                        <v-btn color="primary" variant="flat" :loading="submitting" :disabled="!canSubmitGoal || submitting" @click="submitGoal">{{ tt('Save') }}</v-btn>
                    </v-card-actions>
                </v-card>
            </v-dialog>

            <v-dialog width="640" v-model="showContributionDialog">
                <v-card class="pa-2">
                    <template #title>{{ tt('Save money') }}</template>
                    <template #subtitle>{{ contributionGoal?.name }}</template>
                    <v-card-text>
                        <div class="text-medium-emphasis mb-4">{{ tt('saveMoneyHint') }}</div>
                        <v-row>
                            <v-col cols="12" sm="6">
                                <amount-input :label="tt('Amount')" :currency="defaultCurrency" :show-currency="true"
                                              :persistent-placeholder="true" v-model="contributionForm.amount" />
                            </v-col>
                            <v-col cols="12" sm="6">
                                <v-switch color="error" :label="tt('Withdraw from goal')" v-model="contributionForm.withdraw"
                                          @update:model-value="onWithdrawChanged" />
                            </v-col>
                            <v-col cols="12" v-if="contributionForm.withdraw">
                                <v-radio-group inline hide-details :label="tt('Withdraw to')" v-model="contributionForm.destination"
                                               @update:model-value="onDestinationChanged">
                                    <v-radio value="account" :label="tt('To an account')" />
                                    <v-radio value="transaction" :label="tt('To a transaction already posted')" />
                                </v-radio-group>
                            </v-col>
                            <v-col cols="12" v-if="contributionForm.destination === 'account'">
                                <v-select :label="tt('Where is the money?')" item-title="name" item-value="id"
                                          :items="availableAccounts" v-model="contributionForm.accountId" />
                            </v-col>
                            <v-col cols="12" v-else>
                                <div class="text-medium-emphasis mb-2">{{ tt('withdrawTransactionHint') }}</div>
                                <v-select :label="tt('Transaction')" item-title="title" item-value="id"
                                          :loading="loadingTransactions" :no-data-text="tt('No transactions')"
                                          :items="transactionOptions" v-model="contributionForm.transactionId"
                                          @update:model-value="onTransactionSelected" />
                            </v-col>
                        </v-row>
                    </v-card-text>
                    <v-card-actions class="justify-end">
                        <v-btn variant="text" :disabled="submitting" @click="showContributionDialog = false">{{ tt('Cancel') }}</v-btn>
                        <v-btn color="primary" variant="flat" :loading="submitting" :disabled="!canSubmitContribution || submitting" @click="submitContribution">{{ tt('Save') }}</v-btn>
                    </v-card-actions>
                </v-card>
            </v-dialog>

            <v-dialog width="640" v-model="showContributionList">
                <v-card class="pa-2">
                    <template #title>{{ tt('Linked transactions') }}</template>
                    <template #subtitle>{{ contributionGoal?.name }}</template>
                    <v-card-text>
                        <div class="text-center py-4" v-if="loadingContributions">
                            <v-progress-circular indeterminate size="24" />
                        </div>
                        <div class="text-center text-medium-emphasis py-4" v-else-if="contributions.length < 1">
                            {{ tt('No linked transactions yet') }}
                        </div>
                        <template v-else>
                        <div class="text-title-small mb-1">{{ tt('Contributions by month') }}</div>
                        <v-list density="compact" class="mb-2">
                            <v-list-item :key="row.month" v-for="row in contributionMonths">
                                <v-list-item-title>{{ formatMonthKey(row.month) }}</v-list-item-title>
                                <template #append>
                                    <span :class="row.total < 0 ? 'text-error' : ''">{{ formatCents(row.total) }}</span>
                                </template>
                            </v-list-item>
                        </v-list>
                        <v-divider class="mb-2" />
                        <v-list density="compact">
                            <v-list-item :key="item.id" v-for="item in contributions">
                                <v-list-item-title>{{ getContributionTitle(item) }}</v-list-item-title>
                                <v-list-item-subtitle>{{ getContributionSubtitle(item) }}</v-list-item-subtitle>
                                <template #append>
                                    <span class="me-2" :class="item.amount < 0 ? 'text-error' : ''">{{ formatCents(item.amount) }}</span>
                                    <v-btn density="compact" variant="text" :icon="true" :aria-label="tt('Remove')"
                                           :disabled="submitting" @click="removeContribution(item)">
                                        <v-icon :icon="mdiClose" size="20" />
                                        <v-tooltip activator="parent">{{ tt('Remove') }}</v-tooltip>
                                    </v-btn>
                                </template>
                            </v-list-item>
                        </v-list>
                        </template>
                    </v-card-text>
                    <v-card-actions class="justify-end">
                        <v-btn variant="text" @click="showContributionList = false">{{ tt('Close') }}</v-btn>
                    </v-card-actions>
                </v-card>
            </v-dialog>

            <confirm-dialog ref="confirmDialog"/>
        </template>
    </main-page-layout>
</template>

<script setup lang="ts">
import EmptyState from '@/components/common/EmptyState.vue';
import FinanceAssistant from '@/components/common/FinanceAssistant.vue';
import { ref, computed, onMounted, useTemplateRef } from 'vue';

import ConfirmDialog from '@/components/desktop/ConfirmDialog.vue';

import { useI18n } from '@/locales/helpers.ts';
import { withLinkedAccount } from '@/lib/finance/linked.ts';

import { useAccountsStore } from '@/stores/account.ts';
import { useUserStore } from '@/stores/user.ts';
import { useDesktopPageStore } from '@/stores/desktopPage.ts';

import { IconType } from '@/core/icon.ts';
import { KeywordMatchMode } from '@/core/text.ts';
import { TransactionType } from '@/core/transaction.ts';
import { ALL_ACCOUNT_ICONS, DEFAULT_ACCOUNT_ICON_ID } from '@/consts/icon.ts';
import { DEFAULT_ACCOUNT_COLOR } from '@/consts/color.ts';
import { TRANSACTION_MAX_AMOUNT } from '@/consts/transaction.ts';
import type { GoalResponse, GoalSaveRequest, GoalStatus, GoalContributionResponse } from '@/models/finance_goal.ts';
import type { TransactionInfoResponse } from '@/models/transaction.ts';

import services from '@/lib/services.ts';
import { parseBigDecimal } from '@/lib/numeral.ts';
import { parseDateTimeFromUnixTime } from '@/lib/datetime.ts';
import { announceGoalSaved } from '@/lib/announce_saved.ts';
import { parseAmountTextToCents } from '@/lib/finance_amount_text.ts';
import { CHALLENGE_WEEKS, getChallengeEndDate, getChallengeTarget, getChallengeWeekAmount } from '@/lib/finance/challenge52.ts';
import { targetDateToUnixTime, unixTimeToTargetDate, buildContributionRequest, groupContributionsByMonth, completesGoal, canSubmitContribution as canSubmitContributionForm } from '@/lib/finance/goals.ts';

import { mdiPlus, mdiRefresh, mdiPencilOutline, mdiDeleteOutline, mdiPiggyBankOutline, mdiClose, mdiCheckCircleOutline } from '@mdi/js';

type ConfirmDialogType = InstanceType<typeof ConfirmDialog>;

interface GoalForm {
    id: string;
    name: string;
    icon: string;
    color: string;
    targetAmount: number;
    initialAmount: number;
    targetDate: string;
    accountId: string | null;
    status: GoalStatus;
    displayOrder: number;
}

interface ContributionForm {
    // A deposit always goes to an account; a withdrawal goes to an account or to a posted transaction.
    destination: 'account' | 'transaction';
    accountId: string | null;
    transactionId: string | null;
    amount: number;
    withdraw: boolean;
}

interface TransactionOption {
    id: string;
    title: string;
    amount: number;
}

const { tt, formatAmountToLocalizedNumeralsWithCurrency, formatDateTimeToShortDate } = useI18n();

const accountsStore = useAccountsStore();
const userStore = useUserStore();
const desktopPageStore = useDesktopPageStore();

const confirmDialog = useTemplateRef<ConfirmDialogType>('confirmDialog');

const loading = ref<boolean>(true);
const submitting = ref<boolean>(false);
const goals = ref<GoalResponse[]>([]);

const showGoalDialog = ref<boolean>(false);
const goalForm = ref<GoalForm>(emptyGoalForm());

const contributionGoal = ref<GoalResponse | null>(null);
const showContributionDialog = ref<boolean>(false);
const contributionForm = ref<ContributionForm>(emptyContributionForm());
const loadingTransactions = ref<boolean>(false);
const recentTransactions = ref<TransactionInfoResponse[]>([]);

const showContributionList = ref<boolean>(false);
const loadingContributions = ref<boolean>(false);
const contributions = ref<GoalContributionResponse[]>([]);
const contributionMonths = computed(() => groupContributionsByMonth(contributions.value));

const defaultCurrency = computed<string>(() => userStore.currentUserDefaultCurrency);

// The account a goal already points to stays in the list after being hidden, so it shows its name.
const totalSaved = computed<number>(() => goals.value.filter(goal => goal.status !== 'archived')
    .reduce((sum, goal) => sum + (goal.progress?.saved ?? 0), 0));

const availableAccounts = computed(() => withLinkedAccount(accountsStore.allVisiblePlainAccounts, goalForm.value.accountId, accountsStore.allAccountsMap)
    .map(account => ({ id: account.id, name: account.name })));

const statusOptions = computed(() => [
    { value: 'active', title: tt('Goal status active') },
    { value: 'done', title: tt('Goal status done') },
    { value: 'archived', title: tt('Goal status archived') }
]);

const transactionOptions = computed<TransactionOption[]>(() => recentTransactions.value
    .filter(tx => tx.type !== TransactionType.ModifyBalance)
    .map(tx => ({
        id: tx.id,
        amount: Math.abs(tx.sourceAmount),
        title: `${formatDate(tx.time)} · ${tx.comment || getTransactionTypeName(tx.type)} · ${formatCents(tx.sourceAmount, tx.sourceAccountId)}`
    })));

function isIntegerBetween(value: unknown, min: number, max: number): boolean {
    return typeof value === 'number' && Number.isInteger(value) && value >= min && value <= max;
}

const canSubmitGoal = computed<boolean>(() => {
    const f = goalForm.value;
    return !!f.name.trim() && f.name.trim().length <= 255
        && isIntegerBetween(f.targetAmount, 1, TRANSACTION_MAX_AMOUNT)
        && isIntegerBetween(f.initialAmount, 0, TRANSACTION_MAX_AMOUNT)
        && (!f.targetDate || targetDateToUnixTime(f.targetDate) > 0);
});

const selectedTransactionAmount = computed<number>(() => transactionOptions.value.find(option => option.id === contributionForm.value.transactionId)?.amount ?? 0);

const canSubmitContribution = computed<boolean>(() => {
    const f = contributionForm.value;
    return !!contributionGoal.value && canSubmitContributionForm({
        amount: f.amount,
        accountId: f.destination === 'account' ? f.accountId : null,
        transactionId: f.destination === 'transaction' ? f.transactionId : null,
        maxAmount: TRANSACTION_MAX_AMOUNT,
        transactionMaxAmount: selectedTransactionAmount.value
    });
});

function emptyContributionForm(): ContributionForm {
    return { destination: 'account', accountId: null, transactionId: null, amount: 0, withdraw: false };
}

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

    goalForm.value = {
        ...goalForm.value,
        name: tt('challengeGoalName'),
        targetAmount: getChallengeTarget(base),
        targetDate: getChallengeEndDate(new Date())
    };
}

function emptyGoalForm(): GoalForm {
    return {
        id: '',
        name: '',
        icon: DEFAULT_ACCOUNT_ICON_ID,
        color: DEFAULT_ACCOUNT_COLOR,
        targetAmount: 0,
        initialAmount: 0,
        targetDate: '',
        accountId: null,
        status: 'active',
        displayOrder: 0
    };
}

function formatMonthKey(month: string): string {
    const [year, monthNumber] = month.split('-');
    return `${monthNumber}/${year}`;
}

// The little pig of each goal: asleep with nothing saved, worried when the date passed.
function goalMood(goal: GoalResponse): 'normal' | 'attention' | 'empty' {
    if (!goal.progress?.saved) {
        return 'empty';
    }

    return goal.progress.overdue && !goal.progress.reached ? 'attention' : 'normal';
}

function getAccountName(accountId: string): string {
    return accountsStore.allAccountsMap[accountId]?.name ?? '';
}

function getContributionTitle(item: GoalContributionResponse): string {
    if (item.transactionFound) {
        return item.comment || formatDate(item.transactionTime);
    }

    if (item.accountId && item.accountId !== '0') {
        return getAccountName(item.accountId);
    }

    return tt('Transaction not found');
}

function getContributionSubtitle(item: GoalContributionResponse): string {
    const parts: string[] = [];

    if (item.transactionFound) {
        parts.push(formatDate(item.transactionTime));
    } else {
        parts.push(formatDate(item.createdUnixTime));
    }

    if (item.transactionFound && item.accountId && item.accountId !== '0') {
        parts.push(getAccountName(item.accountId));
    }

    return parts.filter(Boolean).join(' · ');
}

function getStatusName(status: GoalStatus): string {
    return statusOptions.value.find(option => option.value === status)?.title ?? status;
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

function formatCents(cents: number, accountId?: string): string {
    const currency = (accountId ? accountsStore.allAccountsMap[accountId]?.currency : undefined) ?? defaultCurrency.value;
    return formatAmountToLocalizedNumeralsWithCurrency(parseBigDecimal(cents), currency);
}

// App date format and time zone, not the browser's (same rule as the installments page, #65).
function formatDate(unixTime?: number): string {
    if (!unixTime) {
        return '';
    }

    return formatDateTimeToShortDate(parseDateTimeFromUnixTime(unixTime));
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
        services.getAllGoals()
    ]).then(([, response]) => {
        goals.value = response.data?.result ?? [];
    }).catch(error => {
        handleError(error, 'Unable to retrieve goals');
    }).finally(() => {
        loading.value = false;
    });
}

function onIconTypeChanged(type: IconType): void {
    // Goals store system icon ids only.
    if (type !== IconType.System) {
        goalForm.value.icon = DEFAULT_ACCOUNT_ICON_ID;
    }
}

function openGoalDialog(goal?: GoalResponse): void {
    challengeBaseText.value = '';

    if (goal) {
        goalForm.value = {
            id: goal.id,
            name: goal.name,
            icon: goal.icon && goal.icon !== '0' ? goal.icon : DEFAULT_ACCOUNT_ICON_ID,
            color: goal.color || DEFAULT_ACCOUNT_COLOR,
            targetAmount: goal.targetAmount,
            initialAmount: goal.initialAmount,
            targetDate: unixTimeToTargetDate(goal.targetUnixTime),
            accountId: goal.accountId && goal.accountId !== '0' ? goal.accountId : null,
            status: goal.status,
            displayOrder: goal.displayOrder
        };
    } else {
        goalForm.value = emptyGoalForm();
    }

    showGoalDialog.value = true;
}

function submitGoal(): void {
    if (!canSubmitGoal.value) {
        return;
    }

    const f = goalForm.value;
    const req: GoalSaveRequest = {
        id: f.id || undefined,
        name: f.name.trim(),
        icon: f.icon || '0',
        color: f.color,
        targetAmount: f.targetAmount,
        initialAmount: f.initialAmount,
        targetUnixTime: f.targetDate ? targetDateToUnixTime(f.targetDate) : 0,
        accountId: f.accountId || '0',
        status: f.status,
        displayOrder: f.displayOrder
    };

    submitting.value = true;

    (f.id ? services.modifyGoal(req) : services.addGoal(req)).then(() => {
        showGoalDialog.value = false;
        desktopPageStore.addToast('Goal saved');
        return reload();
    }).catch(error => {
        handleError(error, 'Unable to save goal');
    }).finally(() => {
        submitting.value = false;
    });
}

function removeGoal(goal: GoalResponse): void {
    confirmDialog.value?.open('Are you sure you want to delete this goal?').then(() => {
        submitting.value = true;

        return services.deleteGoal({ id: goal.id }).then(() => {
            desktopPageStore.addToast('Goal deleted');
            return reload();
        }).catch(error => {
            handleError(error, 'Unable to delete goal');
        }).finally(() => {
            submitting.value = false;
        });
    });
}

function openContributionDialog(goal: GoalResponse): void {
    contributionGoal.value = goal;
    contributionForm.value = emptyContributionForm();
    showContributionDialog.value = true;
}

function onWithdrawChanged(): void {
    // A deposit has no transaction picker.
    if (!contributionForm.value.withdraw) {
        contributionForm.value.destination = 'account';
        contributionForm.value.transactionId = null;
    }
}

function onDestinationChanged(): void {
    contributionForm.value.transactionId = null;

    if (contributionForm.value.destination === 'transaction' && recentTransactions.value.length < 1) {
        loadRecentTransactions();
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

function onTransactionSelected(): void {
    contributionForm.value.amount = selectedTransactionAmount.value;
}

function submitContribution(): void {
    const goal = contributionGoal.value;
    const f = contributionForm.value;

    if (!canSubmitContribution.value || !goal) {
        return;
    }

    submitting.value = true;

    services.addGoalContribution(buildContributionRequest({
        goalId: goal.id,
        amount: f.amount,
        withdraw: f.withdraw,
        accountId: f.destination === 'account' ? f.accountId : null,
        transactionId: f.destination === 'transaction' ? f.transactionId : null
    })).then(() => {
        showContributionDialog.value = false;

        if (f.withdraw || !announceGoalSaved({ completed: completesGoal(goal.progress, f.amount) })) {
            desktopPageStore.addToast('Money saved to goal');
        }

        return reload();
    }).catch(error => {
        handleError(error, 'Unable to save money to goal');
    }).finally(() => {
        submitting.value = false;
    });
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

    submitting.value = true;

    services.deleteGoalContribution({ id: item.id }).then(() => {
        return Promise.all([loadContributions(goal), reload()]);
    }).catch(error => {
        handleError(error, 'Unable to remove linked transaction');
    }).finally(() => {
        submitting.value = false;
    });
}

onMounted(() => {
    reload();
});
</script>

<style>
.challenge-base {
    max-width: 220px;
}
</style>
