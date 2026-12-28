<template>
    <!-- Money put into a goal or taken out of it. A goal without a place asks for one here. -->
    <v-dialog width="640" v-model="opened">
        <v-card class="pa-2">
            <template #title>{{ title }}</template>
            <template #subtitle>{{ goal?.name }}</template>
            <v-card-text>
                <div class="text-medium-emphasis mb-4">{{ tt(withdraw ? 'save.withdrawHint' : 'saveMoneyHint') }}</div>
                <v-row>
                    <v-col cols="12">
                        <amount-input :label="tt('Amount')" :currency="currency" :show-currency="true"
                                      :persistent-placeholder="true" v-model="amount" />
                    </v-col>
                    <template v-if="withdraw">
                        <v-col cols="12">
                            <v-radio-group inline hide-details :label="tt('Withdraw to')" :model-value="destination"
                                           @update:model-value="onDestinationChanged($event as 'account' | 'transaction')">
                                <v-radio value="account" :label="tt('To an account')" />
                                <v-radio value="transaction" :label="tt('To a transaction already posted')" />
                            </v-radio-group>
                        </v-col>
                        <v-col cols="12" v-if="destination === 'account'">
                            <v-select :label="tt('Where is the money?')" item-title="name" item-value="id"
                                      :items="accountsStore.allVisiblePlainAccounts"
                                      :model-value="placeId || null" @update:model-value="placeId = $event ?? ''" />
                        </v-col>
                        <v-col cols="12" v-else>
                            <div class="text-medium-emphasis mb-2">{{ tt('withdrawTransactionHint') }}</div>
                            <v-select :label="tt('Transaction')" item-title="title" item-value="id"
                                      :loading="loadingTransactions" :no-data-text="tt('No transactions')" :items="transactionOptions"
                                      :model-value="transactionId || null" @update:model-value="onTransactionSelected($event ?? '')" />
                        </v-col>
                    </template>
                    <template v-else>
                        <v-col cols="12" sm="6">
                            <v-select :label="tt('save.whereWillItBe')" item-title="name" item-value="id" :disabled="owned" :items="places"
                                      :model-value="placeId || null" @update:model-value="onPlaceChanged($event ?? '')" />
                        </v-col>
                        <v-col cols="12" sm="6">
                            <v-select :label="tt('save.whereNow')" item-title="name" item-value="id" :items="sources"
                                      :model-value="from || null" @update:model-value="from = $event ?? ''" />
                        </v-col>
                        <v-col cols="12" v-if="jarOwner">
                            <v-text-field inputmode="decimal" :label="tt('save.jarOwnerAmount', { name: jarOwner.name })" v-model="ownerText" />
                        </v-col>
                        <v-col cols="12" v-if="placeId === NEW_SAVINGS_ACCOUNT">
                            <jar-fields-form v-model="jarFields" />
                        </v-col>
                        <v-col cols="12" class="text-medium-emphasis" v-if="owned">{{ tt('save.ownedDepositHint') }}</v-col>
                    </template>
                </v-row>
            </v-card-text>
            <v-card-actions class="justify-end">
                <v-btn variant="text" :disabled="submitting" @click="opened = false">{{ tt('Cancel') }}</v-btn>
                <v-btn data-enter-submit color="primary" variant="flat" :loading="submitting" :disabled="!canSubmit || submitting" @click="submit">{{ tt('Save') }}</v-btn>
            </v-card-actions>
        </v-card>
    </v-dialog>
    <missing-money-dialog :missing="missing" @close="missing = null" @saved="reloadAccounts" />
</template>

<script setup lang="ts">
import { computed } from 'vue';

import JarFieldsForm from './JarFields.vue';

import MissingMoneyDialog from './MissingMoneyDialog.vue';
import { useSaveGoalMoney } from '@/views/base/finance/save/goalMoney.ts';
import { NEW_SAVINGS_ACCOUNT } from '@/views/base/finance/savingsNewAccount.ts';
import { useDesktopSaveUi, useCentsModel } from './ui.ts';

import { useAccountsStore } from '@/stores/account.ts';
import type { GoalResponse } from '@/models/finance_goal.ts';
import type { SavingsBoxResponse } from '@/models/finance_savings.ts';

const props = defineProps<{ goals: GoalResponse[], boxes: SavingsBoxResponse[] }>();
const emit = defineEmits<{ changed: [] }>();

const accountsStore = useAccountsStore();
const ui = useDesktopSaveUi();
const { tt } = ui;

const { missing, reloadAccounts, opened, submitting, goal, withdraw, amountText, placeId, from, ownerText, jarFields, destination, transactionId, loadingTransactions, owned, firstPlace, title, placeOptions, sourceAccounts, jarOwner, transactionOptions, canSubmit, onPlaceChanged, onDestinationChanged, onTransactionSelected, submit, open } = useSaveGoalMoney(ui, props, emit);

const amount = useCentsModel(amountText);
const currency = computed<string>(() => goal.value?.currency || ui.defaultCurrency.value);
const places = computed(() => {
    const list = placeOptions.value.map(account => ({ id: account.id, name: account.name }));
    return firstPlace.value ? [...list, { id: NEW_SAVINGS_ACCOUNT, name: tt('save.place.newJar') }] : list;
});
const sources = computed(() => [
    ...(owned.value ? [] : [{ id: 'there', name: tt('save.alreadyThere') }]),
    ...sourceAccounts.value.map(account => ({ id: account.id, name: tt('save.comesFrom', { account: account.name }) }))
]);

defineExpose({ open });
</script>
