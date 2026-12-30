<template>
    <v-dialog width="520" v-model="opened">
        <v-card class="pa-2" v-if="loan">
            <template #title>{{ tt('loan.writeOffTitle') }}</template>
            <template #subtitle>{{ loan.person || tt('loan.noName') }}</template>
            <v-card-text>
                <p class="mb-2" :key="index" v-for="(text, index) in texts">{{ text }}</p>
                <v-select class="mt-4" :label="tt('loan.lossAccount')" item-title="name" item-value="id"
                          :items="accounts" v-model="accountId" v-if="needsAccount" />
            </v-card-text>
            <v-card-actions class="justify-end">
                <v-btn variant="text" :disabled="submitting" @click="opened = false">{{ tt('Cancel') }}</v-btn>
                <v-btn color="error" variant="flat" :loading="submitting" :disabled="!canSubmit"
                       @click="submit">{{ tt('loan.writeOffConfirm') }}</v-btn>
            </v-card-actions>
        </v-card>
    </v-dialog>
</template>

<script setup lang="ts">
import { useLoanUi } from './ui.ts';
import { useLoanWriteOff } from '@/views/base/finance/loans/loanWriteOff.ts';

const emit = defineEmits<{ changed: [] }>();

const ui = useLoanUi();
const { tt } = ui;
const { opened, submitting, loan, accountId, accounts, needsAccount, texts, canSubmit, open, submit } = useLoanWriteOff(ui, emit);

defineExpose({ open });
</script>
