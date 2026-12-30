<template>
    <f7-page ptr class="fiado-page" @ptr:refresh="reload" @page:beforein="onBeforeIn">
        <f7-navbar>
            <f7-nav-left class="destination-title save-title">
                <f7-link back class="fiado-back" icon-f7="chevron_left" :aria-label="tt('Back')"></f7-link>
                <div>
                    <div class="fiado-title">{{ tt('fiadoTitle') }}</div>
                    <div class="save-subtitle">{{ tt('loan.subtitle') }}</div>
                </div>
                <screen-help path="/finance/third-party" />
            </f7-nav-left>
            <f7-nav-right>
                <f7-button role="button" fill round class="save-new" data-tour="new" icon-f7="plus" :text="tt('save.new')"
                           :class="{ disabled: loading && !data }" @click="form?.open()"></f7-button>
            </f7-nav-right>
        </f7-navbar>

        <section-tabs current="/finance/third-party" />

        <template #fixed>
            <main-tab-bar active="menu" />
        </template>

        <div class="card skeleton-text fiado-skeleton" aria-hidden="true" :key="index" v-for="index in (loading && !data ? 3 : 0)">
            <div class="card-content card-content-padding">
                <div>Person name of the loan</div>
                <div class="save-value">R$ 0000,00</div>
                <f7-progressbar class="save-bar" :progress="0" />
                <div>Received and remaining amounts</div>
            </div>
        </div>

        <template v-if="data">
            <div class="card save-total fiado-total">
                <div class="card-content card-content-padding">
                    <div class="text-color-gray">{{ tt('loan.toReceive') }}</div>
                    <div class="save-value">{{ formatCents(data.totalRemaining) }}</div>
                </div>
            </div>

            <div class="card" v-if="!data.loans.length">
                <div class="card-content card-content-padding">
                    <EmptyState class="finance-empty-state" illustration="receipt" :title="tt('loan.empty')" :hint="tt('loan.emptyHint')" />
                </div>
            </div>

            <template v-else>
                <f7-block class="margin-vertical-half">
                    <f7-segmented strong role="tablist">
                        <f7-button class="fiado-tab" role="tab" :aria-selected="tab === option" :active="tab === option"
                                   :key="option" @click="tab = option" v-for="option in TABS">{{ tt(option === 'open' ? 'loan.open' : 'loan.closed') }}</f7-button>
                    </f7-segmented>
                </f7-block>
                <f7-block class="text-color-gray" v-if="!shown.length">{{ tt(tab === 'open' ? 'loan.noOpen' : 'loan.noClosed') }}</f7-block>
                <loan-card :loan="loan" :key="loan.id" v-for="loan in shown"
                           @receive="receivePopup?.open(loan)" @charge="chargePopup?.open(loan)"
                           @interest="interestPopup?.open(loan)" @history="historyPopup?.open(loan)"
                           @edit="form?.open(loan)" @write-off="writeOffPopup?.open(loan)" />
            </template>

            <div class="card fiado-unlinked" v-if="data.unlinked.length">
                <div class="card-content card-content-padding">
                    <div class="save-name">{{ tt('loan.unlinked') }}</div>
                    <div class="text-color-gray">{{ tt('loan.unlinkedHint') }}</div>
                    <div class="fiado-unlinked-entry" :key="entry.transactionId" v-for="entry in data.unlinked">
                        <div>{{ entry.comment || tt('loan.expense') }}</div>
                        <div class="text-color-gray">{{ formatDate(entry.time) }} · {{ formatCents(entry.amount) }}</div>
                        <f7-button role="button" tonal round class="fiado-button" @click="form?.open(undefined, entry)">{{ tt('loan.turnInto') }}</f7-button>
                    </div>
                </div>
            </div>

            <!-- the tag that lists an expense here; recording a loan creates it on its own -->
            <f7-block v-if="tagName">
                <div class="text-color-gray margin-bottom-half">{{ tt('format.misc.loanTagHint', { tag: tagName }) }}</div>
                <f7-button role="button" tonal round class="fiado-button" :class="{ disabled: creatingTag }"
                           @click="createTag">{{ tt('format.misc.createTag', { tag: tagName }) }}</f7-button>
            </f7-block>
        </template>

        <loan-form-popup ref="form" :unlinked="data?.unlinked ?? []" @changed="reload()" />
        <loan-receive-popup ref="receivePopup" @changed="reload()" />
        <loan-charge-popup ref="chargePopup" />
        <loan-interest-popup ref="interestPopup" @changed="reload()" />
        <loan-history-popup ref="historyPopup" />
        <loan-write-off-popup ref="writeOffPopup" @changed="reload()" />
    </f7-page>
</template>

<script setup lang="ts">
import ScreenHelp from '@/components/mobile/ScreenHelp.vue';
import MainTabBar from '@/components/mobile/MainTabBar.vue';
import SectionTabs from '@/components/mobile/SectionTabs.vue';
import EmptyState from '@/components/common/EmptyState.vue';
import LoanCard from './LoanCard.vue';
import LoanFormPopup from './LoanFormPopup.vue';
import LoanReceivePopup from './LoanReceivePopup.vue';
import LoanChargePopup from './LoanChargePopup.vue';
import LoanInterestPopup from './LoanInterestPopup.vue';
import LoanHistoryPopup from './LoanHistoryPopup.vue';
import LoanWriteOffPopup from './LoanWriteOffPopup.vue';
import { useTemplateRef } from 'vue';

import { useMobileLoanUi } from './financePageHelpers.ts';
import { useLoanList } from '@/views/base/finance/loans/loanList.ts';

const TABS = ['open', 'closed'] as const;

const ui = useMobileLoanUi();
const { tt, formatCents, formatDate } = ui;
const { loading, data, tab, tagName, creatingTag, shown, reload, createTag } = useLoanList(ui);

const form = useTemplateRef<InstanceType<typeof LoanFormPopup>>('form');
const receivePopup = useTemplateRef<InstanceType<typeof LoanReceivePopup>>('receivePopup');
const chargePopup = useTemplateRef<InstanceType<typeof LoanChargePopup>>('chargePopup');
const interestPopup = useTemplateRef<InstanceType<typeof LoanInterestPopup>>('interestPopup');
const historyPopup = useTemplateRef<InstanceType<typeof LoanHistoryPopup>>('historyPopup');
const writeOffPopup = useTemplateRef<InstanceType<typeof LoanWriteOffPopup>>('writeOffPopup');

let entered = false;

// Coming back, for example from an expense just tagged, shows the new values.
function onBeforeIn(): void {
    if (entered) {
        reload();
    }

    entered = true;
}

reload();
</script>

<style>
.fiado-title {
    font-size: 16px;
    line-height: 1.2;
    white-space: nowrap;
}

.fiado-back.link {
    min-width: 36px;
    min-height: 44px;
    margin-inline-end: 4px;
}

.fiado-tab.button,
.fiado-button.button {
    height: auto;
    min-height: 44px;
    text-transform: none;
}

.fiado-unlinked-entry {
    margin-top: 16px;
}

/* 360 px phones: the back button, the title, the "i" and "Novo" share one line */
@media (max-width: 380px) {
    .fiado-page .fiado-title {
        font-size: 14px;
    }

    .fiado-page .save-subtitle {
        font-size: 11px;
    }

    .fiado-page .save-new.button {
        padding-inline: 10px;
    }
}

.fiado-unlinked-entry .button {
    margin-top: 8px;
}
</style>
