<template>
    <!-- A savings box, one question at a time: each answer shows only what applies to it. -->
    <v-row>
        <v-col cols="12">
            <v-select :label="tt('save.kind')" item-title="title" item-value="value" :items="getJarKindOptions(tt)"
                      :model-value="getJarKind(box)" @update:model-value="box = setJarKind(box, $event)" />
        </v-col>
        <v-col cols="12" class="py-0 text-medium-emphasis" v-if="box.yieldKind !== 'none' && box.taxKind === 'exempt'">
            {{ tt('save.savingsRuleHint') }}
        </v-col>
        <template v-if="asksRate(box)">
            <v-col cols="12" sm="6">
                <v-select :label="tt('How it yields')" item-title="title" item-value="value" :items="yieldKindOptions"
                          :model-value="box.yieldKind" @update:model-value="update('yieldKind', $event)" />
            </v-col>
            <v-col cols="12" sm="6">
                <v-text-field :label="box.yieldKind === 'cdi_percent' ? tt('Percent of CDI') : tt('Percent a year')"
                              suffix="%" inputmode="decimal" :placeholder="box.yieldKind === 'cdi_percent' ? '100' : '12,5'"
                              :error-messages="rateError ? [tt('Type a number with up to two decimals')] : []"
                              :model-value="box.rate" @update:model-value="update('rate', $event)" />
            </v-col>
        </template>
        <v-col cols="12" sm="6" v-if="asksRedeemRule(box)">
            <v-select :label="tt('When can the money leave?')" item-title="title" item-value="value" :items="redeemRuleOptions"
                      :model-value="box.redeemRule" @update:model-value="update('redeemRule', $event)" />
        </v-col>
        <v-col cols="12" sm="6" v-if="asksRedeemRule(box) && box.redeemRule === 'grace'">
            <v-text-field :label="tt('Grace period in days')" type="number" min="1" max="3650"
                          :model-value="box.graceDays" @update:model-value="update('graceDays', Number($event))" />
        </v-col>
        <v-col cols="12" sm="6" v-if="asksRedeemRule(box) && box.redeemRule === 'maturity'">
            <v-text-field :label="tt('Maturity date')" type="date"
                          :model-value="box.maturityDate" @update:model-value="update('maturityDate', $event)" />
        </v-col>
        <v-col cols="12" sm="6" v-if="showsLiquidityDays(box)">
            <v-text-field :label="tt('Days for the money to arrive')" type="number" min="0" max="3650"
                          :hint="tt('savingsLiquidityHint')" :persistent-hint="true"
                          :model-value="box.liquidityDays" @update:model-value="update('liquidityDays', Number($event))" />
        </v-col>
        <v-col cols="12" sm="6" v-if="askClass">
            <v-select :label="tt('Asset class')" item-title="title" item-value="value" :items="getAssetClassOptions(tt)"
                      :model-value="box.assetClass" @update:model-value="update('assetClass', $event)" />
        </v-col>
        <v-col cols="12" class="py-0" v-else>
            <v-checkbox hide-details density="comfortable" :label="tt('save.isReserve')"
                        :model-value="box.assetClass === 'reserve'" @update:model-value="setReserve(!!$event)" />
        </v-col>
    </v-row>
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
