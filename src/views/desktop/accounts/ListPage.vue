<template>
    <main-page-layout no-navbar>
        <template #page-actions>
            <v-btn color="primary" variant="tonal" rounded="pill"
                   :disabled="loading" @click="saveSortResult"
                   v-if="displayOrderModified">{{ tt('Save Display Order') }}</v-btn>
            <v-btn density="compact" color="default" variant="text"
                   :aria-label="showAccountBalance ? tt('Hide Account Balance') : tt('Show Account Balance')"
                   :icon="true" :disabled="loading"
                   @click="showAccountBalance = !showAccountBalance">
                <v-icon :icon="showAccountBalance ? mdiEyeOffOutline : mdiEyeOutline" size="22" />
                <v-tooltip activator="parent">{{ showAccountBalance ? tt('Hide Account Balance') : tt('Show Account Balance') }}</v-tooltip>
            </v-btn>
            <v-btn density="compact" color="default" variant="text"
                   :aria-label="tt('Refresh')" :icon="true" :loading="loading" @click="reload(true)">
                <template #loader>
                    <v-progress-circular indeterminate size="20"/>
                </template>
                <v-icon :icon="mdiRefresh" size="24" />
                <v-tooltip activator="parent">{{ tt('Refresh') }}</v-tooltip>
            </v-btn>
            <v-btn density="comfortable" color="default" variant="text"
                   :aria-label="tt('More')" :disabled="loading" :icon="true">
                <v-icon :icon="mdiDotsVertical" />
                <v-menu activator="parent">
                    <v-list>
                        <v-list-item :prepend-icon="mdiEyeOutline"
                                     :title="tt('Show Hidden Accounts')"
                                     v-if="!showHidden" @click="showHidden = true"></v-list-item>
                        <v-list-item :prepend-icon="mdiEyeOffOutline"
                                     :title="tt('Hide Hidden Accounts')"
                                     v-if="showHidden" @click="showHidden = false"></v-list-item>
                        <v-divider class="my-2" v-if="hasAnyVisibleAccount"/>
                        <v-list-item :prepend-icon="mdiCalculatorVariantOutline"
                                     :title="tt('Set Accounts Included in Total')"
                                     v-if="hasAnyVisibleAccount" @click="showAccountsIncludedInTotalDialog = true"></v-list-item>
                    </v-list>
                </v-menu>
            </v-btn>
            <v-btn color="primary" variant="text" rounded="pill" :prepend-icon="mdiCashEdit"
                   :disabled="loading || !hasAnyVisibleAccount" data-tour="current-balance" @click="currentBalanceDialog?.open()">{{ tt('currentBalance.action') }}</v-btn>
            <v-btn color="primary" variant="tonal" rounded="pill" :prepend-icon="mdiPlus"
                   :disabled="loading" data-tour="new-account" @click="add">{{ tt('New account') }}</v-btn>
        </template>

        <template #content>
            <v-window class="d-flex flex-grow-1 disable-tab-transition w-100-window-container" v-model="activeTab">
                <v-window-item value="accountPage">
                    <v-row class="mb-0">
                        <v-col cols="12" sm="4" :key="summary.title" v-for="summary in summaries">
                            <v-card>
                                <v-card-text>
                                    <div class="text-body-medium text-medium-emphasis">{{ tt(summary.title) }}</div>
                                    <v-skeleton-loader class="skeleton-no-margin my-2" width="120px" type="text" :loading="true"
                                                       v-if="loading && allAccountCount <= 0"></v-skeleton-loader>
                                    <div class="account-summary-amount text-truncate" :class="summary.color" v-else>{{ summary.amount }}</div>
                                    <net-worth-split :available="split.available" :locked="split.locked"
                                                     v-if="summary.title === 'Net assets' && split" />
                                </v-card-text>
                            </v-card>
                        </v-col>
                    </v-row>

                    <v-card class="mt-4" v-if="loading && allAccountCount <= 0">
                        <v-card-text>
                            <v-skeleton-loader class="skeleton-no-margin" type="text" :loading="true"></v-skeleton-loader>
                        </v-card-text>
                    </v-card>

                    <v-card class="mt-4" v-else-if="!accountGroups.length">
                        <v-card-text>{{ tt('No available account') }}</v-card-text>
                    </v-card>

                    <v-card class="account-group mt-4" :style="{ '--ebk-step': Math.min(index + 2, 4) }"
                            :key="group.category.type" v-for="(group, index) in accountGroups">
                        <div class="account-group-header d-flex align-center ga-3 px-4">
                            <h2 class="account-group-name text-truncate">{{ tt(group.category.name) }}</h2>
                            <v-spacer />
                            <span class="text-body-medium text-medium-emphasis text-no-wrap"
                                  v-if="group.category.type === AccountCategory.CreditCard.type && accountCategoryTotalBalance(group.category, true)">
                                {{ tt('Available Credit') }} {{ accountCategoryTotalBalance(group.category, true) }}
                            </span>
                            <span class="account-group-total text-no-wrap" :class="{ 'text-expense': group.category.isLiability }">
                                {{ accountCategoryTotalBalance(group.category, false) }}
                            </span>
                        </div>
                        <v-divider />
                        <draggable-list
                            class="list-group"
                            item-key="id"
                            handle=".drag-handle"
                            ghost-class="dragging-item"
                            :disabled="group.visibleCount <= 1"
                            :list="group.accounts"
                            @change="onMove"
                        >
                            <template #item="{ element }">
                                <div class="list-group-item">
                                    <div class="account-row" v-if="showHidden || !element.hidden">
                                        <div class="d-flex align-center ga-3 px-4 py-2">
                                            <v-icon class="drag-handle" :aria-label="tt('Drag to Reorder')" :icon="mdiDrag"
                                                    v-if="!loading && group.visibleCount > 1"/>
                                            <span class="ebk-tone-badge ebk-tone-badge--sm" :class="`ebk-tone--${getAccountTone()}`">
                                                <ItemIcon size="1.25rem" :icon-type="getAccountIconType(element.iconType)" :icon-id="element.icon"
                                                          :color="element.color" :hidden-status="element.hidden" />
                                            </span>
                                            <div class="account-title flex-grow-1">
                                                <router-link class="account-name d-block text-truncate"
                                                             :to="`/transaction/list?accountIds=${element.getAccountOrSubAccountId(activeSubAccount[element.id])}`">
                                                    {{ element.name }}
                                                </router-link>
                                                <router-link class="d-block text-body-small text-warning" v-if="element.type === AccountType.SingleAccount.type && isNegativeAsset(element)"
                                                             :to="`/transaction/list?accountIds=${element.id}`">{{ tt('negativeBalanceHint') }}</router-link>
                                                <small class="account-note d-block text-truncate">
                                                    {{ element.getAccountOrSubAccountComment(activeSubAccount[element.id]) || accountCurrency(element) }}
                                                </small>
                                            </div>
                                            <div class="text-end text-no-wrap">
                                                <div class="account-balance" :class="{ 'text-expense': element.isLiability }">{{ accountBalance(element, activeSubAccount[element.id], showAccountBalance) }}</div>
                                                <small class="account-note"
                                                       v-if="element.category === AccountCategory.CreditCard.type && !activeSubAccount[element.id] && canShowAvailableCredit(element) && accountAvailableCredit(element, showAccountBalance)">
                                                    {{ tt('pageSpecific.accountListPage.availableBalance') }} {{ accountAvailableCredit(element, showAccountBalance) }}
                                                </small>
                                            </div>
                                            <v-btn density="comfortable" color="default" variant="text" :icon="true"
                                                   :aria-label="`${tt('Account actions')}: ${element.name}`" :disabled="loading">
                                                <v-icon :icon="mdiDotsVertical" />
                                                <v-menu activator="parent">
                                                    <v-list>
                                                        <v-list-item :prepend-icon="mdiListBoxOutline"
                                                                     :title="tt('Transaction List')"
                                                                     :to="`/transaction/list?accountIds=${element.getAccountOrSubAccountId(activeSubAccount[element.id])}`"></v-list-item>
                                                        <v-list-item :prepend-icon="mdiInvoiceListOutline"
                                                                     :append-icon="mdiChevronRight"
                                                                     :title="tt('Reconciliation Statement')"
                                                                     v-if="element.type === AccountType.SingleAccount.type || element.getSubAccount(activeSubAccount[element.id])">
                                                            <v-menu activator="parent" location="start" :open-on-hover="true">
                                                                <v-list>
                                                                    <v-list-item density="compact" :key="dateRange.type" :title="dateRange.displayName"
                                                                                 v-for="dateRange in accountReconciliationStatementDateRanges(element.getAccountOrSubAccount(activeSubAccount[element.id]))"
                                                                                 @click="showReconciliationStatementDialog(element.getAccountOrSubAccount(activeSubAccount[element.id]), dateRange.type)"></v-list-item>
                                                                </v-list>
                                                            </v-menu>
                                                        </v-list-item>
                                                        <v-list-item :prepend-icon="mdiPencilOutline" :title="tt('Edit')"
                                                                     v-if="!activeSubAccount[element.id] || element.getSubAccount(activeSubAccount[element.id])"
                                                                     @click="edit(element)"></v-list-item>
                                                        <v-list-item :prepend-icon="element.isAccountOrSubAccountHidden(activeSubAccount[element.id]) ? mdiEyeOutline : mdiEyeOffOutline"
                                                                     :title="element.isAccountOrSubAccountHidden(activeSubAccount[element.id]) ? tt('Show') : tt('Hide')"
                                                                     v-if="!activeSubAccount[element.id] || element.getSubAccount(activeSubAccount[element.id])"
                                                                     @click="hide(element, element.getAccountOrSubAccount(activeSubAccount[element.id]), !element.isAccountOrSubAccountHidden(activeSubAccount[element.id]))"></v-list-item>
                                                        <template v-if="element.type === AccountType.SingleAccount.type || element.getSubAccount(activeSubAccount[element.id])">
                                                            <v-divider class="my-2" />
                                                            <v-list-item :title="tt('Mark as Reconciled')"
                                                                         :prepend-icon="mdiReceiptTextCheckOutline"
                                                                         @click="updateLastReconciledTime(element.getAccountOrSubAccount(activeSubAccount[element.id]))"
                                                                         v-if="useLastReconciledTime"></v-list-item>
                                                            <v-list-item :title="tt('Move All Transactions')"
                                                                         :prepend-icon="mdiSwapHorizontal"
                                                                         @click="moveAllTransactions(element.getAccountOrSubAccount(activeSubAccount[element.id]))"></v-list-item>
                                                            <v-list-item :title="tt('Clear All Transactions')"
                                                                         :prepend-icon="mdiDeleteSweepOutline"
                                                                         @click="clearAllTransactions(element.getAccountOrSubAccount(activeSubAccount[element.id]))"></v-list-item>
                                                        </template>
                                                        <v-list-item :prepend-icon="mdiDeleteOutline" :title="tt('Delete')"
                                                                     v-if="!activeSubAccount[element.id] || element.getSubAccount(activeSubAccount[element.id])"
                                                                     @click="remove(element)"></v-list-item>
                                                    </v-list>
                                                </v-menu>
                                            </v-btn>
                                        </div>
                                        <div class="px-4 pb-2" v-if="element.type === AccountType.MultiSubAccounts.type">
                                            <v-btn-toggle
                                                class="account-subaccounts"
                                                variant="outlined"
                                                color="primary"
                                                density="compact"
                                                mandatory="force"
                                                rounded="xl"
                                                :disabled="loading"
                                                v-model="activeSubAccount[element.id]"
                                            >
                                                <v-btn :value="''">
                                                    <span>{{ tt('All') }}</span>
                                                </v-btn>
                                                <template :key="subAccount.id" v-for="subAccount in element.subAccounts">
                                                    <v-btn :value="subAccount.id" v-if="showHidden || !subAccount.hidden">
                                                        <span class="ebk-tone-badge ebk-tone-badge--xs" :class="`ebk-tone--${getAccountTone()}`">
                                                            <ItemIcon size="16px" :icon-type="getAccountIconType(subAccount.iconType)" :icon-id="subAccount.icon"
                                                                      :color="subAccount.color" :hidden-status="subAccount.hidden" />
                                                        </span>
                                                        <span class="ms-2">{{ subAccount.name }}</span>
                                                    </v-btn>
                                                </template>
                                            </v-btn-toggle>
                                        </div>
                                        <v-divider />
                                    </div>
                                </div>
                            </template>
                        </draggable-list>
                    </v-card>
                </v-window-item>
            </v-window>
        </template>
    </main-page-layout>

    <account-filter-settings-dialog type="accountListTotalAmount"
                                    v-model:show="showAccountsIncludedInTotalDialog"
                                    @settings:change="showAccountsIncludedInTotalDialog = false" />

    <current-balance-dialog ref="currentBalanceDialog" @saved="reload(false)" />
    <edit-dialog ref="editDialog" />
    <reconciliation-statement-dialog ref="reconciliationStatementDialog"
                                     @error="onShowDateRangeError" />
    <move-all-transactions-dialog ref="moveAllTransactionsDialog" />
    <clear-all-transactions-dialog ref="clearAllTransactionsDialog" />

    <date-range-selection-dialog :title="tt('Custom Date Range')"
                                 v-model:show="showCustomDateRangeDialog"
                                 @dateRange:change="onCustomDateRangeChanged"
                                 @error="onShowDateRangeError" />

    <confirm-dialog ref="confirmDialog"/>
</template>

<script setup lang="ts">
import ConfirmDialog from '@/components/desktop/ConfirmDialog.vue';
import EditDialog from './list/dialogs/EditDialog.vue';
import ReconciliationStatementDialog from './list/dialogs/ReconciliationStatementDialog.vue';
import MoveAllTransactionsDialog from '@/views/desktop/accounts/list/dialogs/MoveAllTransactionsDialog.vue';
import ClearAllTransactionsDialog from '@/views/desktop/accounts/list/dialogs/ClearAllTransactionsDialog.vue';
import AccountFilterSettingsDialog from '@/views/desktop/common/dialogs/AccountFilterSettingsDialog.vue';
import CurrentBalanceDialog from '@/views/desktop/finance/CurrentBalanceDialog.vue';

import NetWorthSplit from '@/components/desktop/NetWorthSplit.vue';
import { isNegativeAsset } from '@/lib/finance/funds.ts';
import { ref, computed, useTemplateRef } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import { useAccountListPageBase } from '@/views/base/accounts/AccountListPageBase.ts';
import { useNetWorthSplit } from '@/views/base/finance/netWorthSplit.ts';

import { useSettingsStore } from '@/stores/setting.ts';
import { useUserStore } from '@/stores/user.ts';
import { useAccountsStore } from '@/stores/account.ts';
import { useDesktopPageStore } from '@/stores/desktopPage.ts';

import { DateRange, DateRangeScene, type LocalizedDateRange, type TimeRangeAndDateType } from '@/core/datetime.ts';
import { AccountType, AccountCategory } from '@/core/account.ts';
import { DEFAULT_RECONCILIATION_STATEMENT_DATE_RANGE_IN_DESKTOP } from '@/core/statistics.ts';
import type { Account } from '@/models/account.ts';

import { isNumber } from '@/lib/common.ts';
import {
    getCurrentUnixTime,
    getDateRangeByDateType,
    getDateRangeByBillingCycleDateType,
    getDateRangeByLastReconciledTimeRangeDateType
} from '@/lib/datetime.ts';
import { getAccountIconType } from '@/lib/icon.ts';
import { getAccountTone } from '@/lib/tone.ts';

import {
    mdiEyeOutline,
    mdiEyeOffOutline,
    mdiCalculatorVariantOutline,
    mdiRefresh,
    mdiPlus,
    mdiCashEdit,
    mdiChevronRight,
    mdiPencilOutline,
    mdiReceiptTextCheckOutline,
    mdiSwapHorizontal,
    mdiDeleteSweepOutline,
    mdiDeleteOutline,
    mdiListBoxOutline,
    mdiInvoiceListOutline,
    mdiDrag,
    mdiDotsVertical
} from '@mdi/js';

interface AccountGroup {
    category: AccountCategory;
    accounts: Account[];
    visibleCount: number;
}

type ConfirmDialogType = InstanceType<typeof ConfirmDialog>;
type EditDialogType = InstanceType<typeof EditDialog>;
type CurrentBalanceDialogType = InstanceType<typeof CurrentBalanceDialog>;
type ReconciliationStatementDialogType = InstanceType<typeof ReconciliationStatementDialog>;
type MoveAllTransactionsDialogType = InstanceType<typeof MoveAllTransactionsDialog>;
type ClearAllTransactionsDialogType = InstanceType<typeof ClearAllTransactionsDialog>;

const { tt, getAllDateRanges, getCurrencyName, joinMultiText } = useI18n();

const {
    loading,
    showHidden,
    displayOrderModified,
    showAccountBalance,
    customAccountCategoryOrder,
    defaultAccountCategory,
    firstDayOfWeek,
    fiscalYearStart,
    useLastReconciledTime,
    allAccounts,
    allCategorizedAccountsMap,
    allAccountCount,
    netAssets,
    totalAssets,
    totalLiabilities,
    canShowAvailableCredit,
    accountCategoryTotalBalance,
    accountBalance,
    accountAvailableCredit
} = useAccountListPageBase();

const settingsStore = useSettingsStore();
const { split } = useNetWorthSplit(() => showAccountBalance.value, () => settingsStore.appSettings.totalAmountExcludeAccountIds);
const userStore = useUserStore();
const accountsStore = useAccountsStore();
const desktopPageStore = useDesktopPageStore();

const confirmDialog = useTemplateRef<ConfirmDialogType>('confirmDialog');
const editDialog = useTemplateRef<EditDialogType>('editDialog');
const currentBalanceDialog = useTemplateRef<CurrentBalanceDialogType>('currentBalanceDialog');
const reconciliationStatementDialog = useTemplateRef<ReconciliationStatementDialogType>('reconciliationStatementDialog');
const moveAllTransactionsDialog = useTemplateRef<MoveAllTransactionsDialogType>('moveAllTransactionsDialog');
const clearAllTransactionsDialog = useTemplateRef<ClearAllTransactionsDialogType>('clearAllTransactionsDialog');

const activeTab = ref<string>('accountPage');
const activeSubAccount = ref<Record<string, string>>({});
const accountToShowReconciliationStatement = ref<Account | null>(null);
const showAccountsIncludedInTotalDialog = ref<boolean>(false);
const showCustomDateRangeDialog = ref<boolean>(false);

const hasAnyVisibleAccount = computed<boolean>(() => accountsStore.allVisibleAccountsCount > 0);

// One block for each kind of account that has something to show.
const accountGroups = computed<AccountGroup[]>(() => AccountCategory.values(customAccountCategoryOrder.value).map(category => {
    const accounts = allCategorizedAccountsMap.value[category.type]?.accounts ?? [];

    return {
        category: category,
        accounts: accounts,
        visibleCount: showHidden.value ? accounts.length : accounts.filter(account => !account.hidden).length
    };
}).filter(group => group.visibleCount > 0));

const summaries = computed(() => [
    { title: 'Net assets', amount: netAssets.value, color: '' },
    { title: 'Total assets', amount: totalAssets.value, color: 'text-income' },
    { title: 'Total liabilities', amount: totalLiabilities.value, color: 'text-expense' }
]);

function reload(force: boolean): void {
    loading.value = true;

    accountsStore.loadAllAccounts({
        force: force
    }).then(() => {
        loading.value = false;
        displayOrderModified.value = false;

        if (allAccounts.value) {
            for (const account of allAccounts.value) {
                if (account.type === AccountType.MultiSubAccounts.type && !activeSubAccount.value[account.id]) {
                    activeSubAccount.value[account.id] = '';
                }
            }
        }

        if (force) {
            desktopPageStore.addToast('Account list has been updated');
        }
    }).catch(error => {
        loading.value = false;

        if (error && error.isUpToDate) {
            displayOrderModified.value = false;
        }

        if (!error.processed) {
            desktopPageStore.addErrorToast(error);
        }
    });
}

function accountCurrency(account: Account): string | null {
    if (account.type === AccountType.SingleAccount.type) {
        return getCurrencyName(account.currency);
    } else if (account.type === AccountType.MultiSubAccounts.type) {
        const subAccountCurrencies = account.getSubAccountCurrencies(showHidden.value, activeSubAccount.value[account.id])
            .map(currencyCode => getCurrencyName(currencyCode));
        return joinMultiText(subAccountCurrencies);
    } else {
        return null;
    }
}

function accountReconciliationStatementDateRanges(account: Account): LocalizedDateRange[] {
    return getAllDateRanges(DateRangeScene.Normal, {
        includeCustom: true,
        includeBillingCycle: !!accountsStore.getAccountStatementDate(account.id),
        includeLastReconciledTimeRange: userStore.currentUserUseLastReconciledTime && !!account.lastReconciledTime
    });
}

function add(): void {
    editDialog.value?.open({
        category: (accountGroups.value[0]?.category ?? defaultAccountCategory.value).type
    }).then(result => {
        if (result && result.message) {
            desktopPageStore.addToast(result.message);
        }
    }).catch(error => {
        if (error) {
            desktopPageStore.addErrorToast(error);
        }
    });
}

function edit(account: Account): void {
    editDialog.value?.open({
        id: account.id,
        currentAccount: account
    }).then(result => {
        if (result && result.message) {
            desktopPageStore.addToast(result.message);
        }

        if (accountsStore.accountListStateInvalid && !loading.value) {
            reload(false);
        }
    }).catch(error => {
        if (error) {
            desktopPageStore.addErrorToast(error);
        }
    });
}

function showReconciliationStatementDialog(account: Account, dateRangeType?: number): void {
    if (!isNumber(dateRangeType)) {
        const defualtDateRange = DateRange.valueOf(settingsStore.appSettings.reconciliationStatementButtonDefaultDateRangeTypeInDesktop);

        if (!defualtDateRange) {
            dateRangeType = DEFAULT_RECONCILIATION_STATEMENT_DATE_RANGE_IN_DESKTOP.type;
        } else if (defualtDateRange.isBillingCycle && !accountsStore.getAccountStatementDate(account.id)) {
            dateRangeType = DEFAULT_RECONCILIATION_STATEMENT_DATE_RANGE_IN_DESKTOP.type;
        } else if (defualtDateRange.isLastReconciledTimeRange && (!userStore.currentUserUseLastReconciledTime || !account.lastReconciledTime)) {
            dateRangeType = DEFAULT_RECONCILIATION_STATEMENT_DATE_RANGE_IN_DESKTOP.type;
        } else {
            dateRangeType = defualtDateRange.type;
        }
    }

    if (!isNumber(dateRangeType) || dateRangeType === DateRange.Custom.type) {
        accountToShowReconciliationStatement.value = account;
        showCustomDateRangeDialog.value = true;
        return;
    }

    let dateRange: TimeRangeAndDateType | null = null;

    if (DateRange.isBillingCycle(dateRangeType)) {
        dateRange = getDateRangeByBillingCycleDateType(dateRangeType, firstDayOfWeek.value, fiscalYearStart.value, accountsStore.getAccountStatementDate(account.id));
    } else if (DateRange.isLastReconciledTimeRange(dateRangeType)) {
        dateRange = getDateRangeByLastReconciledTimeRangeDateType(dateRangeType, account.lastReconciledTime);
    } else {
        dateRange = getDateRangeByDateType(dateRangeType, firstDayOfWeek.value, fiscalYearStart.value);
    }

    if (!dateRange) {
        return;
    }

    reconciliationStatementDialog.value?.open({
        accountId: account.id,
        startTime: dateRange.minTime,
        endTime: dateRange.maxTime
    });
}

function updateLastReconciledTime(account: Account): void {
    confirmDialog.value?.open('Are you sure you want to update the last reconciled time of this account to the current time?').then(() => {
        loading.value = true;

        accountsStore.updateAccountLastReconciledTime(account.id, getCurrentUnixTime()).then(() => {
            loading.value = false;
            desktopPageStore.addToast('Last reconciled time have been updated');

            if (accountsStore.accountListStateInvalid && !loading.value) {
                reload(false);
            }

        }).catch(error => {
            loading.value = false;

            if (error) {
                desktopPageStore.addErrorToast(error);
            }
        });
    });
}

function moveAllTransactions(account: Account): void {
    moveAllTransactionsDialog.value?.open(account).then(() => {
        desktopPageStore.addToast('All transactions in this account have been moved.');

        if (accountsStore.accountListStateInvalid && !loading.value) {
            reload(false);
        }
    });
}

function clearAllTransactions(account: Account): void {
    clearAllTransactionsDialog.value?.open(account).then(() => {
        desktopPageStore.addToast('All transactions in this account have been cleared');

        if (accountsStore.accountListStateInvalid && !loading.value) {
            reload(false);
        }
    });
}

function hide(account: Account, targetAccount: Account, hidden: boolean): void {
    loading.value = true;

    accountsStore.hideAccount({
        account: targetAccount,
        hidden: hidden
    }).then(() => {
        if (hidden && !showHidden.value && activeSubAccount.value[account.id]) {
            activeSubAccount.value[account.id] = '';
        }

        loading.value = false;
    }).catch(error => {
        loading.value = false;

        if (!error.processed) {
            desktopPageStore.addErrorToast(error);
        }
    });
}

function remove(account: Account): void {
    if (activeSubAccount.value[account.id]) {
        const subAccount: Account | null = account.getSubAccount(activeSubAccount.value[account.id]);

        if (!subAccount) {
            desktopPageStore.addToast('Unable to delete this sub-account');
            return;
        }

        confirmDialog.value?.open('Are you sure you want to delete this sub-account?').then(() => {
            loading.value = true;

            accountsStore.deleteSubAccount({
                subAccount: subAccount
            }).then(() => {
                activeSubAccount.value[account.id] = '';
                loading.value = false;
            }).catch(error => {
                loading.value = false;

                if (!error.processed) {
                    desktopPageStore.addErrorToast(error);
                }
            });
        });
    } else {
        confirmDialog.value?.open('Are you sure you want to delete this account?').then(() => {
            loading.value = true;

            accountsStore.deleteAccount({
                account: account
            }).then(() => {
                loading.value = false;
            }).catch(error => {
                loading.value = false;

                if (!error.processed) {
                    desktopPageStore.addErrorToast(error);
                }
            });
        });
    }
}

function saveSortResult(): void {
    if (!displayOrderModified.value) {
        return;
    }

    loading.value = true;

    accountsStore.updateAccountDisplayOrders().then(() => {
        loading.value = false;
        displayOrderModified.value = false;
    }).catch(error => {
        loading.value = false;

        if (!error.processed) {
            desktopPageStore.addErrorToast(error);
        }
    });
}

function onMove(event: { moved: { element: { id: string }, oldIndex: number, newIndex: number } }): void {
    if (!event || !event.moved) {
        return;
    }

    const moveEvent = event.moved;

    if (!moveEvent.element || !moveEvent.element.id) {
        desktopPageStore.addToast('Unable to move account');
        return;
    }

    accountsStore.changeAccountDisplayOrder({
        accountId: moveEvent.element.id,
        from: moveEvent.oldIndex,
        to: moveEvent.newIndex,
        updateListOrder: false,
        updateGlobalListOrder: true
    }).then(() => {
        displayOrderModified.value = true;
    }).catch(error => {
        desktopPageStore.addErrorToast(error);
    });
}

function onCustomDateRangeChanged(minUnixTime: number, maxUnixTime: number): void {
    if (!accountToShowReconciliationStatement.value) {
        desktopPageStore.addToast('An error occurred');
        return;
    }

    showCustomDateRangeDialog.value = false;

    reconciliationStatementDialog.value?.open({
        accountId: accountToShowReconciliationStatement.value.id,
        startTime: minUnixTime,
        endTime: maxUnixTime
    });

    accountToShowReconciliationStatement.value = null;
}

function onShowDateRangeError(message: string): void {
    desktopPageStore.addErrorToast(message);
}

reload(false);
</script>

<style>
.account-summary-amount {
    font-size: 1.375rem;
    font-weight: 700;
    line-height: 1.75rem;
    font-variant-numeric: tabular-nums;
}

.account-group-header {
    min-height: 48px;
}

.account-group-name {
    font-size: 0.9375rem;
    font-weight: 600;
}

.account-group-total,
.account-row .account-balance {
    font-size: 0.875rem;
    font-weight: 600;
    font-variant-numeric: tabular-nums;
}

.account-row .account-title {
    min-width: 0;
}

.account-row .account-name {
    color: rgb(var(--v-theme-on-surface));
    font-size: 0.875rem;
    font-weight: 500;
}

.account-row .account-note {
    font-size: 0.75rem;
    color: rgba(var(--v-theme-on-surface), var(--v-medium-emphasis-opacity));
}

.account-row .drag-handle {
    cursor: grab;
}

.account-subaccounts {
    overflow-x: auto;
    white-space: nowrap;
    min-height: 34px;
}
</style>
