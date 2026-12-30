<template>
    <div class="card fiado-reminder" role="region" :aria-label="tt('loan.reminderTitle')" v-if="items.length">
        <div class="card-content card-content-padding">
            <div class="fiado-reminder-header">
                <span class="fiado-reminder-heading">{{ tt('loan.reminderTitle') }}</span>
                <explain-tip :title="tt('loan.reminderTitle')" :text="tt('explain.fiadoReminder')" />
                <a href="/finance/third-party" class="link fiado-reminder-all" v-if="hasMore">{{ tt('loan.reminderSeeAll') }}</a>
            </div>

            <div class="fiado-reminder-item" :key="item.loanId" v-for="item in items">
                <div class="fiado-reminder-line">
                    <f7-icon f7="bell" class="fiado-reminder-icon" :class="`fiado-reminder-icon-${item.state}`"></f7-icon>
                    <div>
                        <div class="fiado-reminder-title">{{ getText(item) }}</div>
                        <div class="fiado-reminder-amount">{{ getAmount(item) }}</div>
                    </div>
                </div>
                <div class="fiado-reminder-actions">
                    <f7-button role="button" fill round class="fiado-button" @click="receivePopup?.open(item.loan)">{{ tt('loan.received') }}</f7-button>
                    <f7-button role="button" tonal round class="fiado-button" @click="chargePopup?.open(item.loan)">{{ tt('loan.charge') }}</f7-button>
                </div>
            </div>
        </div>
    </div>

    <!-- outside the card: the popup stays while the card that opened it goes away -->
    <loan-receive-popup ref="receivePopup" @changed="emit('received')" />
    <loan-charge-popup ref="chargePopup" />
</template>

<script setup lang="ts">
import ExplainTip from '@/components/mobile/ExplainTip.vue';
import LoanReceivePopup from './LoanReceivePopup.vue';
import LoanChargePopup from './LoanChargePopup.vue';

import { onMounted, useTemplateRef } from 'vue';

import { useMobileLoanUi } from './financePageHelpers.ts';
import { useLoanReminder } from '@/views/base/finance/loans/loanReminder.ts';

const emit = defineEmits<{ received: [] }>();

const ui = useMobileLoanUi();
const { tt } = ui;
const { items, hasMore, reload, getText, getAmount } = useLoanReminder(ui);

const receivePopup = useTemplateRef<InstanceType<typeof LoanReceivePopup>>('receivePopup');
const chargePopup = useTemplateRef<InstanceType<typeof LoanChargePopup>>('chargePopup');

onMounted(reload);

defineExpose({ reload });
</script>

<style>
.fiado-reminder-header {
    display: flex;
    align-items: center;
    gap: 8px;
}

.fiado-reminder-heading {
    font-weight: 700;
}

.fiado-reminder-all {
    margin-inline-start: auto;
    min-height: 44px;
    margin-block: -12px;
}

.fiado-reminder-item {
    margin-top: 12px;
}

.fiado-reminder-line {
    display: flex;
    align-items: flex-start;
    gap: 8px;
}

.fiado-reminder .fiado-reminder-icon {
    flex: none;
    font-size: 20px;
    color: #8a5a00;
}

.fiado-reminder .fiado-reminder-icon-late {
    color: var(--f7-color-red);
}

.dark .fiado-reminder .fiado-reminder-icon-late {
    color: var(--ebk-dark-expense);
}

.dark .fiado-reminder .fiado-reminder-icon-due_today {
    color: var(--ebk-dark-amber);
}

.fiado-reminder-title {
    font-weight: 600;
    overflow-wrap: anywhere;
}

.fiado-reminder-amount {
    font-variant-numeric: tabular-nums;
}

.fiado-reminder-actions {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 8px;
    margin-top: 8px;
}

.fiado-reminder-actions .fiado-button.button {
    height: auto;
    min-height: 44px;
    text-transform: none;
}
</style>
