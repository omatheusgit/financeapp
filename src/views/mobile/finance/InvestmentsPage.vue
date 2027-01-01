<template>
    <f7-page ptr class="investments-page" @ptr:refresh="refresh">
        <f7-navbar>
            <f7-nav-left :back-link="tt('Back')"></f7-nav-left>
            <f7-nav-title :title="tt('Investments')"></f7-nav-title>
            <f7-nav-right>
                <screen-help path="/finance/investments" :page-type="String(pageType)" />
                <f7-link icon-f7="plus" :aria-label="tt('investments.add')" data-tour="new" @click="form?.open()"></f7-link>
            </f7-nav-right>
        </f7-navbar>

        <section-tabs current="/finance/investments" :page-type="String(pageType)" @select="pageType = $event" />

        <template #fixed>
            <main-tab-bar active="menu" />
        </template>

        <investment-market ref="market" v-if="pageType === 2" />

        <f7-block class="text-align-center" v-else-if="loading && !loaded"><f7-preloader /></f7-block>

        <!-- before the empty state: dividends of a deleted investment stay here -->
        <investment-dividends ref="dividends" :holdings="holdings" @changed="reload()" v-else-if="loaded && pageType === 3" />

        <div class="card" v-else-if="loaded && !holdings.length">
            <div class="card-content card-content-padding">
                <EmptyState class="finance-empty-state" illustration="wallet" :title="tt('investments.empty')" :hint="tt('investments.emptyHint')">
                    <f7-button role="button" fill round large @click="form?.open()">{{ tt('investments.add') }}</f7-button>
                </EmptyState>
            </div>
        </div>

        <template v-else-if="loaded && pageType === 0">
            <div class="card investment-totals">
                <div class="card-content card-content-padding">
                    <div class="text-color-gray">{{ tt('investments.total') }}</div>
                    <div class="investment-total">{{ formatCents(summary.value) }}</div>
                    <div class="investment-stats">
                        <div class="investment-stat">
                            <div class="investment-label">{{ tt('investments.invested') }}</div>
                            <div class="investment-figure">{{ formatCents(summary.invested) }}</div>
                        </div>
                        <div class="investment-stat">
                            <div class="investment-label">{{ tt('investments.result') }}</div>
                            <div class="investment-figure" :class="{ 'finance-text-over': summary.result < 0 }">{{ formatResult(summary.result, defaultCurrency) }}</div>
                        </div>
                    </div>
                    <div class="investment-note" v-if="summary.lastValueUnixTime">{{ tt('investments.valuesNotedBy', { date: formatDate(summary.lastValueUnixTime) }) }}</div>
                    <div class="investment-note" v-if="summary.otherCurrencies">{{ tt('investments.otherCurrencies') }}</div>
                </div>
            </div>

            <div class="card investment-availability">
                <div class="card-content card-content-padding">
                    <div class="investment-heading">
                        <strong>{{ tt('investments.withdrawTitle') }}</strong>
                        <explain-tip :title="tt('investments.withdrawTitle')" :text="tt('investments.lockedHelp')" />
                    </div>
                    <div class="investment-stats">
                        <div class="investment-stat">
                            <div class="investment-label">{{ tt('investments.available') }}</div>
                            <div class="investment-figure">{{ formatCents(summary.available) }}</div>
                        </div>
                        <div class="investment-stat">
                            <div class="investment-label">{{ tt('investments.locked') }}</div>
                            <div class="investment-figure">{{ formatCents(summary.locked) }}</div>
                        </div>
                    </div>
                </div>
            </div>

            <div class="card investment-split" v-if="summary.byType.length">
                <div class="card-content card-content-padding">
                    <strong>{{ tt('investments.split') }}</strong>
                    <div class="investment-bar" aria-hidden="true">
                        <div :key="share.type" :style="{ flexGrow: share.value, background: color(share.type) }" v-for="share in summary.byType"></div>
                    </div>
                    <div class="investment-share" :key="share.type" v-for="share in summary.byType">
                        <span class="investment-dot" :style="{ background: color(share.type) }"></span>
                        <span>{{ tt(getInvestmentType(share.type).name) }} · {{ share.percent }}%</span>
                        <strong>{{ formatCents(share.value) }}</strong>
                    </div>
                </div>
            </div>

            <div class="card">
                <div class="card-content card-content-padding">
                    <strong>{{ tt('investments.largest') }}</strong>
                    <investment-holding-list :holdings="largest" :describe="describe" :describe-quantity="describeQuantity" :format-cents="formatCents" :format-result="formatResult"
                                             :is-available="isAvailable" @select="detail?.open($event)" />
                    <f7-button role="button" tonal round large class="margin-top-half" @click="pageType = 1">{{ tt('investments.seeAll') }}</f7-button>
                </div>
            </div>
        </template>

        <div class="card investment-portfolio" v-else-if="loaded">
            <div class="card-content card-content-padding">
                <div class="investment-filters" role="group" :aria-label="tt('investments.typeLabel')" v-if="types.length > 1">
                    <f7-button role="button" round :fill="!activeFilter" :tonal="!!activeFilter" :aria-pressed="!activeFilter"
                               @click="filter = ''">{{ tt('investments.all') }}</f7-button>
                    <f7-button role="button" round :fill="activeFilter === info.type" :tonal="activeFilter !== info.type" :aria-pressed="activeFilter === info.type"
                               :key="info.type" @click="filter = info.type" v-for="info in types">{{ tt(info.name) }}</f7-button>
                </div>
                <investment-holding-list :holdings="shown" :describe="describe" :describe-quantity="describeQuantity" :format-cents="formatCents" :format-result="formatResult"
                                         :is-available="isAvailable" @select="detail?.open($event)" />
                <div class="investment-note">{{ tt('investments.portfolioHint') }}</div>
            </div>
        </div>

        <!-- also without investments: the counted savings boxes have their evolution (ADR-0047) -->
        <investment-evolution ref="evolution" v-if="pageType === 0 && loaded" />

        <investment-detail-popup ref="detail" :describe="describe" :format-result="formatResult"
                                 :is-available="isAvailable" @money="(kind, holding) => money?.open(kind, holding)"
                                 @dividend="dividendForm?.open($event)"
                                 @edit="form?.open($event)" @remove="removal?.open($event)" />
        <investment-dividend-popup ref="dividendForm" :holdings="holdings" @changed="reloadHoldings()" />
        <investment-form-popup ref="form" @changed="reloadHoldings()" />
        <investment-money-popup ref="money" @changed="reloadHoldings()" />
        <investment-delete-popup ref="removal" @changed="reloadHoldings()" />
    </f7-page>
</template>

<script setup lang="ts">
import MainTabBar from '@/components/mobile/MainTabBar.vue';
import SectionTabs from '@/components/mobile/SectionTabs.vue';
import ScreenHelp from '@/components/mobile/ScreenHelp.vue';
import ExplainTip from '@/components/mobile/ExplainTip.vue';
import EmptyState from '@/components/common/EmptyState.vue';
import InvestmentMarket from './InvestmentMarket.vue';
import InvestmentEvolution from './InvestmentEvolution.vue';
import InvestmentDividends from './InvestmentDividends.vue';
import InvestmentDividendPopup from './InvestmentDividendPopup.vue';
import InvestmentHoldingList from './InvestmentHoldingList.vue';
import InvestmentDetailPopup from './InvestmentDetailPopup.vue';
import InvestmentFormPopup from './InvestmentFormPopup.vue';
import InvestmentMoneyPopup from './InvestmentMoneyPopup.vue';
import InvestmentDeletePopup from './InvestmentDeletePopup.vue';

import { ref, useTemplateRef } from 'vue';
import type { Router } from 'framework7/types';

import { useInvestmentList } from '@/views/base/finance/investments/list.ts';
import { useBrotoLines } from '@/views/base/finance/investments/broto.ts';
import { useMobileSaveUi } from './financePageHelpers.ts';

import type { InvestmentType } from '@/models/finance_investment.ts';
import { getInvestmentType } from '@/lib/finance/investments.ts';

const props = defineProps<{
    f7route: Router.Route;
}>();

const ui = useMobileSaveUi();
const { tt, formatCents, formatDate } = ui;
const defaultCurrency = ui.defaultCurrency;

const { loading, loaded, holdings, filter, summary, largest, types, activeFilter, shown, isAvailable, describe, describeQuantity, formatResult, reload } = useInvestmentList(ui);

useBrotoLines(ui, loaded, holdings, summary);

const detail = useTemplateRef<InstanceType<typeof InvestmentDetailPopup>>('detail');
const form = useTemplateRef<InstanceType<typeof InvestmentFormPopup>>('form');
const money = useTemplateRef<InstanceType<typeof InvestmentMoneyPopup>>('money');
const removal = useTemplateRef<InstanceType<typeof InvestmentDeletePopup>>('removal');

const market = useTemplateRef<InstanceType<typeof InvestmentMarket>>('market');

const dividends = useTemplateRef<InstanceType<typeof InvestmentDividends>>('dividends');
const dividendForm = useTemplateRef<InstanceType<typeof InvestmentDividendPopup>>('dividendForm');

// 0 is the summary, 1 the portfolio, 2 the official rates and the calculator, 3 the dividends,
// as on the computer
const pageType = ref<number>(['1', '2', '3'].includes(String(props.f7route.query['pageType'])) ? Number(props.f7route.query['pageType']) : 0);

function color(type: InvestmentType): string {
    return `#${getInvestmentType(type).color}`;
}

const evolution = useTemplateRef<InstanceType<typeof InvestmentEvolution>>('evolution');

function reloadHoldings(): void {
    reload();
    evolution.value?.reload();
}

function refresh(done?: () => void): void {
    Promise.all([reload(), market.value?.reload(), dividends.value?.reload(), evolution.value?.reload()]).finally(() => done?.());
}

reload();
</script>

<style>
.investment-total {
    font-size: 32px;
    line-height: 40px;
    font-weight: 700;
    font-variant-numeric: tabular-nums;
    overflow-wrap: anywhere;
}

.investment-heading {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
}

.investment-stats {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    margin-top: 8px;
}

.investment-stat {
    flex: 1 1 130px;
    padding: 8px 12px;
    border-radius: 16px;
    background: rgba(var(--f7-theme-color-rgb), 0.08);
}

.investment-label,
.investment-note {
    font-size: 13px;
    color: var(--f7-list-item-footer-text-color);
}

.investment-note {
    margin-top: 8px;
}

.investment-figure {
    font-size: 18px;
    font-weight: 700;
    font-variant-numeric: tabular-nums;
}

.investment-bar {
    display: flex;
    gap: 2px;
    height: 12px;
    margin-top: 8px;
    border-radius: 999px;
    overflow: hidden;
}

.investment-share {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-top: 8px;
}

.investment-share > span:nth-child(2) {
    flex: 1;
    min-width: 0;
}

.investment-dot {
    flex: none;
    width: 10px;
    height: 10px;
    border-radius: 3px;
}

.investment-filters {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    margin-bottom: 8px;
}

.investment-filters .button {
    min-height: 44px;
    height: auto;
    padding: 0 14px;
}
</style>
