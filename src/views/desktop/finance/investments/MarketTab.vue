<template>
    <v-skeleton-loader type="list-item-two-line@4" :loading="true" v-if="loading && !loaded" />

    <v-row class="match-height" v-else>
        <v-col cols="12" md="5">
            <v-card class="h-100 market-rates" data-tour="market-rates">
                <v-card-text>
                    <h2 class="text-subtitle-1 mb-3">{{ tt('market.officialRates') }}</h2>
                    <div class="d-flex justify-space-between ga-3 py-2" :key="row.key" v-for="row in rateRows">
                        <div>
                            <div>{{ row.name }}</div>
                            <div class="text-caption text-medium-emphasis">{{ row.date }}</div>
                        </div>
                        <strong class="market-figure text-end">{{ row.value }}</strong>
                    </div>
                    <div class="text-medium-emphasis" v-if="!rateRows.length">{{ tt('market.noRates') }}</div>
                    <div class="text-caption text-medium-emphasis mt-2" v-else>{{ tt('market.source') }}</div>
                </v-card-text>
            </v-card>
        </v-col>

        <v-col cols="12" md="7">
            <v-card class="h-100 market-compare">
                <v-card-text>
                    <div class="d-flex align-center justify-space-between ga-2 mb-3">
                        <h2 class="text-subtitle-1">{{ tt('market.compareTitle') }}</h2>
                        <ExplainTip :title="tt('market.compareTitle')" :text="tt('market.compareHelp')" />
                    </div>
                    <v-form @submit.prevent="compare()">
                        <v-row>
                            <v-col cols="12" sm="6">
                                <v-text-field inputmode="decimal" prefix="R$" :label="tt('market.amount')" :error="errors.amount"
                                              :model-value="fields.amountText" @update:model-value="setField('amountText', $event)" />
                            </v-col>
                            <v-col cols="12" sm="6">
                                <v-text-field inputmode="numeric" :label="tt('market.days')" :error="errors.days"
                                              :model-value="fields.daysText" @update:model-value="setField('daysText', $event)" />
                            </v-col>
                            <v-col cols="12" sm="6">
                                <v-text-field inputmode="decimal" :suffix="tt('market.ofCdi')" :label="tt('market.offer.cdb')" :error="errors.cdb"
                                              :model-value="fields.cdbText" @update:model-value="setField('cdbText', $event)" />
                            </v-col>
                            <v-col cols="12" sm="6">
                                <v-text-field inputmode="decimal" :suffix="tt('market.ofCdi')" :label="tt('market.offer.lci')" :error="errors.lci"
                                              :model-value="fields.lciText" @update:model-value="setField('lciText', $event)" />
                            </v-col>
                        </v-row>
                        <v-btn class="mt-1" type="submit" color="primary" variant="flat" rounded="pill"
                               :disabled="!request" :loading="comparing">{{ tt('market.compare') }}</v-btn>
                    </v-form>

                    <div class="mt-4" aria-live="polite" v-if="offers.length">
                        <div class="d-flex flex-wrap ga-3">
                            <v-sheet class="investment-stat market-offer" :key="offer.kind" v-for="offer in offers">
                                <div class="text-caption text-medium-emphasis">{{ offer.name }}</div>
                                <div class="investment-figure">{{ offer.total }}</div>
                                <div class="text-caption">{{ tt('market.netYield', { amount: offer.yield }) }}</div>
                                <div class="text-caption text-medium-emphasis">{{ offer.ir }}</div>
                                <div class="text-caption text-medium-emphasis" v-if="offer.iof">{{ offer.iof }}</div>
                            </v-sheet>
                        </div>
                        <div class="market-verdict mt-3">{{ verdict }}</div>
                        <div class="text-caption text-medium-emphasis mt-1">{{ assumption }}</div>
                    </div>
                </v-card-text>
            </v-card>
        </v-col>
    </v-row>
</template>

<script setup lang="ts">
import ExplainTip from '@/components/desktop/ExplainTip.vue';

import { onMounted } from 'vue';

import { useMarket } from '@/views/base/finance/investments/market.ts';
import { useDesktopSaveUi } from '../save/ui.ts';

const ui = useDesktopSaveUi();
const { tt } = ui;
const { loading, loaded, rateRows, fields, errors, request, comparing, offers, verdict, assumption, setField, compare, reload } = useMarket(ui);

defineExpose({ reload });

onMounted(() => {
    reload();
});
</script>

<style>
.market-figure {
    font-variant-numeric: tabular-nums;
}

.market-verdict {
    font-weight: 700;
}
</style>
