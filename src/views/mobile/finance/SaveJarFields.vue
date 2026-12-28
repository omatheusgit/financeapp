<template>
    <!-- A savings box, one question at a time: each answer shows only what applies to it. -->
    <f7-list strong inset dividers>
        <f7-list-input type="select" :label="tt('save.kind')"
                       :value="getJarKind(box)" @change="box = setJarKind(box, $event.target.value)">
            <option :key="option.value" :value="option.value" v-for="option in getJarKindOptions(tt)">{{ option.title }}</option>
        </f7-list-input>
        <f7-list-item :footer="tt('save.savingsRuleHint')" v-if="box.yieldKind !== 'none' && box.taxKind === 'exempt'" />
        <f7-list-input type="select" :label="tt('How it yields')" v-if="asksRate(box)"
                       :value="box.yieldKind" @change="update('yieldKind', $event.target.value)">
            <option :key="option.value" :value="option.value" v-for="option in yieldKindOptions">{{ option.title }}</option>
        </f7-list-input>
        <f7-list-input type="text" inputmode="decimal" v-if="asksRate(box)"
                       :label="box.yieldKind === 'cdi_percent' ? tt('Percent of CDI') : tt('Percent a year')"
                       :error-message="tt('Type a number with up to two decimals')" :error-message-force="rateError"
                       :value="box.rate" @input="update('rate', $event.target.value)" />
        <f7-list-input type="select" :label="tt('When can the money leave?')" v-if="asksRedeemRule(box)"
                       :value="box.redeemRule" @change="update('redeemRule', $event.target.value)">
            <option :key="option.value" :value="option.value" v-for="option in redeemRuleOptions">{{ option.title }}</option>
        </f7-list-input>
        <f7-list-input type="number" inputmode="numeric" :label="tt('Grace period in days')"
                       v-if="asksRedeemRule(box) && box.redeemRule === 'grace'"
                       :value="box.graceDays" @input="update('graceDays', Number($event.target.value))" />
        <f7-list-input type="date" :label="tt('Maturity date')"
                       v-if="asksRedeemRule(box) && box.redeemRule === 'maturity'"
                       :value="box.maturityDate" @input="update('maturityDate', $event.target.value)" />
        <f7-list-input type="number" inputmode="numeric" :label="tt('Days for the money to arrive')"
                       v-if="showsLiquidityDays(box)"
                       :info="tt('savingsLiquidityHint')"
                       :value="box.liquidityDays" @input="update('liquidityDays', Number($event.target.value))" />
        <f7-list-input type="select" :label="tt('Asset class')" v-if="askClass"
                       :value="box.assetClass" @change="update('assetClass', $event.target.value)">
            <option :key="option.value" :value="option.value" v-for="option in getAssetClassOptions(tt)">{{ option.title }}</option>
        </f7-list-input>
        <f7-list-item checkbox :title="tt('save.isReserve')" :checked="box.assetClass === 'reserve'"
                      @change="setReserve($event.target.checked)" v-else />
    </f7-list>
</template>

<script setup lang="ts">
import { computed } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import type { SavingsAssetClass, SavingsRedeemRule, SavingsYieldKind } from '@/models/finance_savings.ts';
import { percentToBasisPoints } from '@/lib/finance/savings.ts';
import { type JarFields, getJarKind, setJarKind, getJarKindOptions, getAssetClassOptions, asksRate, asksRedeemRule, showsLiquidityDays } from '@/lib/finance/save.ts';

const box = defineModel<JarFields>({ required: true });

const { tt } = useI18n();

const yieldKindOptions = computed<{ value: SavingsYieldKind, title: string }[]>(() => [
    { value: 'cdi_percent', title: tt('Percent of CDI') },
    { value: 'fixed_rate', title: tt('Fixed rate a year') }
]);
const redeemRuleOptions = computed<{ value: SavingsRedeemRule, title: string }[]>(() => [
    { value: 'unknown', title: tt('I do not know yet') },
    { value: 'daily', title: tt('At any time (daily liquidity)') },
    { value: 'grace', title: tt('After a grace period') },
    { value: 'maturity', title: tt('Only at maturity') }
]);
const rateError = computed<boolean>(() => box.value.yieldKind !== 'none' && box.value.rate.trim() !== '' && percentToBasisPoints(box.value.rate) < 0);
// What yields is either the emergency reserve or fixed income; only money that does not yield can be variable income.
const askClass = computed<boolean>(() => box.value.yieldKind === 'none' || box.value.assetClass === 'variable_income');

function update<K extends keyof JarFields>(key: K, value: JarFields[K]): void {
    box.value = { ...box.value, [key]: value };
}

function setReserve(reserve: boolean): void {
    const assetClass: SavingsAssetClass = reserve ? 'reserve' : 'fixed_income';
    update('assetClass', assetClass);
}
</script>
