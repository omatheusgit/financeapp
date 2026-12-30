<template>
    <!-- a message to copy; the app sends nothing -->
    <f7-popup class="loan-charge" push swipe-to-close :opened="opened" @popup:closed="opened = false">
        <f7-page>
            <f7-navbar>
                <f7-nav-left><f7-link popup-close :text="tt('Close')"></f7-link></f7-nav-left>
                <f7-nav-title :title="tt('loan.charge')"></f7-nav-title>
            </f7-navbar>
            <f7-block class="text-color-gray">{{ tt('loan.chargeHint') }}</f7-block>
            <f7-list strong inset dividers>
                <f7-list-input type="textarea" resizable :label="tt('loan.message')" :value="message" @input="message = $event.target.value" />
            </f7-list>
            <f7-block>
                <!-- the copy helper needs a container inside the popup, which keeps the focus -->
                <div ref="actions">
                    <f7-button role="button" fill round large icon-f7="doc_on_doc" :text="tt('Copy')" @click="copy"></f7-button>
                </div>
            </f7-block>
        </f7-page>
    </f7-popup>
</template>

<script setup lang="ts">
import { useTemplateRef } from 'vue';

import { useMobileLoanUi } from './financePageHelpers.ts';
import { useLoanCharge } from '@/views/base/finance/loans/loanCharge.ts';

import { copyTextToClipboard } from '@/lib/ui/common.ts';

const ui = useMobileLoanUi();
const { tt } = ui;
const { opened, message, open } = useLoanCharge(ui);
const actions = useTemplateRef<HTMLElement>('actions');

function copy(): void {
    copyTextToClipboard(message.value, actions.value);
    ui.showToast('loan.copied');
    opened.value = false;
}

defineExpose({ open });
</script>
