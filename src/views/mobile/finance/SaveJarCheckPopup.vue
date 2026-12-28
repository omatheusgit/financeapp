<template>
    <f7-popup push swipe-to-close :opened="opened" @popup:closed="opened = false">
        <f7-page>
            <f7-navbar>
                <f7-nav-left><f7-link popup-close :text="tt('Cancel')"></f7-link></f7-nav-left>
                <f7-nav-title :title="checkBox?.name || tt('Update value')"></f7-nav-title>
                <f7-nav-right>
                    <f7-link v-if="!suggestion" :class="{ disabled: !canCompare || submitting }" :text="tt('Compare')" @click="compare"></f7-link>
                    <f7-link v-else :class="{ disabled: !canConfirm || submitting }" :text="tt('Confirm')" @click="confirmCheck"></f7-link>
                </f7-nav-right>
            </f7-navbar>
            <f7-block class="text-color-gray">{{ tt('savingsCheckHint') }}</f7-block>
            <f7-list strong inset dividers>
                <f7-list-input type="text" inputmode="decimal" :label="tt('Value the bank shows')"
                               :value="check.valueText" @input="onValueInput($event.target.value)" />
            </f7-list>

            <template v-if="suggestion">
                <f7-list strong inset dividers>
                    <f7-list-item :title="tt('In the app')" :after="formatCents(suggestion.recordedBalance, checkBox?.currency)" />
                    <f7-list-item v-if="suggestion.expectedValue !== suggestion.recordedBalance" :title="tt('Expected with yield')"
                                  :after="formatCents(suggestion.expectedValue, checkBox?.currency)" />
                    <f7-list-item :title="tt('Difference')" :after="formatSignedCents(suggestion.difference, checkBox?.currency)" />
                </f7-list>
                <f7-list strong inset dividers>
                    <f7-list-input type="select" :label="tt('What was it?')"
                                   :value="check.kind" @change="check.kind = $event.target.value">
                        <option :key="kind" :value="kind" v-for="kind in suggestion.allowed">{{ checkKindLabel(kind) }}</option>
                    </f7-list-input>
                    <f7-list-input type="select" v-if="check.kind === 'deposit' || check.kind === 'withdrawal'"
                                   :label="check.kind === 'deposit' ? tt('Money came from') : tt('Money went to')"
                                   :value="check.otherAccountId" @change="check.otherAccountId = $event.target.value">
                        <option value="">-</option>
                        <option :key="account.id" :value="account.id" v-for="account in otherAccountOptions">{{ account.name }}</option>
                    </f7-list-input>
                </f7-list>
            </template>
        </f7-page>
    </f7-popup>
</template>

<script setup lang="ts">
import { useSaveJarCheck } from '@/views/base/finance/save/jarCheck.ts';
import { useMobileSaveUi } from './financePageHelpers.ts';

const emit = defineEmits<{ changed: [] }>();
const ui = useMobileSaveUi();
const { tt, formatCents } = ui;
const { opened, submitting, checkBox, check, suggestion, otherAccountOptions, canCompare, canConfirm, checkKindLabel, formatSignedCents, onValueInput, compare, confirmCheck, open } = useSaveJarCheck(ui, emit);

defineExpose({ open });
</script>
