<template>
    <!-- Money put into a goal or taken out of it. A goal without a place asks for one here. -->
    <f7-popup class="save-goal-money" push swipe-to-close :opened="opened" @popup:closed="opened = false">
        <f7-page>
            <f7-navbar>
                <f7-nav-left><f7-link popup-close :text="tt('Cancel')"></f7-link></f7-nav-left>
                <f7-nav-title :title="title"></f7-nav-title>
                <f7-nav-right>
                    <f7-link :class="{ disabled: !canSubmit || submitting }" :text="tt('Save')" @click="submit"></f7-link>
                </f7-nav-right>
            </f7-navbar>
            <f7-block class="text-color-gray">{{ goal?.name }} · {{ tt(withdraw ? 'save.withdrawHint' : 'saveMoneyHint') }}</f7-block>
            <f7-list strong inset dividers>
                <f7-list-input type="text" inputmode="decimal" :label="tt('Amount')"
                               :value="amountText" @input="amountText = $event.target.value" />

                <template v-if="withdraw">
                    <f7-list-input type="select" :label="tt('Withdraw to')"
                                   :value="destination" @change="onDestinationChanged($event.target.value)">
                        <option value="account">{{ tt('To an account') }}</option>
                        <option value="transaction">{{ tt('To a transaction already posted') }}</option>
                    </f7-list-input>
                    <f7-list-input v-if="destination === 'account'" type="select" :label="tt('Where is the money?')"
                                   :value="placeId" @change="placeId = $event.target.value">
                        <option value="">-</option>
                        <option :key="account.id" :value="account.id" v-for="account in accountsStore.allVisiblePlainAccounts">{{ account.name }}</option>
                    </f7-list-input>
                    <f7-list-input v-else type="select" :label="tt('Transaction')"
                                   :value="transactionId" @change="onTransactionSelected($event.target.value)">
                        <option value="">{{ loadingTransactions ? '...' : '-' }}</option>
                        <option :key="option.id" :value="option.id" v-for="option in transactionOptions">{{ option.title }}</option>
                    </f7-list-input>
                </template>

                <template v-else>
                    <f7-list-input type="select" :label="tt('save.whereWillItBe')" :disabled="owned"
                                   :value="placeId" @change="onPlaceChanged($event.target.value)">
                        <option value="">-</option>
                        <option :key="account.id" :value="account.id" v-for="account in placeOptions">{{ account.name }}</option>
                        <option :value="NEW_SAVINGS_ACCOUNT" v-if="firstPlace">{{ tt('save.place.newJar') }}</option>
                    </f7-list-input>
                    <f7-list-input type="select" :label="tt('save.whereNow')"
                                   :value="from" @change="from = $event.target.value">
                        <option value="">-</option>
                        <option value="there" v-if="!owned">{{ tt('save.alreadyThere') }}</option>
                        <option :key="account.id" :value="account.id" v-for="account in sourceAccounts">{{ tt('save.comesFrom', { account: account.name }) }}</option>
                    </f7-list-input>
                    <f7-list-input type="text" inputmode="decimal" v-if="jarOwner" :label="tt('save.jarOwnerAmount', { name: jarOwner.name })"
                                   :value="ownerText" @input="ownerText = $event.target.value" />
                </template>
            </f7-list>
            <save-jar-fields v-model="jarFields" v-if="!withdraw && placeId === NEW_SAVINGS_ACCOUNT" />
            <f7-block class="text-color-gray" v-if="owned && !withdraw">{{ tt('save.ownedDepositHint') }}</f7-block>
            <f7-block class="text-color-gray" v-if="withdraw && destination === 'transaction'">{{ tt('withdrawTransactionHint') }}</f7-block>
        </f7-page>
    </f7-popup>
</template>

<script setup lang="ts">
import SaveJarFields from './SaveJarFields.vue';
import { useMissingMoneyPrompt } from './missingMoneyPrompt.ts';
import { useSaveGoalMoney } from '@/views/base/finance/save/goalMoney.ts';
import { useMobileSaveUi } from './financePageHelpers.ts';
import { NEW_SAVINGS_ACCOUNT } from '@/views/base/finance/savingsNewAccount.ts';
import { useAccountsStore } from '@/stores/account.ts';
import type { GoalResponse } from '@/models/finance_goal.ts';
import type { SavingsBoxResponse } from '@/models/finance_savings.ts';

const props = defineProps<{ goals: GoalResponse[], boxes: SavingsBoxResponse[] }>();
const emit = defineEmits<{ changed: [] }>();
const accountsStore = useAccountsStore();
const ui = useMobileSaveUi();
const { tt } = ui;
const { missing, opened, submitting, goal, withdraw, amountText, placeId, from, ownerText, jarFields, destination, transactionId, loadingTransactions, owned, firstPlace, title, placeOptions, sourceAccounts, jarOwner, transactionOptions, canSubmit, onPlaceChanged, onDestinationChanged, onTransactionSelected, submit, open } = useSaveGoalMoney(ui, props, emit);
useMissingMoneyPrompt(ui, missing, () => opened.value = false);

defineExpose({ open });
</script>
