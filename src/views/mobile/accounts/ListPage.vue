<template>
    <f7-page class="accounts-page" :ptr="!sortable" @ptr:refresh="reload" @page:afterin="onPageAfterIn">
        <f7-navbar>
            <f7-nav-left :class="{ 'disabled': loading }" :back-link="tt('Back')" v-if="!sortable"></f7-nav-left>
            <f7-nav-left v-else-if="sortable">
                <f7-link icon-f7="xmark" :class="{ 'disabled': displayOrderSaving }" :aria-label="tt('Cancel')" @click="cancelSort"></f7-link>
            </f7-nav-left>
            <f7-nav-title :title="tt('Banks and cards')"></f7-nav-title>
            <f7-nav-right :class="{ 'navbar-compact-icons': true, 'disabled': loading }">
                <screen-help path="/account/list" />
                <f7-link icon-f7="plus" href="/account/add" :aria-label="tt('Add')" data-tour="new-account" v-if="!sortable"></f7-link>
                <f7-link icon-f7="checkmark_alt" :class="{ 'disabled': displayOrderSaving || !displayOrderModified }" :aria-label="tt('Save')" @click="saveSortResult" v-else-if="sortable"></f7-link>
            </f7-nav-right>
        </f7-navbar>

        <section-tabs current="/account/list" v-if="!sortable" />

        <template #fixed>
            <main-tab-bar active="menu" v-if="!sortable" />
        </template>

        <div class="account-net-worth" :class="{ 'skeleton-text': loading }">
            <div class="account-net-worth-label">
                {{ tt('Net assets') }}
                <f7-link :aria-label="showAccountBalance ? tt('Hide Account Balance') : tt('Show Account Balance')"
                         @click="showAccountBalance = !showAccountBalance">
                    <f7-icon :f7="showAccountBalance ? 'eye_slash_fill' : 'eye_fill'"></f7-icon>
                </f7-link>
            </div>
            <div class="account-net-worth-value" :class="{ 'account-net-worth-long': netAssets.length > 15 }">{{ netAssets }}</div>
            <net-worth-split :available="split.available" :locked="split.locked" v-if="split" />
            <div class="account-net-worth-parts">
                <div>
                    <div class="account-net-worth-label">{{ tt('Total assets') }}</div>
                    <strong>{{ totalAssets }}</strong>
                </div>
                <div>
                    <div class="account-net-worth-label">{{ tt('Total liabilities') }}</div>
                    <strong class="text-expense">{{ totalLiabilities }}</strong>
                </div>
            </div>
        </div>

        <f7-list strong inset class="account-today" data-tour="current-balance" v-if="!loading && !sortable">
            <f7-list-item link="/finance/current-balance" :title="tt('currentBalance.action')">
                <template #media>
                    <f7-icon f7="pencil_circle_fill"></f7-icon>
                </template>
            </f7-list-item>
        </f7-list>

        <div class="skeleton-text" v-if="loading">
            <f7-list strong inset dividers sortable class="list-has-group-title account-list margin-vertical"
                     :key="listIdx" v-for="listIdx in [ 1, 2, 3 ]">
                <f7-list-item group-title :sortable="false">
                    <small>
                        <span>Account Category</span>
                        <span style="margin-inline-start: 10px">0.00 USD</span>
                    </small>
                </f7-list-item>
                <f7-list-item class="nested-list-item" after="0.00 USD" link="#"
                              :key="itemIdx" v-for="itemIdx in (listIdx === 1 ? [ 1 ] : [ 1, 2 ])">
                    <template #media>
                        <f7-icon f7="app_fill"></f7-icon>
                    </template>
                    <template #title>
                        <div class="display-flex padding-top-half padding-bottom-half">
                            <div class="nested-list-item-title">
                                <span>Account Name</span>
                            </div>
                        </div>
                    </template>
                </f7-list-item>
            </f7-list>
        </div>

        <f7-list strong inset dividers class="margin-vertical" v-if="!loading && noAvailableAccount">
            <f7-list-item :title="tt('No available account')"></f7-list-item>
        </f7-list>

        <div :key="accountCategory.type"
             :style="{ '--ebk-step-delay': getAccountCategoryStepDelay(accountCategory) }"
             v-for="accountCategory in AccountCategory.values(customAccountCategoryOrder)"
             v-show="!loading && ((showHidden && hasAccount(accountCategory, false)) || hasAccount(accountCategory, true))">
            <f7-list strong inset dividers sortable class="list-has-group-title account-list margin-vertical"
                     :sortable-enabled="sortable"
                     v-if="allCategorizedAccountsMap[accountCategory.type]"
                     @sortable:sort="onSort">
                <f7-list-item group-title class="justify-content-space-between" :sortable="false">
                    <small>
                        <span>{{ tt(accountCategory.name) }}</span>
                        <span style="margin-inline-start: 10px" :class="{ 'text-expense': accountCategory.isLiability && !showAvailableCreditForCreditCard }">{{ accountCategoryTotalBalance(accountCategory, showAvailableCreditForCreditCard) }}</span>
                    </small>
                    <small class="account-list-credit-card-amount-link" :class="{ 'disabled': sortable }"
                         v-if="accountCategory.type === AccountCategory.CreditCard.type">
                        <f7-link href="#" class="text-color-gray" popover-open=".credit-card-amount-popover"
                                 :aria-label="showAvailableCreditForCreditCard ? tt('pageSpecific.accountListPage.availableBalance') : tt('pageSpecific.accountListPage.outstandingBalance')">
                            <span v-if="showAvailableCreditForCreditCard">{{ tt('pageSpecific.accountListPage.availableBalance') }}</span>
                            <f7-icon class="picker-chevron bold-chevron" f7="chevron_up_chevron_down"></f7-icon>
                        </f7-link>
                    </small>
                </f7-list-item>
                <f7-list-item swipeout
                              class="nested-list-item"
                              :id="getAccountDomId(account)"
                              :class="{ 'has-child-list-item': account.type === AccountType.MultiSubAccounts.type && hasVisibleSubAccount(account), 'actual-first-child': account.id === firstShowingIds.accounts[accountCategory.type], 'actual-last-child': account.id === lastShowingIds.accounts[accountCategory.type] }"
                              :link="!sortable ? '/transaction/list?accountIds=' + account.id : null"
                              no-chevron
                              :key="account.id"
                              v-for="account in allCategorizedAccountsMap[accountCategory.type]!.accounts"
                              v-show="showHidden || !account.hidden"
                              @taphold="setSortable()"
                >
                    <template #media v-if="account.type !== AccountType.MultiSubAccounts.type || !hasVisibleSubAccount(account)">
                        <span class="ebk-tone-badge" :class="`ebk-tone--${getAccountTone()}`">
                            <ItemIcon :icon-type="getAccountIconType(account.iconType)" :icon-id="account.icon" :color="account.color">
                                <f7-badge color="gray" class="right-bottom-icon" v-if="account.hidden">
                                    <f7-icon f7="eye_slash_fill"></f7-icon>
                                </f7-badge>
                            </ItemIcon>
                        </span>
                    </template>

                    <template #after v-if="account.type === AccountType.SingleAccount.type">
                        <span :class="{ 'text-expense': account.isLiability && !showAvailableCreditForCreditCard }">{{ accountBalanceOrAvailableCredit(account, undefined, showAvailableCreditForCreditCard, showAccountBalance) }}</span>
                    </template>

                    <template #title>
                        <div class="nested-list-item-inner display-flex padding-top-half padding-bottom-half">
                            <span class="ebk-tone-badge" :class="`ebk-tone--${getAccountTone()}`"
                                  v-if="account.type === AccountType.MultiSubAccounts.type && hasVisibleSubAccount(account)">
                                <ItemIcon :icon-type="getAccountIconType(account.iconType)" :icon-id="account.icon" :color="account.color">
                                    <f7-badge color="gray" class="right-bottom-icon" v-if="account.hidden">
                                        <f7-icon f7="eye_slash_fill"></f7-icon>
                                    </f7-badge>
                                </ItemIcon>
                            </span>
                            <div class="nested-list-item-title">
                                <span>{{ account.name }}</span>
                                <div class="item-footer finance-text-warning" v-if="account.type === AccountType.SingleAccount.type && isNegativeAsset(account)">{{ tt('negativeBalanceHint') }}</div>
                                <div class="item-footer" v-if="account.comment">{{ account.comment }}</div>
                                <a href="#" class="item-footer account-due-link" v-else-if="cardOf(account.id)?.configured === false"
                                   @click.stop.prevent="f7router.navigate('/finance/bills')">{{ tt('Set due date') }}</a>
                                <div class="item-footer" v-else-if="cardOf(account.id)">{{ tt('format.misc.accountDueDay', { day: cardOf(account.id)!.dueDay }) }}</div>
                            </div>
                            <div class="nested-list-item-after" v-if="account.type === AccountType.MultiSubAccounts.type">
                                <span :class="{ 'text-expense': account.isLiability && !showAvailableCreditForCreditCard }">{{ accountBalanceOrAvailableCredit(account, undefined, showAvailableCreditForCreditCard, showAccountBalance) }}</span>
                            </div>
                        </div>
                        <li v-if="account.type === AccountType.MultiSubAccounts.type">
                            <ul class="no-padding">
                                <f7-list-item class="no-sortable nested-list-item-child"
                                              :class="{ 'actual-first-child': subAccount.id === firstShowingIds.subAccounts[account.id], 'actual-last-child': subAccount.id === lastShowingIds.subAccounts[account.id] }"
                                              :id="getAccountDomId(subAccount)"
                                              :title="subAccount.name" :footer="subAccount.comment"
                                              :link="!sortable ? '/transaction/list?accountIds=' + subAccount.id : null"
                                              no-chevron
                                              :key="subAccount.id"
                                              v-for="subAccount in account.subAccounts"
                                              v-show="showHidden || !subAccount.hidden"
                                >
                                    <template #media>
                                        <span class="ebk-tone-badge ebk-tone-badge--sm" :class="`ebk-tone--${getAccountTone()}`">
                                            <ItemIcon :icon-type="getAccountIconType(subAccount.iconType)" :icon-id="subAccount.icon" :color="subAccount.color">
                                                <f7-badge color="gray" class="right-bottom-icon" v-if="subAccount.hidden">
                                                    <f7-icon f7="eye_slash_fill"></f7-icon>
                                                </f7-badge>
                                            </ItemIcon>
                                        </span>
                                    </template>
                                    <template #after v-if="!showAvailableCreditForCreditCard || account.category !== AccountCategory.CreditCard.type">
                                        <span :class="{ 'text-expense': subAccount.isLiability }">{{ accountBalance(account, subAccount.id, showAccountBalance) }}</span>
                                    </template>
                                </f7-list-item>
                            </ul>
                        </li>
                    </template>
                    <f7-swipeout-actions :left="textDirection === TextDirection.LTR"
                                         :right="textDirection === TextDirection.RTL"
                                         v-if="sortable">
                        <f7-swipeout-button class="padding-horizontal" overswipe close
                                            :aria-label="account.hidden ? tt('Show') : tt('Hide')"
                                            :color="account.hidden ? 'blue' : 'gray'"
                                            @click="hide(account, !account.hidden)">
                            <f7-icon :f7="account.hidden ? 'eye' : 'eye_slash'"></f7-icon>
                        </f7-swipeout-button>
                    </f7-swipeout-actions>
                    <f7-swipeout-actions :left="textDirection === TextDirection.RTL"
                                         :right="textDirection === TextDirection.LTR"
                                         v-if="!sortable">
                        <f7-swipeout-button class="swipe-edit" close :text="tt('Edit')" @click="edit(account)"></f7-swipeout-button>
                        <f7-swipeout-button color="primary" close :text="tt('More')" @click="showMoreActionSheetForAccount(account)"></f7-swipeout-button>
                        <f7-swipeout-button color="red" class="padding-horizontal" :aria-label="tt('Delete')" @click="remove(account, false)">
                            <f7-icon f7="trash"></f7-icon>
                        </f7-swipeout-button>
                    </f7-swipeout-actions>
                </f7-list-item>
            </f7-list>
        </div>

        <f7-block class="margin-vertical" v-if="!loading && !sortable">
            <f7-button tonal round :class="{ 'disabled': !allAccountCount }" @click="showMoreActionSheet = true">{{ tt('More options') }}</f7-button>
        </f7-block>

        <f7-actions close-by-outside-click close-on-escape :opened="showAccountMoreActionSheet" @actions:closed="showAccountMoreActionSheet = false">
            <f7-actions-group v-if="accountForMoreActionSheet && accountForMoreActionSheet.type === AccountType.SingleAccount.type">
                <f7-actions-button @click="showReconciliationStatement(accountForMoreActionSheet)">{{ tt('Reconciliation Statement') }}</f7-actions-button>
                <f7-actions-button @click="updateLastReconciledTime(accountForMoreActionSheet)" v-if="useLastReconciledTime">{{ tt('Mark as Reconciled') }}</f7-actions-button>
            </f7-actions-group>
            <f7-actions-group v-if="accountForMoreActionSheet && accountForMoreActionSheet.type === AccountType.SingleAccount.type">
                <f7-actions-button @click="moveAllTransactions(accountForMoreActionSheet)">{{ tt('Move All Transactions') }}</f7-actions-button>
                <f7-actions-button color="red" @click="showPasswordSheetForClearAllTransaction(accountForMoreActionSheet)">{{ tt('Clear All Transactions') }}</f7-actions-button>
            </f7-actions-group>
            <template v-if="accountForMoreActionSheet && accountForMoreActionSheet.type === AccountType.MultiSubAccounts.type">
                <f7-actions-group :key="subAccount.id"
                                  v-for="subAccount in accountForMoreActionSheet.subAccounts"
                                  v-show="showHidden || !subAccount.hidden">
                    <f7-actions-label>{{ subAccount.name }}</f7-actions-label>
                    <f7-actions-button @click="showReconciliationStatement(subAccount)">{{ tt('Reconciliation Statement') }}</f7-actions-button>
                    <f7-actions-button @click="updateLastReconciledTime(subAccount)" v-if="useLastReconciledTime">{{ tt('Mark as Reconciled') }}</f7-actions-button>
                    <f7-actions-button @click="moveAllTransactions(subAccount)">{{ tt('Move All Transactions') }}</f7-actions-button>
                    <f7-actions-button color="red" @click="showPasswordSheetForClearAllTransaction(subAccount)">{{ tt('Clear All Transactions') }}</f7-actions-button>
                </f7-actions-group>
            </template>
            <f7-actions-group>
                <f7-actions-button bold close>{{ tt('Cancel') }}</f7-actions-button>
            </f7-actions-group>
        </f7-actions>

        <f7-actions close-by-outside-click close-on-escape :opened="showMoreActionSheet" @actions:closed="showMoreActionSheet = false">
            <f7-actions-group>
                <f7-actions-button :class="{ 'disabled': maxCategoryAccountCount < 2 }" @click="setSortable()">{{ tt('Sort') }}</f7-actions-button>
                <f7-actions-button v-if="!showHidden" @click="showHidden = true">{{ tt('Show Hidden Accounts') }}</f7-actions-button>
                <f7-actions-button v-if="showHidden" @click="showHidden = false">{{ tt('Hide Hidden Accounts') }}</f7-actions-button>
            </f7-actions-group>
            <f7-actions-group v-if="hasAnyVisibleAccount">
                <f7-actions-button @click="setAccountsIncludedInTotal()">{{ tt('Set Accounts Included in Total') }}</f7-actions-button>
            </f7-actions-group>
            <f7-actions-group>
                <f7-actions-button bold close>{{ tt('Cancel') }}</f7-actions-button>
            </f7-actions-group>
        </f7-actions>

        <f7-actions close-by-outside-click close-on-escape :opened="showDeleteActionSheet" @actions:closed="showDeleteActionSheet = false">
            <f7-actions-group>
                <f7-actions-label>{{ tt('Are you sure you want to delete this account?') }}</f7-actions-label>
                <f7-actions-button color="red" @click="remove(accountToDelete, true)">{{ tt('Delete') }}</f7-actions-button>
            </f7-actions-group>
            <f7-actions-group>
                <f7-actions-button bold close>{{ tt('Cancel') }}</f7-actions-button>
            </f7-actions-group>
        </f7-actions>

        <f7-popover class="credit-card-amount-popover">
            <f7-list dividers>
                <f7-list-item link="#" no-chevron popover-close
                              :title="tt('Outstanding Balance')"
                              :class="{ 'list-item-selected': !showAvailableCreditForCreditCard }"
                              @click="showAvailableCreditForCreditCard = false">
                    <template #after>
                        <f7-icon class="list-item-checked-icon" f7="checkmark_alt" v-if="!showAvailableCreditForCreditCard" />
                    </template>
                </f7-list-item>
                <f7-list-item link="#" no-chevron popover-close
                              :title="tt('Available Credit')"
                              :class="{ 'list-item-selected': showAvailableCreditForCreditCard }"
                              @click="showAvailableCreditForCreditCard = true">
                    <template #after>
                        <f7-icon class="list-item-checked-icon" f7="checkmark_alt" v-if="showAvailableCreditForCreditCard" />
                    </template>
                </f7-list-item>
            </f7-list>
        </f7-popover>

        <password-input-sheet :title="tt('Are you sure you want to clear all transactions?')"
                              :hint="tt('format.misc.clearTransactionsInAccountTip', { account: accountToClearTransactions?.name ?? 'undefined' })"
                              :confirm-disabled="clearingData"
                              :cancel-disabled="clearingData"
                              color="red"
                              v-model:show="showInputPasswordSheetForClearAllTransactions"
                              v-model="currentPasswordForClearData"
                              @password:confirm="clearAllTransactions">
        </password-input-sheet>
    </f7-page>
</template>

<script setup lang="ts">
import ScreenHelp from '@/components/mobile/ScreenHelp.vue';
import MainTabBar from '@/components/mobile/MainTabBar.vue';
import SectionTabs from '@/components/mobile/SectionTabs.vue';

import NetWorthSplit from '@/components/mobile/NetWorthSplit.vue';
import { isNegativeAsset } from '@/lib/finance/funds.ts';
import { ref, computed } from 'vue';
import type { Router } from 'framework7/types';

import { useI18n } from '@/locales/helpers.ts';
import { useI18nUIComponents, showLoading, hideLoading } from '@/lib/ui/mobile.ts';
import { useAccountListPageBase } from '@/views/base/accounts/AccountListPageBase.ts';
import { useNetWorthSplit } from '@/views/base/finance/netWorthSplit.ts';
import { useAssetSummaryWidgetBase } from '@/views/base/overview/AssetSummaryWidgetBase.ts';

import { useRootStore } from '@/stores/index.ts';
import { useSettingsStore } from '@/stores/setting.ts';
import { useAccountsStore } from '@/stores/account.ts';

import { TextDirection } from '@/core/text.ts';
import { AccountType, AccountCategory, CreditCardAmountDisplayType } from '@/core/account.ts';
import type { Account, AccountShowingIds } from '@/models/account.ts';

import { getCurrentUnixTime } from '@/lib/datetime.ts';
import { getAccountIconType } from '@/lib/icon.ts';
import { getAccountTone } from '@/lib/tone.ts';
import services from '@/lib/services.ts';
import type { CardResponse } from '@/models/finance_bills.ts';
import { onSwipeoutDeleted } from '@/lib/ui/mobile.ts';

const props = defineProps<{
    f7router: Router.Router;
}>();

const { tt, getCurrentLanguageTextDirection } = useI18n();
const { showAlert, showConfirm, showToast, routeBackOnError } = useI18nUIComponents();

const {
    loading,
    showHidden,
    displayOrderModified,
    showAccountBalance,
    customAccountCategoryOrder,
    useLastReconciledTime,
    allCategorizedAccountsMap,
    allAccountCount,
    maxCategoryAccountCount,
    accountCategoryTotalBalance,
    accountBalance,
    accountBalanceOrAvailableCredit
} = useAccountListPageBase();

const { netAssets, totalAssets, totalLiabilities } = useAssetSummaryWidgetBase('accountList');
const { split } = useNetWorthSplit(() => showAccountBalance.value, () => settingsStore.appSettings.totalAmountExcludeAccountIds);

const cards = ref<CardResponse[]>([]);

function cardOf(accountId: string): CardResponse | undefined {
    return cards.value.find(card => card.accountId === accountId);
}

// The due day under each card; the list works without it.
function loadCards(): void {
    const now = new Date();

    services.getFinanceCards({ year: now.getFullYear(), month: now.getMonth() + 1 }).then(response => {
        cards.value = response.data?.result ?? [];
    }).catch(() => {
        cards.value = [];
    });
}

const rootStore = useRootStore();
const settingsStore = useSettingsStore();
const accountsStore = useAccountsStore();

const loadingError = ref<unknown | null>(null);
const sortable = ref<boolean>(false);
const accountForMoreActionSheet = ref<Account | null>(null);
const accountToDelete = ref<Account | null>(null);
const accountToClearTransactions = ref<Account | null>(null);
const currentPasswordForClearData = ref<string>('');
const updatingLastReconciledTime = ref<boolean>(false);
const clearingData = ref<boolean>(false);
const showAccountMoreActionSheet = ref<boolean>(false);
const showMoreActionSheet = ref<boolean>(false);
const showDeleteActionSheet = ref<boolean>(false);
const showInputPasswordSheetForClearAllTransactions = ref<boolean>(false);
const displayOrderSaving = ref<boolean>(false);

const textDirection = computed<TextDirection>(() => getCurrentLanguageTextDirection());
const showAvailableCreditForCreditCard = ref<boolean>(settingsStore.appSettings.defaultCreditCardAmountDisplayTypeInMobile === CreditCardAmountDisplayType.AvailableCredit.type);
const firstShowingIds = computed<AccountShowingIds>(() => accountsStore.getFirstShowingIds(showHidden.value));
const lastShowingIds = computed<AccountShowingIds>(() => accountsStore.getLastShowingIds(showHidden.value));
const shownCategoryTypes = computed<number[]>(() => AccountCategory.values(customAccountCategoryOrder.value)
    .filter(category => hasAccount(category, !showHidden.value))
    .map(category => category.type));
const hasAnyVisibleAccount = computed<boolean>(() => accountsStore.allVisibleAccountsCount > 0);
const noAvailableAccount = computed<boolean>(() => {
    if (showHidden.value) {
        return accountsStore.allAvailableAccountsCount < 1;
    } else {
        return accountsStore.allVisibleAccountsCount < 1;
    }
});

function hasAccount(accountCategory: AccountCategory, visibleOnly: boolean): boolean {
    return accountsStore.hasAccount(accountCategory, visibleOnly);
}

// Net worth comes in first, then the shortcut, then each group on screen: at most five steps.
function getAccountCategoryStepDelay(accountCategory: AccountCategory): string {
    return `${Math.min(shownCategoryTypes.value.indexOf(accountCategory.type) + 2, 4) * 30}ms`;
}

function hasVisibleSubAccount(account: Account): boolean {
    return accountsStore.hasVisibleSubAccount(showHidden.value, account);
}

function getAccountDomId(account: Account): string {
    return 'account_' + account.id;
}

function parseAccountIdFromDomId(domId: string): string | null {
    if (!domId || domId.indexOf('account_') !== 0) {
        return null;
    }

    return domId.substring(8); // account_
}

function init(): void {
    loading.value = true;
    loadCards();

    accountsStore.loadAllAccounts({
        force: false
    }).then(() => {
        loading.value = false;
    }).catch(error => {
        if (error.processed) {
            loading.value = false;
        } else {
            loadingError.value = error;
            showToast(error.message || error);
        }
    });
}

function reload(done?: () => void): void {
    if (sortable.value) {
        done?.();
        return;
    }

    const force = !!done;

    accountsStore.loadAllAccounts({
        force: force
    }).then(() => {
        done?.();

        if (force) {
            showToast('Account list has been updated');
        }
    }).catch(error => {
        done?.();

        if (!error.processed) {
            showToast(error.message || error);
        }
    });
}

function edit(account: Account): void {
    props.f7router.navigate('/account/edit?id=' + account.id);
}

function showMoreActionSheetForAccount(account: Account): void {
    accountForMoreActionSheet.value = account;
    showAccountMoreActionSheet.value = true;
}

function showReconciliationStatement(account: Account | null): void {
    if (!account) {
        showAlert('An error occurred');
        return;
    }

    props.f7router.navigate('/account/reconciliation_statements?accountId=' + account.id);
    showAccountMoreActionSheet.value = false;
    accountForMoreActionSheet.value = null;
}

function updateLastReconciledTime(account: Account | null): void {
    if (!account) {
        showAlert('An error occurred');
        return;
    }

    showConfirm('Are you sure you want to update the last reconciled time of this account to the current time?', () => {
        updatingLastReconciledTime.value = true;
        showLoading(() => updatingLastReconciledTime.value);

        accountsStore.updateAccountLastReconciledTime(account.id, getCurrentUnixTime()).then(() => {
            updatingLastReconciledTime.value = false;
            hideLoading();
            showToast('Last reconciled time have been updated');

            if (accountsStore.accountListStateInvalid && !loading.value) {
                reload();
            }
        }).catch(error => {
            updatingLastReconciledTime.value = false;
            hideLoading();

            if (!error.processed) {
                showToast(error.message || error);
            }
        });

        showAccountMoreActionSheet.value = false;
        accountForMoreActionSheet.value = null;
    });
}

function moveAllTransactions(account: Account | null): void {
    if (!account) {
        showAlert('An error occurred');
        return;
    }

    props.f7router.navigate('/account/move_all_transactions?fromAccountId=' + account.id);
    showAccountMoreActionSheet.value = false;
    accountForMoreActionSheet.value = null;
}

function showPasswordSheetForClearAllTransaction(account: Account | null): void {
    if (!account) {
        showAlert('An error occurred');
        return;
    }

    accountToClearTransactions.value = account;
    currentPasswordForClearData.value = '';
    showInputPasswordSheetForClearAllTransactions.value = true;
    showAccountMoreActionSheet.value = false;
    accountForMoreActionSheet.value = null;
}

function clearAllTransactions(password: string): void {
    if (!accountToClearTransactions.value) {
        showAlert('An error occurred');
        return;
    }

    clearingData.value = true;
    showLoading(() => clearingData.value);

    rootStore.clearAllUserTransactionsOfAccount({
        accountId: accountToClearTransactions.value.id,
        password: password
    }).then(() => {
        clearingData.value = false;
        currentPasswordForClearData.value = '';
        hideLoading();

        showInputPasswordSheetForClearAllTransactions.value = false;
        showToast('All transactions in this account have been cleared');
    }).catch(error => {
        clearingData.value = false;
        hideLoading();

        if (!error.processed) {
            showToast(error.message || error);
        }
    });
}

function hide(account: Account, hidden: boolean): void {
    showLoading();

    accountsStore.hideAccount({
        account: account,
        hidden: hidden
    }).then(() => {
        hideLoading();
    }).catch(error => {
        hideLoading();

        if (!error.processed) {
            showToast(error.message || error);
        }
    });
}

function remove(account: Account | null, confirm: boolean): void {
    if (!account) {
        showAlert('An error occurred');
        return;
    }

    if (!confirm) {
        accountToDelete.value = account;
        showDeleteActionSheet.value = true;
        return;
    }

    showDeleteActionSheet.value = false;
    accountToDelete.value = null;
    showLoading();

    accountsStore.deleteAccount({
        account: account,
        beforeResolve: (done) => {
            onSwipeoutDeleted(getAccountDomId(account), done);
        }
    }).then(() => {
        hideLoading();
    }).catch(error => {
        hideLoading();

        if (!error.processed) {
            showToast(error.message || error);
        }
    });
}

function setSortable(): void {
    if (sortable.value) {
        return;
    }

    showHidden.value = true;
    sortable.value = true;
    displayOrderModified.value = false;
}

function saveSortResult(): void {
    if (!displayOrderModified.value) {
        showHidden.value = false;
        sortable.value = false;
        return;
    }

    displayOrderSaving.value = true;
    showLoading();

    accountsStore.updateAccountDisplayOrders().then(() => {
        displayOrderSaving.value = false;
        hideLoading();

        showHidden.value = false;
        sortable.value = false;
        displayOrderModified.value = false;
    }).catch(error => {
        displayOrderSaving.value = false;
        hideLoading();

        if (!error.processed) {
            showToast(error.message || error);
        }
    });
}

function cancelSort(): void {
    if (!displayOrderModified.value) {
        showHidden.value = false;
        sortable.value = false;
        return;
    }

    displayOrderSaving.value = true;
    showLoading();

    accountsStore.loadAllAccounts({
        force: false
    }).then(() => {
        displayOrderSaving.value = false;
        hideLoading();

        showHidden.value = false;
        sortable.value = false;
        displayOrderModified.value = false;
    }).catch(error => {
        displayOrderSaving.value = false;
        hideLoading();

        if (!error.processed) {
            showToast(error.message || error);
        }
    });
}

function setAccountsIncludedInTotal(): void {
    props.f7router.navigate('/settings/filter/account?type=accountListTotalAmount');
}

function onSort(event: { el: { id: string }; from: number; to: number }): void {
    if (!event || !event.el || !event.el.id) {
        showToast('Unable to move account');
        return;
    }

    const id = parseAccountIdFromDomId(event.el.id);

    if (!id) {
        showToast('Unable to move account');
        return;
    }

    accountsStore.changeAccountDisplayOrder({
        accountId: id,
        from: event.from - 1, // first item in the list is title, so the index need minus one
        to: event.to - 1,
        updateListOrder: true,
        updateGlobalListOrder: true
    }).then(() => {
        displayOrderModified.value = true;
    }).catch(error => {
        showToast(error.message || error);
    });
}

function onPageAfterIn(): void {
    loadCards();

    if (accountsStore.accountListStateInvalid && !loading.value) {
        reload();
    }

    routeBackOnError(props.f7router, loadingError);
}

init();
</script>

<style>
@media (prefers-reduced-motion: no-preference) {
    :root:not(.ebk-still) .accounts-page:not([data-ebk-entered], [data-ebk-slide]) .account-net-worth {
        animation: ebk-rise 240ms var(--ebk-enter) backwards;
    }
}

.accounts-page .account-today {
    --ebk-step-delay: 30ms;
}

.account-net-worth {
    margin: 8px 16px 12px;
    padding: 14px 16px;
    border-radius: 16px;
    background: var(--f7-list-strong-bg-color);
}

.account-net-worth-label {
    display: flex;
    align-items: center;
    gap: 8px;
    font-size: 13px;
    color: var(--f7-list-item-footer-text-color);
}

.account-net-worth-label i {
    font-size: 18px;
}

.account-net-worth-value {
    font-size: 32px;
    line-height: 38px;
    font-weight: 700;
    white-space: nowrap;
}

.account-net-worth-parts {
    display: flex;
    flex-wrap: wrap;
    gap: 8px 24px;
    margin-top: 6px;
}

.account-list li.list-group-title small:first-child {
    display: flex;
    flex: 1;
    justify-content: space-between;
    gap: 8px;
}

.account-list .account-due-link {
    display: block;
    color: var(--f7-theme-color);
}

.account-list .item-after,
.account-list .nested-list-item-after {
    color: var(--f7-text-color);
}

.account-list .swipe-edit {
    background-color: #27306b;
}

.account-overview-card {
    background-color: var(--f7-color-yellow);
}

.dark .account-overview-card {
    background-color: var(--f7-theme-color);
}

.dark .account-overview-card a {
    color: var(--f7-text-color);
    opacity: 0.6;
}

.net-assets {
    font-size: 1.5em;
}

.account-overview-info > span:not(.text-income):not(.text-expense) {
    opacity: 0.72;
}

.account-overview-info > span {
    margin-inline-end: 4px;
}

.account-overview-info > span:last-child {
    margin-inline-end: 0;
}

.account-list {
    --f7-list-item-footer-font-size: var(--ebk-large-footer-font-size);
}

.account-list .item-footer {
    padding-top: 4px;
}

.account-list-credit-card-amount-link {
    display: flex;
    min-width: 0;
    margin-inline-start: 4px;

    > .link {
        display: flex;
        min-width: 0;
        max-width: 100%;

        > .picker-chevron {
            flex-shrink: 0;
            font-weight: bold;
        }
    }
}

.account-net-worth-long {
    font-size: 26px;
}
</style>
