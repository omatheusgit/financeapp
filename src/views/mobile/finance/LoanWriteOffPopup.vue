<template>
    <f7-popup class="loan-write-off" push swipe-to-close :opened="opened" @popup:closed="opened = false">
        <f7-page v-if="loan">
            <f7-navbar>
                <f7-nav-left><f7-link popup-close :text="tt('Cancel')"></f7-link></f7-nav-left>
                <f7-nav-title :title="tt('loan.writeOffTitle')"></f7-nav-title>
            </f7-navbar>
            <f7-block class="text-color-gray">{{ loan.person || tt('loan.noName') }}</f7-block>
            <f7-block>
                <p :key="index" v-for="(text, index) in texts">{{ text }}</p>
            </f7-block>
            <f7-list strong inset dividers v-if="needsAccount">
                <f7-list-input type="select" :label="tt('loan.lossAccount')" :value="accountId ?? ''" @change="accountId = $event.target.value || null">
                    <option value="">-</option>
                    <option :key="account.id" :value="account.id" v-for="account in accounts">{{ account.name }}</option>
                </f7-list-input>
            </f7-list>
            <f7-block>
                <f7-button role="button" fill round large color="red" :class="{ disabled: !canSubmit }" :text="tt('loan.writeOffConfirm')" @click="submit"></f7-button>
            </f7-block>
        </f7-page>
    </f7-popup>
</template>

<script setup lang="ts">
import { useMobileLoanUi } from './financePageHelpers.ts';
import { useLoanWriteOff } from '@/views/base/finance/loans/loanWriteOff.ts';

const emit = defineEmits<{ changed: [] }>();

const ui = useMobileLoanUi();
const { tt } = ui;
const { opened, loan, accountId, accounts, needsAccount, texts, canSubmit, open, submit } = useLoanWriteOff(ui, emit);

defineExpose({ open });
</script>
