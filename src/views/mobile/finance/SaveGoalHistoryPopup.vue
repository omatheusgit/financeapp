<template>
    <f7-popup class="save-goal-history" push swipe-to-close :opened="opened" @popup:closed="opened = false">
        <f7-page>
            <f7-navbar>
                <f7-nav-left><f7-link popup-close :text="tt('Close')"></f7-link></f7-nav-left>
                <f7-nav-title :title="tt('Linked transactions')"></f7-nav-title>
            </f7-navbar>
            <f7-block class="text-color-gray">{{ goal?.name }}</f7-block>
            <f7-block class="text-align-center" v-if="loading">{{ tt('Loading...') }}</f7-block>
            <f7-block class="text-color-gray" v-else-if="contributions.length < 1">{{ tt('No linked transactions yet') }}</f7-block>
            <template v-else>
                <f7-block-title>{{ tt('Contributions by month') }}</f7-block-title>
                <f7-list strong inset dividers>
                    <f7-list-item :key="row.month" :title="formatMonthKey(row.month)" v-for="row in months">
                        <template #after><span :class="row.total < 0 ? 'finance-text-over' : ''">{{ formatCents(row.total, goal?.currency) }}</span></template>
                    </f7-list-item>
                </f7-list>
                <f7-list strong inset dividers>
                    <f7-list-item :key="item.id" :title="getTitle(item)" :footer="getSubtitle(item)" v-for="item in contributions">
                        <template #after>
                            <span :class="item.amount < 0 ? 'finance-text-over' : ''">{{ formatCents(item.amount, goal?.currency) }}</span>
                            <f7-link class="save-history-remove" color="red" :text="tt('Remove')" @click="remove(item)"></f7-link>
                        </template>
                    </f7-list-item>
                </f7-list>
            </template>
        </f7-page>
    </f7-popup>
</template>

<script setup lang="ts">
import { useSaveGoalHistory } from '@/views/base/finance/save/goalHistory.ts';
import { useMobileSaveUi } from './financePageHelpers.ts';

const emit = defineEmits<{ changed: [] }>();
const ui = useMobileSaveUi();
const { tt, formatCents } = ui;
const { opened, loading, goal, contributions, months, formatMonthKey, getTitle, getSubtitle, remove, open } = useSaveGoalHistory(ui, emit);

defineExpose({ open });
</script>

<style>
.save-history-remove {
    min-height: 44px;
    margin-inline-start: 12px;
}
</style>
