<template>
    <f7-popup push swipe-to-close :opened="opened" @popup:closed="opened = false">
        <f7-page>
            <f7-navbar>
                <f7-nav-left><f7-link popup-close :text="tt('Cancel')"></f7-link></f7-nav-left>
                <f7-nav-title :title="editing ? tt('Edit savings box') : tt('New savings box')"></f7-nav-title>
                <f7-nav-right>
                    <f7-link :class="{ disabled: !canSubmit || submitting }" :text="tt('Save')" @click="submit"></f7-link>
                </f7-nav-right>
            </f7-navbar>
            <f7-block class="text-color-gray" v-if="!editing">{{ tt('savingsBoxAccountHint') }}</f7-block>
            <f7-list strong inset dividers>
                <f7-list-input type="select" :label="tt('Account')" :disabled="editing"
                               :value="accountId" @change="accountId = $event.target.value">
                    <option value="">-</option>
                    <option :key="account.id" :value="account.id" v-for="account in accountOptions">{{ account.name }}</option>
                    <option :value="NEW_SAVINGS_ACCOUNT" v-if="!editing">{{ tt('savingsNewAccountOption') }}</option>
                </f7-list-input>
                <f7-list-input type="text" maxlength="64" :label="tt('onboarding.accountName')" v-if="accountId === NEW_SAVINGS_ACCOUNT"
                               :value="newAccountName" @input="newAccountName = $event.target.value" />
            </f7-list>
            <save-jar-fields v-model="fields" />
            <template v-if="!editing">
                <f7-list strong inset dividers>
                    <f7-list-input type="text" inputmode="decimal" :label="tt('Initial balance (money you already had)')" placeholder="0,00"
                                   :error-message="tt('Type a valid amount')" :error-message-force="initialError"
                                   :value="initialText" @input="initialText = $event.target.value" />
                    <f7-list-input type="date" v-if="initialCents > 0" :label="tt('Initial balance date')" :max="todayDate()"
                                   :value="initialDate" @input="initialDate = $event.target.value" />
                </f7-list>
                <f7-block class="text-color-gray">{{ tt('savingsInitialBalanceHint') }}</f7-block>
            </template>
            <f7-block class="text-color-gray">{{ tt('savingsLiquidityHint') }}</f7-block>
            <f7-block v-if="editing">
                <f7-button role="button" large tonal color="red" :text="tt('save.deleteJar')" @click="remove"></f7-button>
            </f7-block>
        </f7-page>
    </f7-popup>
</template>

<script setup lang="ts">
import SaveJarFields from './SaveJarFields.vue';
import { useSaveJarForm } from '@/views/base/finance/save/jarForm.ts';
import { useMobileSaveUi } from './financePageHelpers.ts';
import { todayDate } from '@/lib/finance/save.ts';
import { NEW_SAVINGS_ACCOUNT } from '@/views/base/finance/savingsNewAccount.ts';
import type { SavingsBoxResponse } from '@/models/finance_savings.ts';

const props = defineProps<{ boxes: SavingsBoxResponse[] }>();
const emit = defineEmits<{ changed: [] }>();
const ui = useMobileSaveUi();
const { tt } = ui;
const { opened, submitting, editing, accountId, newAccountName, fields, initialText, initialDate, accountOptions, initialCents, initialError, canSubmit, submit, remove, open } = useSaveJarForm(ui, props, emit);

defineExpose({ open });
</script>
