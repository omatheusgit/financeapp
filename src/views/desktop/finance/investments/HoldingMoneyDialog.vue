<template>
    <v-dialog width="520" v-model="opened">
        <v-card class="pa-2" v-if="holding">
            <template #title>{{ title }}</template>
            <template #subtitle>{{ holding.name }} · {{ ui.formatCents(holding.value, currency) }}</template>
            <v-card-text>
                <v-alert class="mb-4" type="info" variant="tonal" density="comfortable" v-if="unknownQuantity">
                    {{ tt('investments.unknownQuantity') }}
                </v-alert>
                <v-row>
                    <template v-if="trade">
                        <v-col cols="12" sm="6">
                            <v-text-field autofocus inputmode="decimal" :label="tt(kind === 'deposit' ? 'investments.quantityBought' : 'investments.quantitySold')"
                                          :hint="kind === 'redeem' ? tt('investments.youHave', { quantity: heldText }) : ''" persistent-hint
                                          v-model="quantityText" :error-messages="quantityErrorText ? [quantityErrorText] : []" />
                        </v-col>
                        <v-col cols="12" sm="6">
                            <v-text-field inputmode="decimal" placeholder="0,00" persistent-placeholder :suffix="currency"
                                          :label="tt('investments.pricePerQuota')" v-model="priceText" :error-messages="priceErrorText ? [priceErrorText] : []" />
                        </v-col>
                        <v-col cols="12" v-if="kind === 'deposit'">
                            <v-text-field inputmode="decimal" placeholder="0,00" persistent-placeholder :suffix="currency"
                                          :label="tt('investments.fees')" v-model="feesText" :error-messages="feesErrorText ? [feesErrorText] : []" />
                        </v-col>
                        <v-col cols="12">
                            <v-sheet class="investment-computed investment-trade-total">
                                <div class="d-flex justify-space-between align-baseline ga-3">
                                    <span class="text-medium-emphasis">{{ tt(kind === 'deposit' ? 'investments.totalPaid' : 'investments.totalReceived') }}</span>
                                    <strong class="investment-figure">{{ total === null ? '-' : ui.formatCents(total, currency) }}</strong>
                                </div>
                                <div class="text-caption text-error" v-if="errorText">{{ errorText }}</div>
                            </v-sheet>
                        </v-col>
                    </template>
                    <template v-else>
                        <v-col cols="12" v-if="byPrice">
                            <v-text-field autofocus inputmode="decimal" placeholder="0,00" persistent-placeholder :suffix="currency"
                                          :label="tt('investments.priceToday')" :hint="tt('investments.priceTodayHint', { quantity: heldText })" persistent-hint
                                          :model-value="priceText" @update:model-value="setPrice($event)"
                                          :error-messages="priceErrorText ? [priceErrorText] : []" />
                        </v-col>
                        <v-col cols="12">
                            <v-text-field :autofocus="!byPrice" inputmode="decimal" placeholder="0,00" persistent-placeholder :suffix="currency"
                                          :label="amountLabel" :model-value="amountText" @update:model-value="setAmount($event)"
                                          :error-messages="errorText ? [errorText] : []" />
                        </v-col>
                    </template>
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
                <div class="text-medium-emphasis mt-2" v-if="trade">{{ tt('investments.priceSetsValue') }}</div>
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
import { useInvestmentMoney } from '@/views/base/finance/investments/money.ts';
import { useDesktopSaveUi } from '../save/ui.ts';

import { todayDate } from '@/lib/finance/save.ts';

const emit = defineEmits<{ changed: [] }>();

const ui = useDesktopSaveUi();
const { tt } = ui;

const {
    title, amountLabel, others, errorText,
    opened, submitting, kind, holding, amountText, otherAccountId, date, currency,
    difference, canSubmit,
    unknownQuantity, trade, byPrice, heldText, quantityText, priceText, feesText,
    quantityErrorText, priceErrorText, feesErrorText, total,
    open, setPrice, setAmount, submit
} = useInvestmentMoney(ui, emit, { quotas: true });

const today = todayDate();

defineExpose({ open });
</script>

<style>
.investment-trade-total.v-sheet {
    padding-top: 12px;
}
</style>
