<template>
    <v-card class="overview-widget overview-widget--list overview-widget--accounts h-100" :class="{ disabled: loading }">
        <template #title>
            <overview-widget-header :title="title || tt('Account Balance List')" :icon="mdiCreditCardOutline" />
        </template>

        <v-card-text class="overview-widget__body overview-widget__list-body">
            <v-list class="py-0" density="compact" v-if="displayAccounts.length">
                <v-list-item class="overview-widget__list-item" :key="account.id" :title="account.name"
                             :to="`/transaction/list?accountIds=${account.id}&dateType=${DateRange.All.type}`"
                             v-for="account in displayAccounts">
                    <template #prepend>
                        <span class="overview-widget__item-icon" :class="`ebk-tone--${getAccountTone()}`">
                            <ItemIcon size="22px" :icon-type="getAccountIconType(account.iconType)" :icon-id="account.icon" :color="account.color" />
                        </span>
                    </template>
                    <div class="text-truncate text-body-small text-medium-emphasis">{{ tt(getAccountGroup(account, companyStore.accountIds, boxIds)) }}</div>
                    <template #append>
                        <span class="overview-widget__list-amount overview-widget__amount" :class="{ 'text-expense': account.isLiability && !showAvailableCreditForCreditCard }">{{ accountBalanceOrAvailableCredit(account, undefined, showAvailableCreditForCreditCard, showAmount, accountIds) }}</span>
                    </template>
                </v-list-item>
            </v-list>
            <div v-if="loading && !displayAccounts.length">
                <v-skeleton-loader class="skeleton-no-margin mx-2 py-3" style="margin-bottom: 1px" type="text" :key="idx" :loading="true" v-for="idx in props.itemCount"></v-skeleton-loader>
            </div>
            <div class="overview-widget__empty" v-else-if="!loading && !displayAccounts.length">
                <v-icon :icon="mdiCreditCardOutline" size="32" />
                <span>{{ tt('No data') }}</span>
            </div>
        </v-card-text>
    </v-card>
</template>

<script setup lang="ts">
import OverviewWidgetHeader from './OverviewWidgetHeader.vue';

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
import { useOverviewItemLimit } from '@/lib/overview_fit.ts';
import { getAccountGroup } from '@/lib/finance/account_group.ts';
import services from '@/lib/services.ts';
import logger from '@/lib/logger.ts';

import {
    mdiCreditCardOutline
} from '@mdi/js';

const props = defineProps<{
    loading: boolean;
    title?: string;
    accountIds: string[];
    itemCount: number;
    sortBy: string;
    alwaysShowAmount: boolean;
    showAvailableCreditForCreditCard: boolean;
    editing?: boolean
}>();

const { tt } = useI18n();

const { accountBalanceOrAvailableCredit } = useAccountListPageBase();

const settingsStore = useSettingsStore();
const accountsStore = useAccountsStore();

const showAmount = computed<boolean>(() => !!props.alwaysShowAmount || settingsStore.appSettings.showAmountInHomePage);
const companyStore = useFinanceCompanyStore();

// accounts used as savings boxes hold money put aside, whatever their category
const boxIds = ref<string[]>([]);

companyStore.loadCompanyAccounts();
services.getAllSavingsBoxes().then(response => {
    boxIds.value = (response.data?.result ?? []).map(box => box.accountId);
}).catch(error => {
    logger.warn('failed to load the savings boxes for the account list', error);
});

const limit = useOverviewItemLimit(() => props.itemCount, 52, 72);
const displayAccounts = computed<Account[]>(() => accountsStore.getSortedAccounts(props.accountIds, props.sortBy, limit.value));
</script>
