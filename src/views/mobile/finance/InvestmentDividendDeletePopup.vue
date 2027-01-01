<template>
    <f7-popup class="dividend-delete" push swipe-to-close :opened="opened" @popup:closed="opened = false">
        <f7-page>
            <f7-navbar>
                <f7-nav-left><f7-link popup-close :text="tt('Cancel')"></f7-link></f7-nav-left>
                <f7-nav-title :title="tt('Delete')"></f7-nav-title>
            </f7-navbar>
            <template v-if="dividend">
                <f7-block>{{ question }}</f7-block>
                <f7-block>{{ consequence }}</f7-block>
                <f7-block>
                    <f7-button role="button" fill round large color="red" :class="{ disabled: submitting }"
                               :aria-disabled="submitting" @click="submit">{{ tt('investments.dividends.deleteTitle') }}</f7-button>
                </f7-block>
            </template>
        </f7-page>
    </f7-popup>
</template>

<script setup lang="ts">
import { useDividendRemove } from '@/views/base/finance/investments/dividends.ts';
import { useMobileSaveUi } from './financePageHelpers.ts';

const emit = defineEmits<{ changed: [] }>();

const ui = useMobileSaveUi();
const { tt } = ui;

const { opened, submitting, dividend, question, consequence, open, submit } = useDividendRemove(ui, emit);

defineExpose({ open });
</script>
