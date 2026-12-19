<template>
    <f7-page ptr @ptr:refresh="reload">
        <f7-navbar>
            <f7-nav-left :back-link="tt('Back')"></f7-nav-left>
            <f7-nav-title :title="tt('Installments')"></f7-nav-title>
        </f7-navbar>

        <f7-list strong inset dividers class="margin-vertical-half" :class="{ 'skeleton-text': loading && !plans.length }">
            <f7-list-item :title="tt('No installment purchases yet')" v-if="!loading && !plans.length"></f7-list-item>
            <f7-list-item class="finance-progress-item" :key="plan.id" v-for="plan in plans" :title="plan.description">
                <template #media>
                    <ItemIcon :icon-type="getCategoryIconType(getCategory(plan.categoryId)?.iconType)"
                              :icon-id="getCategory(plan.categoryId)?.icon ?? ''" :color="getCategory(plan.categoryId)?.color"
                              v-if="getCategory(plan.categoryId)?.icon" />
                    <f7-icon f7="calendar_badge_plus" v-else></f7-icon>
                </template>
                <template #after>
                    <span>{{ plan.progress?.paid ?? 0 }}/{{ plan.count }}</span>
                </template>
                <template #footer>
                    <div>{{ getAccountName(plan.accountId) }} · {{ tt('Total') }} {{ formatCents(plan.totalAmount, currencyOf(plan.accountId)) }}</div>
                    <f7-progressbar class="margin-top-half" :progress="plan.progress?.percent ?? 0" />
                    <div class="margin-top-half" v-if="plan.progress?.nextNumber">
                        {{ tt('Next installment') }}: {{ plan.progress.nextNumber }}/{{ plan.count }} · {{ formatCents(plan.progress.nextAmount ?? 0, currencyOf(plan.accountId)) }} · {{ formatDate(plan.progress.nextDueUnixTime) }}
                    </div>
                    <div class="margin-top-half text-color-green" v-else>{{ tt('Fully paid') }}</div>
                    <div>{{ tt('Remaining') }}: {{ formatCents(plan.progress?.remaining ?? 0, currencyOf(plan.accountId)) }}</div>
                </template>
            </f7-list-item>
        </f7-list>

        <f7-block class="margin-vertical-half">
            <f7-button large round tonal :class="{ disabled: loading || submitting }" @click="generateNow">{{ tt('Post due installments now') }}</f7-button>
        </f7-block>
        <f7-block class="margin-vertical-half text-color-gray">{{ tt('installmentsPageHint') }}</f7-block>
    </f7-page>
</template>

<script setup lang="ts">
import { ref } from 'vue';

import { useMobileFinancePage } from './financePageHelpers.ts';

import { useAccountsStore } from '@/stores/account.ts';
import { useTransactionCategoriesStore } from '@/stores/transactionCategory.ts';
import { useTransactionsStore } from '@/stores/transaction.ts';
import { useOverviewStore } from '@/stores/overview.ts';
import { useStatisticsStore } from '@/stores/statistics.ts';

import type { TransactionCategory } from '@/models/transaction_category.ts';
import type { InstallmentPlanResponse } from '@/models/finance_installment.ts';

import services from '@/lib/services.ts';
import { getCategoryIconType } from '@/lib/icon.ts';

const { tt, showToast, currencyOf, formatCents, formatDate, getAccountName, handleError } = useMobileFinancePage();

const accountsStore = useAccountsStore();
const categoriesStore = useTransactionCategoriesStore();
const transactionsStore = useTransactionsStore();
const overviewStore = useOverviewStore();
const statisticsStore = useStatisticsStore();

const loading = ref<boolean>(true);
const submitting = ref<boolean>(false);
const plans = ref<InstallmentPlanResponse[]>([]);

function getCategory(categoryId: string): TransactionCategory | undefined {
    return categoriesStore.allTransactionCategoriesMap[categoryId];
}

function reload(done?: () => void): Promise<void> {
    loading.value = true;

    return Promise.all([
        accountsStore.loadAllAccounts({ force: false }),
        categoriesStore.loadAllCategories({ force: false }),
        services.getAllInstallmentPlans()
    ]).then(([, , response]) => {
        plans.value = response.data?.result ?? [];
    }).catch(error => {
        handleError(error, 'Unable to retrieve installment purchases');
    }).finally(() => {
        loading.value = false;
        done?.();
    });
}

function generateNow(): void {
    submitting.value = true;

    services.generateDueInstallments().then(response => {
        const created = response.data?.result?.created ?? 0;
        const failed = response.data?.result?.failed ?? 0;

        showToast(failed > 0 ? tt('format.misc.installmentsFailed', { count: failed }) : tt('format.misc.installmentsPosted', { count: created }), 3000);

        if (created > 0) {
            accountsStore.updateAccountListInvalidState(true);
            transactionsStore.updateTransactionListInvalidState(true);
            overviewStore.updateTransactionOverviewInvalidState(true);
            statisticsStore.updateTransactionStatisticsInvalidState(true);
        }

        return reload();
    }).catch(error => {
        handleError(error, 'Unable to post due installments');
    }).finally(() => {
        submitting.value = false;
    });
}

reload();
</script>
