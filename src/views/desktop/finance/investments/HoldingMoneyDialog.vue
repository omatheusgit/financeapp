<template>
    <v-dialog width="520" v-model="opened">
        <v-card class="pa-2" v-if="holding">
            <template #title>{{ tt(kind === 'value' ? 'investments.confirmValue' : `investments.${kind}`) }}</template>
            <template #subtitle>{{ holding.name }} · {{ ui.formatCents(holding.value, currency) }}</template>
            <v-card-text>
                <v-row>
                    <v-col cols="12">
                        <v-text-field autofocus inputmode="decimal" placeholder="0,00" persistent-placeholder :suffix="currency"
                                      :label="tt(label)" v-model="amountText" :error-messages="errors" />
                    </v-col>
                    <template v-if="kind !== 'value'">
                        <v-col cols="12">
                            <v-select :label="tt(kind === 'deposit' ? 'investments.from' : 'investments.to')" item-title="name" item-value="id"
                                      :items="others" v-model="otherAccountId" />
                        </v-col>
                        <v-col cols="12">
                            <v-text-field type="date" :label="tt('investments.moveDate')" :max="today" v-model="date" />
                        </v-col>
                    </template>
                </v-row>
                <template v-if="difference !== null">
                    <div class="d-flex justify-space-between mt-2">
                        <span class="text-medium-emphasis">{{ tt('investments.difference') }}</span>
                        <strong :class="{ 'text-error': difference < 0 }">{{ (difference > 0 ? '+' : '') + ui.formatCents(difference, currency) }}</strong>
                    </div>
                    <div class="text-medium-emphasis">
                        {{ tt(difference === 0 ? 'investments.noChange' : difference > 0 ? 'investments.gain' : 'investments.loss') }}
                    </div>
                </template>
                <div class="text-caption text-medium-emphasis mt-2">{{ tt('investments.notIncome') }}</div>
            </v-card-text>
            <v-card-actions class="justify-end">
                <v-btn variant="text" :disabled="submitting" @click="opened = false">{{ tt('Cancel') }}</v-btn>
                <v-btn data-enter-submit color="primary" variant="flat" :loading="submitting" :disabled="!canSubmit || submitting" @click="submit">{{ tt('Save') }}</v-btn>
            </v-card-actions>
        </v-card>
    </v-dialog>
</template>

<script setup lang="ts">
import { computed } from 'vue';

import { useInvestmentMoney } from '@/views/base/finance/investments/money.ts';
import { useDesktopSaveUi } from '../save/ui.ts';

import { todayDate } from '@/lib/finance/save.ts';

const emit = defineEmits<{ changed: [] }>();

const ui = useDesktopSaveUi();
const { tt } = ui;

const {
    opened, submitting, kind, holding, amountText, otherAccountId, date, currency, accountOptions,
    amountError, source, notEnough, tooMuch, difference, canSubmit, open, submit
} = useInvestmentMoney(ui, emit);

const today = todayDate();
const label = computed<string>(() => ({ deposit: 'investments.depositAmount', redeem: 'investments.redeemAmount', value: 'investments.bankValue' })[kind.value]);
const others = computed(() => [
    ...accountOptions.value.map(account => ({ id: account.id, name: account.name })),
    { id: '0', name: tt(kind.value === 'deposit' ? 'investments.alreadyInvested' : 'investments.toOutside') }
]);
const errors = computed<string[]>(() => {
    if (amountError.value) {
        return [tt('Type a valid amount')];
    }

    if (notEnough.value) {
        return [tt('format.misc.savingsNotEnough', { name: source.value?.name ?? '' })];
    }

    return tooMuch.value ? [tt('investments.tooMuch')] : [];
});

defineExpose({ open });
</script>
