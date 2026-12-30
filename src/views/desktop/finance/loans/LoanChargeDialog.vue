<template>
    <!-- a message to copy; the app sends nothing -->
    <v-dialog width="520" v-model="opened">
        <v-card class="pa-2">
            <template #title>{{ tt('loan.charge') }}</template>
            <template #subtitle>{{ tt('loan.chargeHint') }}</template>
            <v-card-text>
                <v-textarea auto-grow rows="3" :label="tt('loan.message')" v-model="message" />
            </v-card-text>
            <v-card-actions class="justify-end">
                <!-- the copy helper needs a container inside the dialog, which traps focus -->
                <div ref="actions">
                    <v-btn variant="text" @click="opened = false">{{ tt('Close') }}</v-btn>
                    <v-btn color="primary" variant="flat" :prepend-icon="mdiContentCopy" @click="copy">{{ tt('Copy') }}</v-btn>
                </div>
            </v-card-actions>
        </v-card>
    </v-dialog>
</template>

<script setup lang="ts">
import { useTemplateRef } from 'vue';

import { useLoanUi } from './ui.ts';
import { useLoanCharge } from '@/views/base/finance/loans/loanCharge.ts';

import { copyTextToClipboard } from '@/lib/ui/common.ts';

import { mdiContentCopy } from '@mdi/js';

const ui = useLoanUi();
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
