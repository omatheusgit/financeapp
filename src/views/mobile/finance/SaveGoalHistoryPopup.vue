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
import { ref, computed } from 'vue';

import { useMobileFinancePage } from './financePageHelpers.ts';
import { useAccountsStore } from '@/stores/account.ts';

import type { GoalResponse, GoalContributionResponse } from '@/models/finance_goal.ts';

import services from '@/lib/services.ts';
import { groupContributionsByMonth } from '@/lib/finance/goals.ts';

const emit = defineEmits<{ changed: [] }>();

const { tt, formatCents, formatDate, handleError } = useMobileFinancePage();
const accountsStore = useAccountsStore();

const opened = ref<boolean>(false);
const loading = ref<boolean>(false);
const goal = ref<GoalResponse | null>(null);
const contributions = ref<GoalContributionResponse[]>([]);
const months = computed(() => groupContributionsByMonth(contributions.value));

function formatMonthKey(month: string): string {
    const [year, monthNumber] = month.split('-');
    return `${monthNumber}/${year}`;
}

function getTitle(item: GoalContributionResponse): string {
    if (item.transactionFound) {
        return item.comment || formatDate(item.transactionTime);
    }

    if (item.accountId && item.accountId !== '0') {
        return accountsStore.allAccountsMap[item.accountId]?.name ?? '';
    }

    return tt('Transaction not found');
}

function getSubtitle(item: GoalContributionResponse): string {
    const parts: string[] = [formatDate(item.transactionFound ? item.transactionTime : item.createdUnixTime)];

    if (item.transactionFound && item.accountId && item.accountId !== '0') {
        parts.push(accountsStore.allAccountsMap[item.accountId]?.name ?? '');
    }

    return parts.filter(Boolean).join(' · ');
}

function load(target: GoalResponse): Promise<void> {
    loading.value = true;

    return services.getGoalContributions({ goalId: target.id }).then(response => {
        contributions.value = response.data?.result ?? [];
    }).catch(error => {
        handleError(error, 'Unable to retrieve linked transactions');
    }).finally(() => {
        loading.value = false;
    });
}

function open(target: GoalResponse): void {
    goal.value = target;
    contributions.value = [];
    opened.value = true;
    load(target);
}

function remove(item: GoalContributionResponse): void {
    const target = goal.value;

    if (!target) {
        return;
    }

    services.deleteGoalContribution({ id: item.id }).then(() => {
        emit('changed');
        return load(target);
    }).catch(error => {
        handleError(error, 'Unable to remove linked transaction');
    });
}

defineExpose({ open });
</script>

<style>
.save-history-remove {
    min-height: 44px;
    margin-inline-start: 12px;
}
</style>
