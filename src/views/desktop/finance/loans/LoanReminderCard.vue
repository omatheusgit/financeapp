<template>
    <!-- on the home: the wrapper is always here, so the grid can take its height off the rows -->
    <div ref="box" class="fiado-reminder-box">
        <v-card class="fiado-reminder" role="region" :aria-label="tt('loan.reminderTitle')" v-if="items.length">
            <div class="fiado-reminder__list">
                <div class="fiado-reminder__item" :key="item.loanId" v-for="item in items">
                    <v-icon class="fiado-reminder__icon" :class="`fiado-reminder__icon-${item.state}`" :icon="mdiBellRingOutline" size="20" />
                    <div class="fiado-reminder__text">
                        <div class="fiado-reminder__title">{{ getText(item) }}</div>
                        <div class="fiado-reminder__amount">{{ getAmount(item) }}</div>
                    </div>
                    <v-btn color="primary" variant="flat" rounded="pill" size="small"
                           @click="receiveDialog?.open(item.loan)">{{ tt('loan.received') }}</v-btn>
                    <v-btn color="primary" variant="tonal" rounded="pill" size="small"
                           @click="chargeDialog?.open(item.loan)">{{ tt('loan.charge') }}</v-btn>
                </div>
            </div>
            <v-btn class="fiado-reminder__all" variant="text" color="primary" size="small" to="/finance/third-party"
                   v-if="hasMore">{{ tt('loan.reminderSeeAll') }}</v-btn>
            <explain-tip :title="tt('loan.reminderTitle')" :text="tt('explain.fiadoReminder')" />
        </v-card>

        <loan-receive-dialog ref="receiveDialog" @changed="emit('received')" />
        <loan-charge-dialog ref="chargeDialog" />
    </div>
</template>

<script setup lang="ts">
import ExplainTip from '@/components/desktop/ExplainTip.vue';
import LoanReceiveDialog from './LoanReceiveDialog.vue';
import LoanChargeDialog from './LoanChargeDialog.vue';

import { onBeforeUnmount, onMounted, useTemplateRef } from 'vue';

import { useLoanUi } from './ui.ts';
import { useLoanReminder } from '@/views/base/finance/loans/loanReminder.ts';

import { mdiBellRingOutline } from '@mdi/js';

const emit = defineEmits<{
    received: [];
    resize: [height: number];
}>();

const ui = useLoanUi();
const { tt } = ui;
const { items, hasMore, reload, getText, getAmount } = useLoanReminder(ui);

const box = useTemplateRef<HTMLElement>('box');
const receiveDialog = useTemplateRef<InstanceType<typeof LoanReceiveDialog>>('receiveDialog');
const chargeDialog = useTemplateRef<InstanceType<typeof LoanChargeDialog>>('chargeDialog');

const observer = new ResizeObserver(() => emit('resize', box.value?.offsetHeight ?? 0));

onMounted(() => {
    if (box.value) {
        observer.observe(box.value);
    }

    reload();
});
onBeforeUnmount(() => observer.disconnect());

defineExpose({ reload });
</script>

<style scoped>
/* padding, not margin, so the measured height includes the gap to the grid */
.fiado-reminder-box:has(.fiado-reminder) {
    padding-block-end: 16px;
}

.fiado-reminder {
    display: flex;
    align-items: center;
    gap: 16px;
    padding: 8px 16px;
}

.fiado-reminder__list {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 420px), 1fr));
    gap: 8px 32px;
    flex: 1 1 auto;
    min-width: 0;
}

.fiado-reminder__item {
    display: flex;
    align-items: center;
    gap: 8px;
    min-width: 0;
}

.fiado-reminder__icon {
    flex: none;
    color: #8a5a00;
}

.fiado-reminder__icon-late {
    color: rgb(var(--v-theme-error));
}

.v-theme--dark .fiado-reminder__icon-due_today {
    color: var(--ebk-dark-amber);
}

.fiado-reminder__text {
    flex: 1 1 auto;
    min-width: 0;
    line-height: 1.3;
}

.fiado-reminder__title {
    font-size: 14px;
    font-weight: 600;
    overflow-wrap: anywhere;
}

.fiado-reminder__amount {
    font-size: 13px;
    font-variant-numeric: tabular-nums;
}

.fiado-reminder .v-btn {
    flex: none;
    text-transform: none;
    letter-spacing: 0;
}
</style>
