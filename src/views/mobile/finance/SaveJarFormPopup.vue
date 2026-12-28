<template>
    <f7-popup push swipe-to-close :opened="opened" @popup:closed="opened = false">
        <f7-page>
            <f7-navbar>
                <f7-nav-left><f7-link popup-close :text="tt('Cancel')"></f7-link></f7-nav-left>
                <f7-nav-title :title="editing ? tt('Edit savings box') : tt('New savings box')"></f7-nav-title>
                <f7-nav-right>
                    <f7-link :class="{ disabled: !canSubmit || submitting }" :text="tt('Save')" @click="submit" v-if="!removing"></f7-link>
                </f7-nav-right>
            </f7-navbar>
            <template v-if="removing">
                <f7-block v-if="parent">{{ tt('format.misc.savingsDeleteReturns', { amount: formatCents(boxBalance, currency), name: parent.name }) }}</f7-block>
                <template v-else>
                    <f7-block>{{ tt('format.misc.savingsDeleteMoney', { name: accountName, amount: formatCents(boxBalance, currency) }) }}</f7-block>
                    <f7-list strong inset dividers>
                        <f7-list-item radio name="savings-delete" :title="tt('format.misc.savingsDeleteKeep', { name: accountName })"
                                      :checked="!moving" @change="setMoving(false)" />
                        <f7-list-item radio name="savings-delete" :title="tt('save.deleteMove')" v-if="moveOptions.length"
                                      :checked="moving" @change="setMoving(true)" />
                        <f7-list-input type="select" :label="tt('save.deleteMoveTo')" v-if="moving"
                                       :value="moveToId" @change="moveToId = $event.target.value">
                            <option value="">-</option>
                            <option :key="account.id" :value="account.id" v-for="account in moveOptions">{{ account.name }}</option>
                        </f7-list-input>
                    </f7-list>
                </template>
                <f7-block class="text-color-gray" v-if="boxYield">{{ tt('format.misc.savingsDeleteYield', { amount: formatCents(boxYield, currency) }) }}</f7-block>
                <f7-block>
                    <f7-button role="button" large fill color="red" :class="{ disabled: submitting || (moving && !moveToId) }"
                               :text="tt(parent ? 'save.deleteReturn' : 'save.deleteJar')" @click="confirmRemove"></f7-button>
                    <f7-button role="button" large :text="tt('Cancel')" @click="removing = false"></f7-button>
                </f7-block>
            </template>
            <template v-else>
                <f7-list strong inset dividers v-if="editing || accountOptions.length">
                    <f7-list-input type="select" :label="tt('Account')" disabled :value="accountId" v-if="editing">
                        <option :key="account.id" :value="account.id" v-for="account in accountOptions">{{ account.name }}</option>
                    </f7-list-input>
                    <f7-list-input type="select" :label="tt('save.jarAccount')" :value="accountId" @change="accountId = $event.target.value" v-else>
                        <option :value="NEW_SAVINGS_ACCOUNT">{{ tt('save.newBoxAccount') }}</option>
                        <option :key="account.id" :value="account.id" v-for="account in accountOptions">{{ account.name }}</option>
                    </f7-list-input>
                </f7-list>
                <template v-if="creating">
                    <f7-list strong inset dividers>
                        <f7-list-input type="text" maxlength="64" :label="tt('save.jarName')"
                                       :value="name" @input="name = $event.target.value" />
                        <f7-list-input type="text" inputmode="decimal" :label="tt('save.howMuch')" placeholder="0,00"
                                       :error-message="tt('Type a valid amount')" :error-message-force="amountError"
                                       :value="amountText" @input="amountText = $event.target.value" />
                        <f7-list-input type="select" :label="tt('save.from')" :value="fromId" @change="fromId = $event.target.value">
                            <option value="">-</option>
                            <option :key="account.id" :value="account.id" v-for="account in sourceOptions">{{ account.name }}</option>
                            <option :value="MONEY_OUTSIDE_APP">{{ tt('save.alreadyKept') }}</option>
                        </f7-list-input>
                        <f7-list-input type="date" v-if="fromId === MONEY_OUTSIDE_APP && amountCents > 0" :label="tt('Initial balance date')"
                                       :max="todayDate()" :value="initialDate" @input="initialDate = $event.target.value" />
                    </f7-list>
                    <f7-block class="finance-text-warning" v-if="notEnough">{{ tt('format.misc.savingsNotEnough', { name: source?.name ?? '' }) }}
                        <f7-link href="#" @click="solveNotEnough">{{ tt('save.missing.solve') }}</f7-link>
                    </f7-block>
                    <f7-block class="text-color-gray" v-else-if="source && amountCents > 0">
                        {{ tt('format.misc.savingsMovePreview', { amount: formatCents(amountCents, currency), name: source.name, rest: formatCents(sourceBalance - amountCents, currency) }) }}
                    </f7-block>
                </template>
                <save-jar-fields v-model="fields" />
                <f7-block v-if="editing">
                    <f7-button role="button" large tonal color="red" :text="tt('save.deleteJar')" @click="remove"></f7-button>
                </f7-block>
            </template>
        </f7-page>
    </f7-popup>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue';

import SaveJarFields from './SaveJarFields.vue';
import { useMissingMoneyPrompt } from './missingMoneyPrompt.ts';
import { useSaveJarForm, MONEY_OUTSIDE_APP } from '@/views/base/finance/save/jarForm.ts';
import { useMobileSaveUi } from './financePageHelpers.ts';
import { useAccountsStore } from '@/stores/account.ts';
import { todayDate } from '@/lib/finance/save.ts';
import { NEW_SAVINGS_ACCOUNT } from '@/views/base/finance/savingsNewAccount.ts';
import type { SavingsBoxResponse } from '@/models/finance_savings.ts';

const props = defineProps<{ boxes: SavingsBoxResponse[] }>();
const emit = defineEmits<{ changed: [] }>();
const ui = useMobileSaveUi();
const { tt, formatCents } = ui;
const {
    opened, submitting, editing, accountId, name, fields, fromId, amountText, initialDate,
    accountOptions, sourceOptions, creating, source, amountCents, sourceBalance, notEnough, amountError, canSubmit, missing, solveNotEnough,
    removing, moveToId, moveOptions, parent, boxBalance, boxYield, submit, remove, confirmRemove, open
} = useSaveJarForm(ui, props, emit);

const accountsStore = useAccountsStore();
const moving = ref<boolean>(false);
const accountName = computed<string>(() => ui.getAccountName(accountId.value));
const currency = computed<string>(() => accountsStore.allAccountsMap[accountId.value]?.currency || ui.defaultCurrency.value);

watch(removing, () => moving.value = !!parent.value);

function setMoving(value: boolean): void {
    moving.value = value;
    moveToId.value = '';
}
useMissingMoneyPrompt(ui, missing, () => opened.value = false);

defineExpose({ open });
</script>
