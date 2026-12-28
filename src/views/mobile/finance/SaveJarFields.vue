<template>
    <!-- How a savings box yields and when its money can leave: the same in both forms that create one. -->
    <f7-list strong inset dividers>
        <f7-list-input type="select" :label="tt('How it yields')"
                       :value="box.yieldKind" @change="update('yieldKind', $event.target.value)">
            <option value="cdi_percent">{{ tt('Percent of CDI') }}</option>
            <option value="fixed_rate">{{ tt('Fixed rate a year') }}</option>
            <option value="none">{{ tt('Does not yield') }}</option>
        </f7-list-input>
        <f7-list-input type="text" inputmode="decimal" v-if="box.yieldKind !== 'none'"
                       :label="box.yieldKind === 'cdi_percent' ? tt('Percent of CDI') : tt('Percent a year')"
                       :error-message="tt('Type a number with up to two decimals')" :error-message-force="rateError"
                       :value="box.rate" @input="update('rate', $event.target.value)" />
        <f7-list-input type="select" :label="tt('Investment type')"
                       :value="box.taxKind" @change="update('taxKind', $event.target.value)">
            <option :key="option.value" :value="option.value" v-for="option in getTaxKindOptions(tt)">{{ option.title }}</option>
        </f7-list-input>
        <f7-list-input type="select" :label="tt('Asset class')"
                       :value="box.assetClass" @change="update('assetClass', $event.target.value)">
            <option :key="option.value" :value="option.value" v-for="option in getAssetClassOptions(tt)">{{ option.title }}</option>
        </f7-list-input>
        <f7-list-input type="select" :label="tt('When can the money leave?')" v-if="box.taxKind !== 'exempt'"
                       :value="box.redeemRule" @change="update('redeemRule', $event.target.value)">
            <option value="unknown">{{ tt('I do not know yet') }}</option>
            <option value="daily">{{ tt('At any time (daily liquidity)') }}</option>
            <option value="grace">{{ tt('After a grace period') }}</option>
            <option value="maturity">{{ tt('Only at maturity') }}</option>
        </f7-list-input>
        <f7-list-input type="number" inputmode="numeric" :label="tt('Grace period in days')"
                       v-if="box.taxKind !== 'exempt' && box.redeemRule === 'grace'"
                       :value="box.graceDays" @input="update('graceDays', Number($event.target.value))" />
        <f7-list-input type="date" :label="tt('Maturity date')"
                       v-if="box.taxKind !== 'exempt' && box.redeemRule === 'maturity'"
                       :value="box.maturityDate" @input="update('maturityDate', $event.target.value)" />
        <f7-list-input type="number" inputmode="numeric" :label="tt('Days for the money to arrive')"
                       :value="box.liquidityDays" @input="update('liquidityDays', Number($event.target.value))" />
    </f7-list>
</template>

<script setup lang="ts">
import { computed } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import { percentToBasisPoints } from '@/lib/finance/savings.ts';

import { type JarFields, getTaxKindOptions, getAssetClassOptions } from '@/lib/finance/save.ts';

const box = defineModel<JarFields>({ required: true });

const { tt } = useI18n();

const rateError = computed<boolean>(() => box.value.yieldKind !== 'none' && box.value.rate.trim() !== '' && percentToBasisPoints(box.value.rate) < 0);

function update<K extends keyof JarFields>(key: K, value: JarFields[K]): void {
    box.value = { ...box.value, [key]: value };
}
</script>
