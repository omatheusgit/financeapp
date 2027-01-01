<template>
    <f7-popup class="investment-form" push swipe-to-close :opened="opened" @popup:closed="opened = false">
        <f7-page>
            <!-- drawn again per step: the title is only placed clear of the buttons when the bar is made -->
            <f7-navbar :key="step">
                <f7-nav-left><f7-link popup-close :text="tt('Cancel')"></f7-link></f7-nav-left>
                <f7-nav-title :title="editing ? tt('Edit') : tt('Add')"></f7-nav-title>
                <f7-nav-right v-if="step === 'fields'">
                    <f7-link :class="{ disabled: !canSubmit || submitting }" :text="tt('Save')" @click="submit"></f7-link>
                </f7-nav-right>
            </f7-navbar>

            <template v-if="step === 'how'">
                <f7-block-title>{{ title }}</f7-block-title>
                <f7-list strong inset dividers>
                    <f7-list-item link="#" :title="tt('investments.howAmount')" :footer="tt('investments.howAmountHint')" @click="chooseMode('amount')" />
                    <f7-list-item link="#" :title="tt('investments.howValue')" :footer="tt('investments.howValueHint')" @click="chooseMode('value')" />
                </f7-list>
            </template>

            <template v-else-if="step === 'type'">
                <f7-block-title>{{ title }}</f7-block-title>
                <f7-list strong inset dividers>
                    <f7-list-item link="#" :key="info.type" :title="tt(info.name)" :footer="tt(info.hint)" @click="chooseType(info.type)" v-for="info in INVESTMENT_TYPES">
                        <template #media><span class="investment-dot" :style="{ background: `#${info.color}` }"></span></template>
                        <template #after><explain-tip no-tour :title="tt(info.name)" :text="tt(info.tip)" /></template>
                    </f7-list-item>
                </f7-list>
            </template>

            <template v-else>
                <f7-block-title class="investment-heading">
                    <span>{{ editing ? tt('investments.youType') : `${tt(typeInfo.name)} · ${tt('investments.youType')}` }}</span>
                    <explain-tip no-tour :key="typeInfo.type" :title="tt(typeInfo.name)" :text="tt(typeInfo.tip)" />
                </f7-block-title>
                <f7-list strong inset dividers>
                    <f7-list-input type="select" :label="tt('investments.typeLabel')" v-if="editing"
                                   :value="fields.type" @change="changeType($event.target.value)">
                        <option :key="option.value" :value="option.value" v-for="option in typeOptions">{{ option.title }}</option>
                    </f7-list-input>
                    <f7-list-input type="text" maxlength="64" :label="tt('investments.name')" :placeholder="tt('investments.namePlaceholder')"
                                   :value="fields.name" @input="fields.name = $event.target.value" />
                    <f7-list-input type="text" maxlength="64" :label="tt('investments.institution')"
                                   :value="fields.institution" @input="fields.institution = $event.target.value" />

                    <template v-if="typeInfo.quantity">
                        <f7-list-input type="text" inputmode="decimal" :label="tt('investments.quantity')"
                                       :error-message="tt('investments.invalidQuantity')" :error-message-force="quantityError"
                                       :value="fields.quantity" @input="setQuantity($event.target.value)" />
                        <f7-list-input type="text" inputmode="decimal" placeholder="0,00" v-if="!editing"
                                       :label="tt(mode === 'amount' ? 'investments.priceOptional' : 'investments.priceTodayOptional')"
                                       :info="tt('investments.priceFillsHint')"
                                       :error-message="tt('Type a valid amount')" :error-message-force="priceError"
                                       :value="priceText" @input="setPrice($event.target.value)" />
                    </template>

                    <template v-if="!editing && mode === 'amount'">
                        <f7-list-input type="text" inputmode="decimal" placeholder="0,00" :label="tt('investments.amount')"
                                       :error-message="tt('Type a valid amount')" :error-message-force="amountError"
                                       :value="opening.amountText" @input="setTotal($event.target.value)" />
                        <f7-list-input type="date" :label="tt('investments.date')" :max="today"
                                       :value="opening.date" @input="opening.date = $event.target.value" />
                        <f7-list-input type="select" :label="tt('investments.from')"
                                       :error-message="tt('format.misc.savingsNotEnough', { name: source?.name ?? '' })" :error-message-force="notEnough"
                                       :value="opening.fromAccountId" @change="opening.fromAccountId = $event.target.value">
                            <option :key="account.id" :value="account.id" v-for="account in sources">{{ account.name }}</option>
                        </f7-list-input>
                    </template>
                    <f7-list-input type="text" inputmode="decimal" placeholder="0,00" v-if="!editing"
                                   :label="tt(mode === 'amount' ? 'investments.valueTodayOptional' : 'investments.valueToday')"
                                   :error-message="tt('Type a valid amount')" :error-message-force="valueError"
                                   :value="opening.valueText"
                                   @input="mode === 'value' ? setTotal($event.target.value) : (opening.valueText = $event.target.value)" />

                    <template v-if="typeInfo.indexers.length">
                        <f7-list-input type="select" :label="tt('investments.indexerLabel')"
                                       :value="fields.indexer" @change="fields.indexer = $event.target.value">
                            <option :key="option.value" :value="option.value" v-for="option in indexerOptions">{{ option.title }}</option>
                        </f7-list-input>
                        <f7-list-input type="text" inputmode="decimal" :label="tt('investments.rateLabel')" v-if="fields.indexer !== 'none'"
                                       :error-message="tt('investments.invalidRate')" :error-message-force="rateError"
                                       :value="fields.rate" @input="fields.rate = $event.target.value" />
                    </template>
                    <f7-list-input type="date" :label="tt('investments.maturity')" v-if="typeInfo.maturity"
                                   :value="fields.maturityDate" @input="fields.maturityDate = $event.target.value" />
                    <f7-list-input type="select" :label="tt('investments.liquidityLabel')" v-if="typeInfo.liquidity"
                                   :value="fields.liquidity" @change="fields.liquidity = $event.target.value">
                        <option :key="option.value" :value="option.value" v-for="option in liquidityOptions">{{ option.title }}</option>
                    </f7-list-input>
                </f7-list>

                <f7-block-title>{{ tt('investments.appFills') }}</f7-block-title>
                <f7-list strong inset dividers class="investment-computed">
                    <f7-list-item :title="tt('investments.withdrawTitle')" :after="tt(available ? 'investments.available' : 'investments.locked')" />
                    <f7-list-item :title="tt(result === null ? 'investments.valueToday' : 'investments.result')" v-if="!editing && mode === 'amount'"
                                  :footer="result === null ? tt('investments.sameAsApplied') : ''">
                        <template #after v-if="result !== null"><span :class="{ 'finance-text-over': result < 0 }">{{ (result > 0 ? '+' : '') + formatCents(result, currency) }}</span></template>
                    </f7-list-item>
                    <f7-list-item :title="tt('investments.invested')" :footer="tt('investments.countsFromToday')" v-if="!editing && mode === 'value'" />
                    <f7-list-item :title="tt('investments.quotaPrice')" :after="formatCents(quotaPrice, currency)" v-if="quotaPrice !== null" />
                </f7-list>
            </template>

            <f7-block v-if="!editing && step !== 'how'">
                <f7-button role="button" tonal round large :class="{ disabled: submitting }" @click="back">{{ tt('Back') }}</f7-button>
            </f7-block>
        </f7-page>
    </f7-popup>
</template>

<script setup lang="ts">
import ExplainTip from '@/components/mobile/ExplainTip.vue';

import { useInvestmentForm } from '@/views/base/finance/investments/form.ts';
import { useMobileSaveUi } from './financePageHelpers.ts';

import { INVESTMENT_TYPES } from '@/lib/finance/investments.ts';
import { todayDate } from '@/lib/finance/save.ts';

const emit = defineEmits<{ changed: [] }>();

const ui = useMobileSaveUi();
const { tt, formatCents } = ui;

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
