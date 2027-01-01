<template>
    <main-page-layout no-navbar>
        <template #page-actions>
            <v-btn density="compact" color="default" variant="text" class="ms-2"
                   :aria-label="tt('Refresh')" :icon="true" :loading="loading" :disabled="loading" @click="reloadAll()">
                <template #loader>
                    <v-progress-circular indeterminate size="20"/>
                </template>
                <v-icon :icon="mdiRefresh" size="24" />
                <v-tooltip activator="parent">{{ tt('Refresh') }}</v-tooltip>
            </v-btn>
            <v-btn color="primary" variant="flat" rounded="pill" :prepend-icon="mdiPlus" :disabled="loading" data-tour="new"
                   @click="form?.open()">{{ tt('investments.add') }}</v-btn>
        </template>

        <template #content>
            <market-tab ref="marketTab" v-if="market" />

            <v-skeleton-loader type="card, list-item-two-line@3" :loading="true" v-else-if="loading && !loaded" />

            <!-- before the empty state: dividends of a deleted investment stay here -->
            <dividends-tab ref="dividendsTab" :holdings="holdings" @changed="reload()" v-else-if="loaded && dividendsView" />

            <v-card v-else-if="loaded && !holdings.length">
                <v-card-text>
                    <EmptyState illustration="wallet" :title="tt('investments.empty')" :hint="tt('investments.emptyHint')" />
                </v-card-text>
            </v-card>

            <template v-else-if="loaded && !portfolio">
                <v-row class="match-height">
                    <v-col cols="12" md="6">
                        <v-card class="h-100 investment-totals">
                            <v-card-text>
                                <div class="text-medium-emphasis">{{ tt('investments.total') }}</div>
                                <div class="investment-total">{{ ui.formatCents(summary.value) }}</div>
                                <div class="d-flex flex-wrap ga-3 mt-3">
                                    <v-sheet class="investment-stat">
                                        <div class="text-caption text-medium-emphasis">{{ tt('investments.invested') }}</div>
                                        <div class="investment-figure">{{ ui.formatCents(summary.invested) }}</div>
                                    </v-sheet>
                                    <v-sheet class="investment-stat">
                                        <div class="text-caption text-medium-emphasis">{{ tt('investments.result') }}</div>
                                        <div class="investment-figure" :class="{ 'text-error': summary.result < 0 }">{{ formatResult(summary.result, defaultCurrency) }}</div>
                                    </v-sheet>
                                </div>
                                <div class="text-caption text-medium-emphasis mt-3" v-if="summary.lastValueUnixTime">
                                    {{ tt('investments.valuesNotedBy', { date: ui.formatDate(summary.lastValueUnixTime) }) }}
                                </div>
                                <div class="text-caption text-medium-emphasis mt-1" v-if="summary.otherCurrencies">{{ tt('investments.otherCurrencies') }}</div>
                            </v-card-text>
                        </v-card>
                    </v-col>
                    <v-col cols="12" md="6">
                        <v-card class="h-100 investment-availability">
                            <v-card-text>
                                <div class="d-flex align-center justify-space-between ga-2 mb-3">
                                    <h2 class="text-subtitle-1">{{ tt('investments.withdrawTitle') }}</h2>
                                    <ExplainTip :title="tt('investments.withdrawTitle')" :text="tt('investments.lockedHelp')" />
                                </div>
                                <div class="d-flex flex-wrap ga-3">
                                    <v-sheet class="investment-stat">
                                        <div class="text-caption text-medium-emphasis">{{ tt('investments.available') }}</div>
                                        <div class="investment-figure">{{ ui.formatCents(summary.available) }}</div>
                                    </v-sheet>
                                    <v-sheet class="investment-stat">
                                        <div class="text-caption text-medium-emphasis">{{ tt('investments.locked') }}</div>
                                        <div class="investment-figure">{{ ui.formatCents(summary.locked) }}</div>
                                    </v-sheet>
                                </div>
                            </v-card-text>
                        </v-card>
                    </v-col>
                    <v-col cols="12" md="6" v-if="summary.byType.length">
                        <v-card class="h-100 investment-split">
                            <v-card-text>
                                <h2 class="text-subtitle-1 mb-3">{{ tt('investments.split') }}</h2>
                                <div class="investment-bar" aria-hidden="true">
                                    <div :key="share.type" :style="{ flexGrow: share.value, background: color(share.type) }" v-for="share in summary.byType"></div>
                                </div>
                                <div class="d-flex align-center ga-2 mt-3" :key="share.type" v-for="share in summary.byType">
                                    <span class="investment-dot" :style="{ background: color(share.type) }"></span>
                                    <span class="flex-grow-1">{{ tt(getInvestmentType(share.type).name) }} · {{ share.percent }}%</span>
                                    <strong>{{ ui.formatCents(share.value) }}</strong>
                                </div>
                            </v-card-text>
                        </v-card>
                    </v-col>
                    <v-col cols="12" md="6">
                        <v-card class="h-100">
                            <v-card-text>
                                <h2 class="text-subtitle-1 mb-1">{{ tt('investments.largest') }}</h2>
                                <holding-list :holdings="largest" :describe="describe" :describe-quantity="describeQuantity" :format-cents="ui.formatCents" :format-result="formatResult"
                                              :is-available="isAvailable" @select="detail?.open($event)" />
                                <v-btn class="mt-2" variant="tonal" color="primary" rounded="pill" to="/finance/investments?pageType=1">{{ tt('investments.seeAll') }}</v-btn>
                            </v-card-text>
                        </v-card>
                    </v-col>
                </v-row>
            </template>

            <v-card class="investment-portfolio" v-else-if="loaded">
                <v-card-text>
                    <v-chip-group class="mb-2" color="primary" mandatory :model-value="activeFilter" @update:model-value="filter = $event"
                                  :aria-label="tt('investments.typeLabel')" v-if="types.length > 1">
                        <v-chip value="">{{ tt('investments.all') }}</v-chip>
                        <v-chip :value="info.type" :key="info.type" v-for="info in types">{{ tt(info.name) }}</v-chip>
                    </v-chip-group>
                    <holding-list :holdings="shown" :describe="describe" :describe-quantity="describeQuantity" :format-cents="ui.formatCents" :format-result="formatResult"
                                  :is-available="isAvailable" @select="detail?.open($event)" />
                    <div class="text-caption text-medium-emphasis mt-3">{{ tt('investments.portfolioHint') }}</div>
                </v-card-text>
            </v-card>

            <!-- also without investments: the counted savings boxes have their evolution (ADR-0047) -->
            <evolution-section class="mt-3" ref="evolution" v-if="!market && !portfolio && !dividendsView && loaded" />

            <holding-detail-dialog ref="detail" :describe="describe" :format-result="formatResult" :is-available="isAvailable"
                                   @money="(kind, holding) => money?.open(kind, holding)"
                                   @dividend="dividendForm?.open($event)"
                                   @edit="form?.open($event)" @remove="removal?.open($event)" />
            <dividend-form-dialog ref="dividendForm" :holdings="holdings" @changed="reloadHoldings()" />
            <holding-form-dialog ref="form" @changed="reloadHoldings()" />
            <holding-money-dialog ref="money" @changed="reloadHoldings()" />
            <holding-delete-dialog ref="removal" @changed="reloadHoldings()" />
        </template>
    </main-page-layout>
</template>

<script setup lang="ts">
import EmptyState from '@/components/common/EmptyState.vue';
import ExplainTip from '@/components/desktop/ExplainTip.vue';
import MarketTab from './investments/MarketTab.vue';
import EvolutionSection from './investments/EvolutionSection.vue';
import DividendsTab from './investments/DividendsTab.vue';
import DividendFormDialog from './investments/DividendFormDialog.vue';
import HoldingList from './investments/HoldingList.vue';
import HoldingDetailDialog from './investments/HoldingDetailDialog.vue';
import HoldingFormDialog from './investments/HoldingFormDialog.vue';
import HoldingMoneyDialog from './investments/HoldingMoneyDialog.vue';
import HoldingDeleteDialog from './investments/HoldingDeleteDialog.vue';

import { computed, onMounted, useTemplateRef } from 'vue';
import { useRoute } from 'vue-router';

import { useInvestmentList } from '@/views/base/finance/investments/list.ts';
import { useBrotoLines } from '@/views/base/finance/investments/broto.ts';
import { useDesktopSaveUi } from './save/ui.ts';

import type { InvestmentType } from '@/models/finance_investment.ts';
import { getInvestmentType } from '@/lib/finance/investments.ts';

import { mdiPlus, mdiRefresh } from '@mdi/js';

const route = useRoute();
const ui = useDesktopSaveUi();
const { tt } = ui;

const { loading, loaded, holdings, filter, summary, largest, types, activeFilter, shown, isAvailable, describe, describeQuantity, formatResult, reload } = useInvestmentList(ui);

useBrotoLines(ui, loaded, holdings, summary);

const detail = useTemplateRef<InstanceType<typeof HoldingDetailDialog>>('detail');
const form = useTemplateRef<InstanceType<typeof HoldingFormDialog>>('form');
const money = useTemplateRef<InstanceType<typeof HoldingMoneyDialog>>('money');
const removal = useTemplateRef<InstanceType<typeof HoldingDeleteDialog>>('removal');

const portfolio = computed<boolean>(() => route.query['pageType'] === '1');
// the official rates and the calculator, which need no holding (#629)
const market = computed<boolean>(() => route.query['pageType'] === '2');
const marketTab = useTemplateRef<InstanceType<typeof MarketTab>>('marketTab');
// what the investments paid or are expected to pay (ADR-0048)
const dividendsView = computed<boolean>(() => route.query['pageType'] === '3');
const dividendsTab = useTemplateRef<InstanceType<typeof DividendsTab>>('dividendsTab');
const dividendForm = useTemplateRef<InstanceType<typeof DividendFormDialog>>('dividendForm');
const defaultCurrency = computed<string>(() => ui.defaultCurrency.value);

function color(type: InvestmentType): string {
    return `#${getInvestmentType(type).color}`;
}

const evolution = useTemplateRef<InstanceType<typeof EvolutionSection>>('evolution');

function reloadHoldings(): void {
    reload();
    evolution.value?.reload();
}

function reloadAll(): void {
    reloadHoldings();
    marketTab.value?.reload();
    dividendsTab.value?.reload();
}

onMounted(() => {
    reload();
});
</script>

<style>
.investment-total {
    font-size: 2rem;
    font-weight: 700;
    line-height: 1.25;
    font-variant-numeric: tabular-nums;
}

.investment-figure {
    font-size: 1.25rem;
    font-weight: 700;
    font-variant-numeric: tabular-nums;
}

.investment-stat.v-sheet {
    flex: 1 1 140px;
    padding: 10px 14px;
    border-radius: 16px;
    background: rgba(var(--v-theme-primary), 0.08);
}

.investment-bar {
    display: flex;
    gap: 2px;
    height: 12px;
    border-radius: 999px;
    overflow: hidden;
}

.investment-dot {
    flex: none;
    width: 10px;
    height: 10px;
    border-radius: 3px;
}
</style>
