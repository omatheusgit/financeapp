<template>
    <f7-block class="text-align-center" v-if="loading && !loaded"><f7-preloader /></f7-block>

    <template v-else>
        <div class="card market-rates" data-tour="market-rates">
            <div class="card-content card-content-padding">
                <strong>{{ tt('market.officialRates') }}</strong>
                <div class="market-row" :key="row.key" v-for="row in rateRows">
                    <div>
                        <div>{{ row.name }}</div>
                        <div class="investment-label">{{ row.date }}</div>
                    </div>
                    <strong class="market-figure">{{ row.value }}</strong>
                </div>
                <div class="investment-note" v-if="!rateRows.length">{{ tt('market.noRates') }}</div>
                <div class="investment-note" v-else>{{ tt('market.source') }}</div>
            </div>
        </div>

        <div class="card market-compare">
            <div class="card-content card-content-padding">
                <div class="investment-heading">
                    <strong>{{ tt('market.compareTitle') }}</strong>
                    <explain-tip :title="tt('market.compareTitle')" :text="tt('market.compareHelp')" />
                </div>
            </div>
            <f7-list form dividers class="market-fields" @submit.prevent="compare()">
                <f7-list-input type="text" inputmode="decimal" :label="tt('market.amount')" placeholder="R$"
                               :error-message="errors.amount ? tt('market.invalid') : ''" :error-message-force="errors.amount"
                               :value="fields.amountText" @input="setField('amountText', $event.target.value)" />
                <f7-list-input type="text" inputmode="numeric" :label="tt('market.days')"
                               :error-message="errors.days ? tt('market.invalid') : ''" :error-message-force="errors.days"
                               :value="fields.daysText" @input="setField('daysText', $event.target.value)" />
                <f7-list-input type="text" inputmode="decimal" :label="`${tt('market.offer.cdb')} (${tt('market.ofCdi')})`"
                               :error-message="errors.cdb ? tt('market.invalid') : ''" :error-message-force="errors.cdb"
                               :value="fields.cdbText" @input="setField('cdbText', $event.target.value)" />
                <f7-list-input type="text" inputmode="decimal" :label="`${tt('market.offer.lci')} (${tt('market.ofCdi')})`"
                               :error-message="errors.lci ? tt('market.invalid') : ''" :error-message-force="errors.lci"
                               :value="fields.lciText" @input="setField('lciText', $event.target.value)" />
            </f7-list>
            <div class="card-content card-content-padding">
                <f7-button role="button" fill round large :class="{ disabled: !request || comparing }" @click="compare()">{{ tt('market.compare') }}</f7-button>

                <div aria-live="polite" v-if="offers.length">
                    <div class="investment-stats">
                        <div class="investment-stat market-offer" :key="offer.kind" v-for="offer in offers">
                            <div class="investment-label">{{ offer.name }}</div>
                            <div class="investment-figure">{{ offer.total }}</div>
                            <div class="investment-label">{{ tt('market.netYield', { amount: offer.yield }) }}</div>
                            <div class="investment-label">{{ offer.ir }}</div>
                            <div class="investment-label" v-if="offer.iof">{{ offer.iof }}</div>
                        </div>
                    </div>
                    <p class="market-verdict">{{ verdict }}</p>
                    <div class="investment-note">{{ assumption }}</div>
                </div>
            </div>
        </div>
    </template>
</template>

<script setup lang="ts">
import ExplainTip from '@/components/mobile/ExplainTip.vue';

import { onMounted } from 'vue';

import { useMarket } from '@/views/base/finance/investments/market.ts';
import { useMobileSaveUi } from './financePageHelpers.ts';

const ui = useMobileSaveUi();
const { tt } = ui;
const { loading, loaded, rateRows, fields, errors, request, comparing, offers, verdict, assumption, setField, compare, reload } = useMarket(ui);

defineExpose({ reload });

onMounted(() => {
    reload();
});
</script>

<style>
.market-row {
    display: flex;
    justify-content: space-between;
    gap: 12px;
    margin-top: 12px;
}

.market-figure {
    text-align: right;
    font-variant-numeric: tabular-nums;
}

.market-fields {
    margin: 0;
}

.market-offer .investment-figure {
    overflow-wrap: anywhere;
}

.market-verdict {
    font-weight: 700;
}
</style>
