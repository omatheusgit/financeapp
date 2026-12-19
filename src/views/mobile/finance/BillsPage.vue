<template>
    <f7-page ptr @ptr:refresh="reload">
        <f7-navbar>
            <f7-nav-left :back-link="tt('Back')"></f7-nav-left>
            <f7-nav-title :title="tt('Bills and statements')"></f7-nav-title>
        </f7-navbar>

        <f7-block class="finance-month-switcher margin-vertical-half">
            <f7-link icon-f7="chevron_left" :aria-label="tt('Previous month')" @click="changeMonth(-1)"></f7-link>
            <span class="finance-month-label">{{ monthLabel }}</span>
            <f7-link icon-f7="chevron_right" :aria-label="tt('Next month')" @click="changeMonth(1)"></f7-link>
        </f7-block>

        <f7-block-title>{{ tt('Credit card statements') }}</f7-block-title>
        <f7-list strong inset dividers class="margin-vertical-half" :class="{ 'skeleton-text': loading && !cards.length }">
            <f7-list-item :title="tt('No credit card accounts yet')" v-if="!loading && !cards.length"></f7-list-item>
            <f7-list-item :key="card.accountId" v-for="card in cards" :title="card.name">
                <template #media>
                    <ItemIcon :icon-type="getAccountIconType(getAccount(card.accountId)?.iconType)"
                              :icon-id="getAccount(card.accountId)?.icon ?? ''" :color="getAccount(card.accountId)?.color" />
                </template>
                <template #after v-if="card.statement">
                    <div class="text-align-right">
                        <div>{{ formatCents(card.statement.amount, card.currency) }}</div>
                        <small :class="statementClass(card.statement)">{{ statementText(card.statement) }}</small>
                    </div>
                </template>
                <template #footer>
                    <span v-if="card.statement">{{ tt('Due date') }} {{ formatDate(card.statement.dueUnixTime) }}</span>
                    <span v-else>{{ tt('Set the closing and due day to see the statement') }}</span>
                </template>
            </f7-list-item>
        </f7-list>

        <f7-block-title>{{ tt('Fixed bills') }}</f7-block-title>
        <f7-list strong inset dividers class="margin-vertical-half" :class="{ 'skeleton-text': loading && !occurrences.length }">
            <f7-list-item :title="tt('No fixed bills this month')" v-if="!loading && !occurrences.length"></f7-list-item>
            <f7-list-item :key="occ.id" v-for="occ in occurrences" :title="occ.name">
                <template #media>
                    <ItemIcon :icon-type="getCategoryIconType(getCategory(occ.categoryId)?.iconType)"
                              :icon-id="getCategory(occ.categoryId)?.icon ?? ''" :color="getCategory(occ.categoryId)?.color"
                              v-if="getCategory(occ.categoryId)?.icon" />
                    <f7-icon f7="doc_text" v-else></f7-icon>
                </template>
                <template #footer>
                    <span>{{ formatCents(occ.paid ? occ.paidAmount : occ.expectedAmount, currencyOf(occ.accountId)) }} · {{ tt('Due date') }} {{ formatDate(occ.dueUnixTime) }}</span>
                    <span class="finance-text-over" v-if="!occ.paid && occ.overdue"> · {{ tt('Overdue') }}</span>
                </template>
                <template #after>
                    <f7-toggle :key="`${occ.id}-${toggleResetCount}`" :checked="occ.paid" :disabled="submitting" :aria-label="tt('Paid?')"
                               @toggle:change="toggleBillPaid(occ, $event)"></f7-toggle>
                </template>
            </f7-list-item>
            <f7-list-item :title="tt('To pay')" :after="formatCents(unpaidTotal)" v-if="occurrences.length"></f7-list-item>
        </f7-list>

        <f7-block class="margin-vertical-half text-color-gray">{{ tt('billsPageHint') }}</f7-block>
    </f7-page>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue';

import { useMobileFinancePage } from './financePageHelpers.ts';

import { useAccountsStore } from '@/stores/account.ts';
import { useTransactionCategoriesStore } from '@/stores/transactionCategory.ts';

import type { Account } from '@/models/account.ts';
import type { TransactionCategory } from '@/models/transaction_category.ts';
import type { CardResponse, CardStatementResponse, RecurringBillOccurrenceResponse } from '@/models/finance_bills.ts';

import services from '@/lib/services.ts';
import { getAccountIconType, getCategoryIconType } from '@/lib/icon.ts';
import { getCurrentUnixTime } from '@/lib/datetime.ts';

const { tt, year, month, monthLabel, shiftMonth, currencyOf, formatCents, formatDate, handleError } = useMobileFinancePage();

const accountsStore = useAccountsStore();
const categoriesStore = useTransactionCategoriesStore();

const loading = ref<boolean>(true);
const submitting = ref<boolean>(false);
const cards = ref<CardResponse[]>([]);
const occurrences = ref<RecurringBillOccurrenceResponse[]>([]);
const toggleResetCount = ref<number>(0); // re-creates the toggles so a failed change shows the saved state

const unpaidTotal = computed<number>(() => occurrences.value.filter(occ => !occ.paid).reduce((sum, occ) => sum + occ.expectedAmount, 0));

function getAccount(accountId: string): Account | undefined {
    return accountsStore.allAccountsMap[accountId];
}

function getCategory(categoryId: string): TransactionCategory | undefined {
    return categoriesStore.allTransactionCategoriesMap[categoryId];
}

function statementText(statement: CardStatementResponse): string {
    if (statement.status === 'paid') {
        return tt('Statement paid');
    } else if (statement.overdue) {
        return tt('Overdue');
    } else if (statement.status === 'closed') {
        return tt('Statement closed');
    }

    return tt('Statement open');
}

function statementClass(statement: CardStatementResponse): string {
    if (statement.status === 'paid') {
        return 'finance-text-ok';
    } else if (statement.overdue) {
        return 'finance-text-over';
    } else if (statement.status === 'closed') {
        return 'finance-text-warning';
    }

    return 'text-color-gray';
}

function reload(done?: () => void): void {
    loading.value = true;
    const requested = { year: year.value, month: month.value };

    Promise.all([
        accountsStore.loadAllAccounts({ force: false }),
        categoriesStore.loadAllCategories({ force: false }),
        services.getFinanceCards(requested),
        services.getRecurringBillOccurrences(requested)
    ]).then(([, , cardsResponse, occurrencesResponse]) => {
        if (requested.year !== year.value || requested.month !== month.value) {
            return;
        }

        cards.value = cardsResponse.data?.result ?? [];
        occurrences.value = occurrencesResponse.data?.result ?? [];
    }).catch(error => {
        handleError(error, 'Unable to retrieve bills and statements');
    }).finally(() => {
        loading.value = false;
        done?.();
    });
}

function changeMonth(delta: number): void {
    shiftMonth(delta);
    reload();
}

function toggleBillPaid(occ: RecurringBillOccurrenceResponse, paid: boolean): void {
    if (paid === occ.paid) {
        return;
    }

    const request = paid
        ? services.markRecurringBillPaid({ id: occ.id, paidAmount: occ.expectedAmount, paidUnixTime: getCurrentUnixTime() })
        : services.unmarkRecurringBillPaid({ id: occ.id });

    submitting.value = true;

    request.then(response => {
        const updated = response.data?.result;

        if (updated) {
            occurrences.value = occurrences.value.map(item => item.id === updated.id ? updated : item);
        }
    }).catch(error => {
        handleError(error, 'Unable to update the bill');
        toggleResetCount.value++;
    }).finally(() => {
        submitting.value = false;
    });
}

reload();
</script>
