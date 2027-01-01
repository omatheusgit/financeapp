<template>
    <v-dialog width="520" v-model="opened">
        <v-card class="pa-2 dividend-form">
            <template #title><span class="text-wrap">{{ title }}</span></template>
            <template #subtitle v-if="fixedHolding"><span class="text-wrap">{{ holdingText }}</span></template>
            <v-card-text>
                <v-row>
                    <v-col cols="12" v-if="!fixedHolding">
                        <v-select :label="tt('investments.dividends.holding')" item-title="name" item-value="id" :items="holdingOptions"
                                  :model-value="fields.accountId || null" @update:model-value="set('accountId', $event ?? '')" />
                    </v-col>
                    <v-col cols="12" v-if="kind === 'new'">
                        <v-radio-group inline hide-details :label="tt('investments.dividends.status')"
                                       :model-value="fields.status" @update:model-value="set('status', $event!)">
                            <v-radio value="received" :label="tt('investments.dividends.statusReceived')" />
                            <v-radio value="expected" :label="tt('investments.dividends.statusExpected')" />
                        </v-radio-group>
                    </v-col>
                    <v-col cols="12" sm="6">
                        <v-text-field autofocus inputmode="decimal" placeholder="0,00" persistent-placeholder :suffix="currency"
                                      :label="tt('investments.dividends.amount')"
                                      :model-value="fields.amountText" @update:model-value="set('amountText', $event)" />
                    </v-col>
                    <v-col cols="12" sm="6">
                        <v-text-field type="date" :label="tt('investments.dividends.date')" :max="fields.status === 'received' ? today : undefined"
                                      :model-value="fields.date" @update:model-value="set('date', $event)" />
                    </v-col>
                    <v-col cols="12">
                        <v-select :label="tt(fields.status === 'received' ? 'investments.dividends.to' : 'investments.dividends.toExpected')"
                                  item-title="name" item-value="id" :items="destinations"
                                  :model-value="fields.toAccountId" @update:model-value="set('toAccountId', $event)" />
                    </v-col>
                </v-row>
                <div class="text-medium-emphasis dividend-note">{{ note }}</div>
                <v-alert class="mt-3" type="error" variant="tonal" density="comfortable" v-if="errorText">{{ errorText }}</v-alert>
            </v-card-text>
            <v-card-actions class="justify-end">
                <v-btn variant="text" :disabled="submitting" @click="opened = false">{{ tt('Cancel') }}</v-btn>
                <v-btn data-enter-submit color="primary" variant="flat" :loading="submitting" :disabled="!canSubmit || submitting" @click="submit">{{ tt('Save') }}</v-btn>
            </v-card-actions>
        </v-card>
    </v-dialog>
</template>

<script setup lang="ts">
import { useDividendForm } from '@/views/base/finance/investments/dividends.ts';
import { useDesktopSaveUi } from '../save/ui.ts';

import type { InvestmentResponse } from '@/models/finance_investment.ts';
import { todayDate } from '@/lib/finance/save.ts';

const props = defineProps<{ holdings: InvestmentResponse[] }>();
const emit = defineEmits<{ changed: [] }>();

const ui = useDesktopSaveUi();
const { tt } = ui;

const {
    opened, submitting, kind, fixedHolding, fields, currency, title, holdingText, holdingOptions, destinations,
    errorText, note, canSubmit, set, open, openExpected, submit
} = useDividendForm(ui, () => props.holdings, emit);

const today = todayDate();

defineExpose({ open, openExpected });
</script>
