<template>
    <f7-popup class="investment-delete" push swipe-to-close :opened="opened" @popup:closed="opened = false">
        <f7-page>
            <f7-navbar>
                <f7-nav-left><f7-link popup-close :text="tt('Cancel')"></f7-link></f7-nav-left>
                <f7-nav-title :title="tt('Delete')"></f7-nav-title>
            </f7-navbar>
            <template v-if="holding">
                <template v-if="hasMoney">
                    <f7-block>{{ tt('investments.deleteMoney', { name: holding.name, amount: formatCents(holding.value, currency) }) }}</f7-block>
                    <f7-list strong inset dividers>
                        <f7-list-item radio name="investment-delete" :title="tt('investments.deleteKeep', { name: holding.name })"
                                      :checked="!moving" @change="setMoving(false)" />
                        <f7-list-item radio name="investment-delete" :title="tt('investments.deleteMove')" v-if="accountOptions.length"
                                      :checked="moving" @change="setMoving(true)" />
                        <f7-list-input type="select" :label="tt('investments.deleteMoveTo')" v-if="moving"
                                       :value="moveToId" @change="moveToId = $event.target.value">
                            <option value="">-</option>
                            <option :key="account.id" :value="account.id" v-for="account in accountOptions">{{ account.name }}</option>
                        </f7-list-input>
                    </f7-list>
                </template>
                <f7-block v-else>{{ tt('investments.deleteQuestion', { name: holding.name }) }}</f7-block>
                <f7-block class="text-color-gray">{{ tt('investments.deleteHint') }}</f7-block>
                <f7-block>
                    <f7-button role="button" fill round large color="red" :class="{ disabled: !canSubmit || submitting }"
                               :aria-disabled="!canSubmit || submitting" @click="submit">{{ tt('investments.delete') }}</f7-button>
                </f7-block>
            </template>
        </f7-page>
    </f7-popup>
</template>

<script setup lang="ts">
import { useInvestmentRemove } from '@/views/base/finance/investments/remove.ts';
import { useMobileSaveUi } from './financePageHelpers.ts';

const emit = defineEmits<{ changed: [] }>();

const ui = useMobileSaveUi();
const { tt, formatCents } = ui;

const { opened, submitting, holding, moving, moveToId, currency, accountOptions, hasMoney, canSubmit, open, setMoving, submit } = useInvestmentRemove(ui, emit);

defineExpose({ open });
</script>
