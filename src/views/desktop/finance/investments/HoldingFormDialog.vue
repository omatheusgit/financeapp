<template>
    <v-dialog width="640" v-model="opened" scrollable>
        <v-card class="pa-2 investment-form">
            <template #title>{{ title }}</template>
            <template #subtitle v-if="step === 'fields' && !editing">{{ tt(typeInfo.name) }}</template>
            <template #append v-if="step === 'fields'">
                <ExplainTip no-tour :key="typeInfo.type" :title="tt(typeInfo.name)" :text="tt(typeInfo.tip)" />
            </template>

            <v-card-text v-if="step === 'how'">
                <v-list lines="two">
                    <v-list-item class="investment-choice mb-2" rounded="lg" :title="tt('investments.howAmount')" :subtitle="tt('investments.howAmountHint')" @click="chooseMode('amount')" />
                    <v-list-item class="investment-choice" rounded="lg" :title="tt('investments.howValue')" :subtitle="tt('investments.howValueHint')" @click="chooseMode('value')" />
                </v-list>
            </v-card-text>

            <v-card-text v-else-if="step === 'type'">
                <v-row dense>
                    <v-col cols="12" sm="6" :key="info.type" v-for="info in INVESTMENT_TYPES">
                        <div class="investment-type">
                            <v-card class="h-100 investment-choice" variant="outlined" @click="chooseType(info.type)">
                                <v-card-text class="d-flex ga-3 pe-12">
                                    <span class="investment-dot mt-1" :style="{ background: `#${info.color}` }"></span>
                                    <span>
                                        <strong class="d-block">{{ tt(info.name) }}</strong>
                                        <span class="text-caption text-medium-emphasis">{{ tt(info.hint) }}</span>
                                    </span>
                                </v-card-text>
                            </v-card>
                            <!-- beside the card, not inside it: opening the "i" does not choose the type -->
                            <div class="investment-type__tip"><ExplainTip no-tour :title="tt(info.name)" :text="tt(info.tip)" /></div>
                        </div>
                    </v-col>
                </v-row>
            </v-card-text>

            <v-card-text v-else>
                <div class="text-overline text-medium-emphasis mb-2">{{ tt('investments.youType') }}</div>
                <v-row>
                    <v-col cols="12" v-if="editing">
                        <v-select :label="tt('investments.typeLabel')" :items="typeOptions" :model-value="fields.type" @update:model-value="changeType($event)" />
                    </v-col>
                    <v-col cols="12" sm="6">
                        <v-text-field maxlength="64" :label="tt('investments.name')" :placeholder="tt('investments.namePlaceholder')" v-model="fields.name" />
                    </v-col>
                    <v-col cols="12" sm="6">
                        <v-text-field maxlength="64" :label="tt('investments.institution')" v-model="fields.institution" />
                    </v-col>

                    <template v-if="typeInfo.quantity">
                        <v-col cols="12" sm="6">
                            <v-text-field inputmode="decimal" :label="tt('investments.quantity')" :model-value="fields.quantity" @update:model-value="setQuantity($event)"
                                          :error-messages="quantityError ? [tt('investments.invalidQuantity')] : []" />
                        </v-col>
                        <v-col cols="12" sm="6" v-if="!editing">
                            <v-text-field inputmode="decimal" placeholder="0,00" persistent-placeholder :suffix="currency"
                                          :label="tt(mode === 'amount' ? 'investments.priceOptional' : 'investments.priceTodayOptional')"
                                          :hint="tt('investments.priceFillsHint')" persistent-hint
                                          :model-value="priceText" @update:model-value="setPrice($event)"
                                          :error-messages="priceError ? [tt('Type a valid amount')] : []" />
                        </v-col>
                    </template>

                    <template v-if="!editing && mode === 'amount'">
                        <v-col cols="12" sm="6">
                            <v-text-field inputmode="decimal" placeholder="0,00" persistent-placeholder :label="tt('investments.amount')" :suffix="currency"
                                          :model-value="opening.amountText" @update:model-value="setTotal($event)" :error-messages="amountError ? [tt('Type a valid amount')] : []" />
                        </v-col>
                        <v-col cols="12" sm="6">
                            <v-text-field type="date" :label="tt('investments.date')" :max="today" v-model="opening.date" />
                        </v-col>
                        <v-col cols="12" sm="6">
                            <v-select :label="tt('investments.from')" item-title="name" item-value="id" :items="sources" v-model="opening.fromAccountId" />
                        </v-col>
                    </template>
                    <v-col cols="12" sm="6" v-if="!editing">
                        <v-text-field inputmode="decimal" placeholder="0,00" persistent-placeholder :suffix="currency"
                                      :label="tt(mode === 'amount' ? 'investments.valueTodayOptional' : 'investments.valueToday')"
                                      :model-value="opening.valueText" @update:model-value="mode === 'value' ? setTotal($event) : (opening.valueText = $event)" :error-messages="valueError ? [tt('Type a valid amount')] : []" />
                    </v-col>
                    <v-col cols="12" class="pt-0" v-if="notEnough">
                        <div class="text-error">{{ tt('format.misc.savingsNotEnough', { name: source?.name ?? '' }) }}</div>
                    </v-col>

                    <template v-if="typeInfo.indexers.length">
                        <v-col cols="12" sm="6">
                            <v-select :label="tt('investments.indexerLabel')" :items="indexerOptions" v-model="fields.indexer" />
                        </v-col>
                        <v-col cols="12" sm="6" v-if="fields.indexer !== 'none'">
                            <v-text-field inputmode="decimal" :label="tt('investments.rateLabel')" v-model="fields.rate"
                                          :error-messages="rateError ? [tt('investments.invalidRate')] : []" />
                        </v-col>
                    </template>
                    <v-col cols="12" sm="6" v-if="typeInfo.maturity">
                        <v-text-field type="date" :label="tt('investments.maturity')" v-model="fields.maturityDate" />
                    </v-col>
                    <v-col cols="12" sm="6" v-if="typeInfo.liquidity">
                        <v-select :label="tt('investments.liquidityLabel')" :items="liquidityOptions" v-model="fields.liquidity" />
                    </v-col>
                </v-row>

                <v-sheet class="investment-computed mt-2">
                    <div class="text-overline text-primary">{{ tt('investments.appFills') }}</div>
                    <div class="d-flex justify-space-between ga-3">
                        <span class="text-medium-emphasis">{{ tt('investments.withdrawTitle') }}</span>
                        <strong class="text-end">{{ tt(available ? 'investments.available' : 'investments.locked') }}</strong>
                    </div>
                    <div class="d-flex justify-space-between ga-3" v-if="!editing && mode === 'amount'">
                        <span class="text-medium-emphasis">{{ tt(result === null ? 'investments.valueToday' : 'investments.result') }}</span>
                        <strong class="text-end" :class="{ 'text-error': (result ?? 0) < 0 }">{{ result === null ? tt('investments.sameAsApplied') : (result > 0 ? '+' : '') + ui.formatCents(result, currency) }}</strong>
                    </div>
                    <div class="d-flex justify-space-between ga-3" v-if="!editing && mode === 'value'">
                        <span class="text-medium-emphasis">{{ tt('investments.invested') }}</span>
                        <strong class="text-end">{{ tt('investments.countsFromToday') }}</strong>
                    </div>
                    <div class="d-flex justify-space-between ga-3" v-if="quotaPrice !== null">
                        <span class="text-medium-emphasis">{{ tt('investments.quotaPrice') }}</span>
                        <strong class="text-end">{{ ui.formatCents(quotaPrice, currency) }}</strong>
                    </div>
                </v-sheet>
            </v-card-text>

            <v-card-actions>
                <v-btn variant="text" :disabled="submitting" @click="back" v-if="!editing && step !== 'how'">{{ tt('Back') }}</v-btn>
                <v-spacer />
                <v-btn variant="text" :disabled="submitting" @click="opened = false">{{ tt('Cancel') }}</v-btn>
                <v-btn data-enter-submit color="primary" variant="flat" :loading="submitting" :disabled="!canSubmit || submitting"
                       @click="submit" v-if="step === 'fields'">{{ tt('Save') }}</v-btn>
            </v-card-actions>
        </v-card>
    </v-dialog>
</template>

<script setup lang="ts">
import ExplainTip from '@/components/desktop/ExplainTip.vue';

import { useInvestmentForm } from '@/views/base/finance/investments/form.ts';
import { useDesktopSaveUi } from '../save/ui.ts';

import { INVESTMENT_TYPES } from '@/lib/finance/investments.ts';
import { todayDate } from '@/lib/finance/save.ts';

const emit = defineEmits<{ changed: [] }>();

const ui = useDesktopSaveUi();
const { tt } = ui;

const {
    title, sources, typeOptions, indexerOptions, liquidityOptions,
    opened, submitting, step, mode, editing, fields, opening, currency, typeInfo, source,
    amountError, valueError, quantityError, rateError, notEnough, canSubmit, available, result, quotaPrice,
    priceText, priceError,
    open, chooseMode, chooseType, changeType, setQuantity, setPrice, setTotal, back, submit
} = useInvestmentForm(ui, emit);

const today = todayDate();

defineExpose({ open });
</script>

<style>
.investment-type {
    position: relative;
    height: 100%;
}

.investment-type__tip {
    position: absolute;
    top: 14px;
    right: 14px;
}

.investment-choice {
    border: 1px solid rgba(var(--ebk-border), 0.14);
}

.investment-computed.v-sheet {
    padding: 8px 14px 12px;
    border-radius: 16px;
    background: rgba(var(--v-theme-primary), 0.08);
}
</style>
