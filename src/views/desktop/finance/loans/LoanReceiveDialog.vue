<template>
    <v-dialog width="560" v-model="opened">
        <v-card class="pa-2" v-if="loan">
            <template #title>{{ tt('loan.receive') }}</template>
            <template #subtitle>{{ loan.person || tt('loan.noName') }}</template>
            <v-card-text>
                <v-chip-group mandatory selected-class="text-primary" v-model="mode">
                    <v-chip filter :value="option.value" :key="option.value" v-for="option in modes">{{ option.title }}</v-chip>
                </v-chip-group>
                <div class="mt-2" v-if="mode === 'installment'">
                    <div class="text-medium-emphasis">{{ tt('loan.paidUpTo') }}</div>
                    <v-chip-group mandatory selected-class="text-primary" column v-model="upTo">
                        <v-chip filter :value="item.number" :key="item.number" v-for="item in unpaid">{{ item.number }}</v-chip>
                    </v-chip-group>
                </div>
                <amount-input class="mt-3" :label="tt('Amount')" :currency="ui.defaultCurrency.value" :show-currency="true"
                              :persistent-placeholder="true" v-model="other" v-if="mode === 'other'" />
                <div class="save-value my-2" v-else>{{ formatCents(amount) }}</div>
                <div class="mb-4" :class="tooMuch ? 'text-error' : 'text-medium-emphasis'">{{ afterText }}</div>
                <v-row>
                    <v-col cols="12" sm="7">
                        <v-select :label="tt('loan.intoAccount')" item-title="name" item-value="id"
                                  :no-data-text="tt('No accounts available')" :items="accounts" v-model="accountId" />
                    </v-col>
                    <v-col cols="12" sm="5">
                        <v-text-field type="date" :label="tt('Date')" v-model="date" />
                    </v-col>
                </v-row>
            </v-card-text>
            <v-card-actions class="justify-end">
                <v-btn variant="text" :disabled="submitting" @click="opened = false">{{ tt('Cancel') }}</v-btn>
                <v-btn data-enter-submit color="primary" variant="flat" :loading="submitting" :disabled="!canSubmit" @click="submit">{{ tt('Save') }}</v-btn>
            </v-card-actions>
        </v-card>
    </v-dialog>
</template>

<script setup lang="ts">
import { useLoanUi } from './ui.ts';
import { useCentsModel } from '../save/ui.ts';
import { useLoanReceive } from '@/views/base/finance/loans/loanReceive.ts';

const emit = defineEmits<{ changed: [] }>();

const ui = useLoanUi();
const { tt, formatCents } = ui;
const { opened, submitting, loan, mode, modes, upTo, otherText, accountId, date, accounts, unpaid, amount, tooMuch, afterText, canSubmit, open, submit } = useLoanReceive(ui, emit);
const other = useCentsModel(otherText);

defineExpose({ open });
</script>
