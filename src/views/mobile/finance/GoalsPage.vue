<template>
    <f7-page ptr @ptr:refresh="reload">
        <f7-navbar>
            <f7-nav-left :back-link="tt('Back')"></f7-nav-left>
            <f7-nav-title :title="tt('Goals')"></f7-nav-title>
        </f7-navbar>

        <f7-list strong inset dividers class="margin-vertical-half" :class="{ 'skeleton-text': loading && !visibleGoals.length }">
            <f7-list-item :title="tt('No goals yet')" v-if="!loading && !visibleGoals.length"></f7-list-item>
            <f7-list-item class="finance-progress-item" :key="goal.id" v-for="goal in visibleGoals" :title="goal.name">
                <template #media>
                    <ItemIcon icon-type="account" :icon-id="goal.icon" :color="goal.color || DEFAULT_ACCOUNT_COLOR" />
                </template>
                <template #after>
                    <span>{{ formatPercentToLocalizedNumerals(goal.progress?.percent ?? 0, 0, '<1') }}</span>
                </template>
                <template #footer>
                    <div>{{ tt('Saved') }} {{ formatCents(goal.progress?.saved ?? 0, currencyOf(goal.accountId)) }} / {{ formatCents(goal.targetAmount, currencyOf(goal.accountId)) }}</div>
                    <f7-progressbar class="margin-top-half" :progress="Math.min(goal.progress?.percent ?? 0, 100)"
                                    :style="{ '--f7-progressbar-progress-color': goal.progress?.reached ? 'var(--f7-color-green)' : '' }" />
                    <div class="margin-top-half finance-text-ok" v-if="goal.progress?.reached">{{ tt('Goal reached') }}</div>
                    <div class="margin-top-half finance-text-over" v-else-if="goal.progress?.overdue">
                        {{ tt('format.misc.goalOverdue', { date: formatDate(goal.targetUnixTime) }) }}
                    </div>
                    <div class="margin-top-half" v-else-if="goal.progress?.hasTargetDate">
                        {{ tt('format.misc.goalMonthlyNeeded', { amount: formatCents(goal.progress.monthlyNeeded, currencyOf(goal.accountId)), date: formatDate(goal.targetUnixTime) }) }}
                        <span :class="goal.progress.onTrack ? 'finance-text-ok' : 'finance-text-warning'">· {{ goal.progress.onTrack ? tt('On track') : tt('Behind') }}</span>
                    </div>
                </template>
            </f7-list-item>
        </f7-list>

        <f7-block class="margin-vertical-half text-color-gray">{{ tt('goalsPageHint') }}</f7-block>
    </f7-page>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import { useMobileFinancePage } from './financePageHelpers.ts';

import { useAccountsStore } from '@/stores/account.ts';

import { DEFAULT_ACCOUNT_COLOR } from '@/consts/color.ts';
import type { GoalResponse } from '@/models/finance_goal.ts';

import services from '@/lib/services.ts';

const { formatPercentToLocalizedNumerals } = useI18n();
const { tt, currencyOf, formatCents, formatDate, handleError } = useMobileFinancePage();

const accountsStore = useAccountsStore();

const loading = ref<boolean>(true);
const goals = ref<GoalResponse[]>([]);

// Archived goals stay on the computer screen only; the phone shows what is in progress or done.
const visibleGoals = computed<GoalResponse[]>(() => goals.value.filter(goal => goal.status !== 'archived'));

function reload(done?: () => void): void {
    loading.value = true;

    Promise.all([
        accountsStore.loadAllAccounts({ force: false }),
        services.getAllGoals()
    ]).then(([, response]) => {
        goals.value = response.data?.result ?? [];
    }).catch(error => {
        handleError(error, 'Unable to retrieve goals');
    }).finally(() => {
        loading.value = false;
        done?.();
    });
}

reload();
</script>
