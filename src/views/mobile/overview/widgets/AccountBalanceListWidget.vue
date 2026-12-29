<template>
    <overview-block :title="title || tt('Account Balance List')" href="/account/list" :link-text="tt('See all')"
                    :loading="loading && !displayAccounts.length">
        <a class="home-row home-account-row" :href="`/transaction/list?accountIds=${account.id}&dateType=${DateRange.All.type}`"
           :key="account.id" v-for="account in displayAccounts">
            <span class="ebk-tone-badge" :class="`ebk-tone--${getAccountTone()}`">
                <ItemIcon :icon-type="getAccountIconType(account.iconType)" :icon-id="account.icon" :color="account.color" />
            </span>
            <div class="home-row-main">
                <div class="home-row-name">{{ account.name }}</div>
                <div class="home-row-note">{{ tt(getAccountGroup(account, companyStore.accountIds, boxIds)) }}</div>
            </div>
            <span class="home-row-amount" :class="{ 'text-expense': account.isLiability && !showAvailableCreditForCreditCard }">
                {{ accountBalanceOrAvailableCredit(account, undefined, showAvailableCreditForCreditCard, showAmount, accountIds) || '' }}
            </span>
        </a>
        <div class="home-empty" v-if="!loading && !displayAccounts.length">{{ tt('No data') }}</div>
    </overview-block>
</template>

<script setup lang="ts">
import OverviewBlock from './OverviewBlock.vue';

import { ref, computed } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import { useAccountListPageBase } from '@/views/base/accounts/AccountListPageBase.ts';

import { useSettingsStore } from '@/stores/setting.ts';
import { useAccountsStore } from '@/stores/account.ts';
import { useFinanceCompanyStore } from '@/stores/financeCompany.ts';

import { DateRange } from '@/core/datetime.ts';
import type { Account } from '@/models/account.ts';

import { getAccountIconType } from '@/lib/icon.ts';
import { getAccountTone } from '@/lib/tone.ts';
import { getAccountGroup } from '@/lib/finance/account_group.ts';
import services from '@/lib/services.ts';
import logger from '@/lib/logger.ts';

const props = defineProps<{
    loading: boolean;
    title?: string;
    accountIds: string[];
    itemCount: number;
    sortBy: string;
    alwaysShowAmount: boolean;
    showAvailableCreditForCreditCard: boolean;
}>();

const { tt } = useI18n();

const { accountBalanceOrAvailableCredit } = useAccountListPageBase();

const settingsStore = useSettingsStore();
const accountsStore = useAccountsStore();
const companyStore = useFinanceCompanyStore();

// accounts used as savings boxes hold money put aside, whatever their category
const boxIds = ref<string[]>([]);
companyStore.loadCompanyAccounts();
services.getAllSavingsBoxes().then(response => {
    boxIds.value = (response.data?.result ?? []).map(box => box.accountId);
}).catch(error => {
    logger.warn('failed to load the savings boxes for the account list', error);
});

const GROUP_ORDER = ['For spending', 'Voucher', 'Put aside', 'Company', 'Card'];

function groupRank(account: Account): number {
    const rank = GROUP_ORDER.indexOf(getAccountGroup(account, companyStore.accountIds, boxIds.value));
    return rank < 0 ? GROUP_ORDER.length : rank;
}

const showAmount = computed<boolean>(() => !!props.alwaysShowAmount || settingsStore.appSettings.showAmountInHomePage);

// Money to spend first, then what is put aside, the company and the cards; the chosen order within a group.
const displayAccounts = computed<Account[]>(() => accountsStore.getSortedAccounts(props.accountIds, props.sortBy, 1000)
    .slice()
    .sort((a, b) => groupRank(a) - groupRank(b))
    .slice(0, props.itemCount || 3));
</script>
