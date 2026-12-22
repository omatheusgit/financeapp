<template>
    <f7-page ptr @ptr:refresh="reload">
        <f7-navbar>
            <f7-nav-left :back-link="tt('Back')"><f7-link icon-f7="house" href="/" reload-all :aria-label="tt('Home')" class="margin-left-half"></f7-link></f7-nav-left>
            <f7-nav-title :title="tt('Bills and statements')"></f7-nav-title>
        </f7-navbar>

        <f7-block class="finance-month-switcher margin-vertical-half">
            <f7-link icon-f7="chevron_left" :aria-label="tt('Previous month')" @click="changeMonth(-1)"></f7-link>
            <span class="finance-month-label">{{ monthLabel }}</span>
            <f7-link icon-f7="chevron_right" :aria-label="tt('Next month')" @click="changeMonth(1)"></f7-link>
        </f7-block>

        <f7-block class="margin-vertical-half">
            <BillsSummary :summary="summary" />
        </f7-block>

        <f7-block class="bills-toggle-row margin-vertical-half">
            <BillsViewToggle v-model="viewMode" />
        </f7-block>

        <f7-block class="margin-vertical-half">
            <f7-button small tonal :class="{ disabled: loading }" @click="addToCalendar">{{ tt('Add due dates to calendar') }}</f7-button>
        </f7-block>

        <template v-if="viewMode === 'calendar'">
            <f7-block class="margin-vertical-half">
                <BillsCalendar :year="year" :month="month" :first-day-of-week="firstDayOfWeek"
                               :items-by-day="itemsByDay" :selected-day="selectedDay" :today-day="todayDay"
                               @select="selectedDay = $event" />
            </f7-block>
            <f7-block strong inset class="margin-vertical-half">
                <BillsDayItems :year="year" :month="month" :day="selectedDay" :items="selectedItems">
                    <template #action="{ item }">
                        <f7-toggle :key="`${item.key}-${toggleResetCount}`" :checked="item.paid" :disabled="submitting" :aria-label="tt('Paid?')"
                                   v-if="item.kind === 'bill' || item.kind === 'statement'"
                                   @toggle:change="toggleItemPaid(item, $event)"></f7-toggle>
                    </template>
                </BillsDayItems>
            </f7-block>
        </template>

        <f7-block-title>{{ tt('Credit card statements') }}</f7-block-title>
        <f7-block class="margin-vertical-half" :class="{ 'skeleton-text': loading && !cards.length }">
            <EmptyState class="finance-empty-state" illustration="wallet" :title="tt('No credit card accounts yet')" :hint="tt('emptyStateCardsHint')" v-if="!loading && !cards.length" />
            <div class="bills-card-stack" v-if="cards.length">
                <BillsCardBlock :key="card.accountId" v-for="card in cards" :card="card" :account="getAccount(card.accountId)">
                    <template #actions v-if="card.statement">
                        <f7-button small round outline :class="{ disabled: submitting }" @click="openStatementCheck(card)">{{ tt('Check statement PDF') }}</f7-button>
                        <f7-button small round tonal :class="{ disabled: submitting }" v-if="card.statement.status !== 'paid'"
                                   @click="openPayment(card)">{{ tt('Pay statement') }}</f7-button>
                        <f7-button small round outline :class="{ disabled: submitting }" v-else
                                   @click="unmarkCardPaid(card)">{{ tt('Unmark as paid') }}</f7-button>
                    </template>
                </BillsCardBlock>
            </div>
        </f7-block>

        <template v-if="viewMode === 'list'">
        <f7-block-title>{{ tt('Fixed bills') }}</f7-block-title>
        <f7-list strong inset dividers class="margin-vertical-half" :class="{ 'skeleton-text': loading && !occurrences.length }">
            <f7-list-item v-if="!loading && !occurrences.length">
                <template #inner>
                    <EmptyState class="finance-empty-state" illustration="calendar" :title="tt('No fixed bills this month')" :hint="tt('emptyStateBillsHint')" />
                </template>
            </f7-list-item>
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

        </template>

        <f7-block class="margin-vertical-half text-color-gray finance-page-hint">{{ tt('billsPageHint') }}</f7-block>

        <f7-popup push swipe-to-close :opened="showStatementCheck" @popup:closed="showStatementCheck = false">
            <f7-page>
                <f7-navbar>
                    <f7-nav-left><f7-link popup-close :text="tt('Close')"></f7-link></f7-nav-left>
                    <f7-nav-title :title="tt('Check statement PDF')"></f7-nav-title>
                </f7-navbar>
                <f7-block-title v-if="statementCheckCard">{{ statementCheckCard.name }} · {{ String(month).padStart(2, '0') }}/{{ year }}</f7-block-title>
                <f7-block>
                    <StatementCheckPanel v-if="statementCheckCard" :account-id="statementCheckCard.accountId"
                                         :currency="statementCheckCard.currency" :year="year" :month="month"
                                         @error="handleError($event, 'Unable to check the statement')" />
                </f7-block>
            </f7-page>
        </f7-popup>

        <f7-popup push swipe-to-close :opened="showPayment" @popup:closed="showPayment = false">
            <f7-page>
                <f7-navbar>
                    <f7-nav-left><f7-link popup-close :text="tt('Cancel')"></f7-link></f7-nav-left>
                    <f7-nav-title :title="tt('Pay statement')"></f7-nav-title>
                    <f7-nav-right>
                        <f7-link :class="{ disabled: !canPay || submitting }" :text="tt('Save')" @click="payStatement"></f7-link>
                    </f7-nav-right>
                </f7-navbar>
                <f7-block-title>{{ payment.cardName }} · {{ payment.reference }}</f7-block-title>
                <f7-list strong inset dividers>
                    <f7-list-input type="text" inputmode="decimal" :label="tt('Amount paid')"
                                   :value="payment.amountText" @input="payment.amountText = $event.target.value" />
                    <f7-list-input type="date" :label="tt('Payment date')"
                                   :value="payment.date" @input="payment.date = $event.target.value" />
                    <f7-list-item :title="tt('Create the transfer')">
                        <template #after>
                            <f7-toggle :checked="payment.createTransfer" @toggle:change="payment.createTransfer = $event"></f7-toggle>
                        </template>
                    </f7-list-item>
                    <f7-list-input type="select" :label="tt('Pay with account')" v-if="payment.createTransfer && paymentSources.length"
                                   :value="payment.sourceAccountId" @change="payment.sourceAccountId = $event.target.value">
                        <option :key="source.id" :value="source.id" v-for="source in paymentSources">{{ source.name }}</option>
                    </f7-list-input>
                    <f7-list-item :title="tt('No account in this currency')" v-if="payment.createTransfer && !paymentSources.length"></f7-list-item>
                </f7-list>
                <f7-block class="text-color-gray" v-if="payment.createTransfer">{{ tt('cardPaymentTransferHint') }}</f7-block>
            </f7-page>
        </f7-popup>
    </f7-page>
</template>

<script setup lang="ts">
import EmptyState from '@/components/common/EmptyState.vue';
import StatementCheckPanel from '@/components/common/StatementCheckPanel.vue';
import BillsCalendar from '@/components/common/BillsCalendar.vue';
import BillsCardBlock from '@/components/common/BillsCardBlock.vue';
import BillsDayItems from '@/components/common/BillsDayItems.vue';
import BillsSummary from '@/components/common/BillsSummary.vue';
import BillsViewToggle from '@/components/common/BillsViewToggle.vue';
import { ref, computed, watch } from 'vue';

import { useMobileFinancePage } from './financePageHelpers.ts';

import { useAccountsStore } from '@/stores/account.ts';
import { useTransactionCategoriesStore } from '@/stores/transactionCategory.ts';
import { useTransactionsStore } from '@/stores/transaction.ts';
import { useOverviewStore } from '@/stores/overview.ts';
import { useStatisticsStore } from '@/stores/statistics.ts';
import { useUserStore } from '@/stores/user.ts';

import { TRANSACTION_MAX_AMOUNT } from '@/consts/transaction.ts';

import type { Account } from '@/models/account.ts';
import type { TransactionCategory } from '@/models/transaction_category.ts';
import type { CardResponse, CardStatementResponse, RecurringBillOccurrenceResponse } from '@/models/finance_bills.ts';

import type { InstallmentPlanResponse } from '@/models/finance_installment.ts';

import services from '@/lib/services.ts';
import { downloadDueDatesCalendar } from '@/lib/finance_ics_download.ts';
import {
    buildCalendarItems,
    groupItemsByDay,
    readBillsViewMode,
    saveBillsViewMode,
    summarizeBills,
    type BillsCalendarItem,
    type BillsViewMode
} from '@/lib/bills_calendar.ts';
import { getCategoryIconType } from '@/lib/icon.ts';
import { getCurrentDateTime, getCurrentUnixTime } from '@/lib/datetime.ts';
import { parseAmountTextToCents } from '@/lib/finance_amount_text.ts';
import {
    CARD_PAYMENT_LAST_SOURCE_KEY,
    getCardPaymentSourceAccounts,
    pickCardPaymentSourceAccount,
    toDateInputValue,
    getCardPaymentUnixTime
} from '@/lib/finance/cardPayment.ts';

interface PaymentForm {
    accountId: string;
    cardName: string;
    currency: string;
    year: number;
    month: number;
    reference: string;
    amountText: string;
    date: string;
    sourceAccountId: string;
    createTransfer: boolean;
}

const { tt, showToast, year, month, monthLabel, shiftMonth, currencyOf, formatCents, formatDate, handleError } = useMobileFinancePage();

const accountsStore = useAccountsStore();
const categoriesStore = useTransactionCategoriesStore();
const transactionsStore = useTransactionsStore();
const overviewStore = useOverviewStore();
const statisticsStore = useStatisticsStore();
const userStore = useUserStore();

const loading = ref<boolean>(true);
const submitting = ref<boolean>(false);
const cards = ref<CardResponse[]>([]);
const occurrences = ref<RecurringBillOccurrenceResponse[]>([]);
const plans = ref<InstallmentPlanResponse[]>([]);
const viewMode = ref<BillsViewMode>(readBillsViewMode());
const selectedDay = ref<number | null>(null);
const toggleResetCount = ref<number>(0); // re-creates the toggles so a failed change shows the saved state

const showPayment = ref<boolean>(false);
const showStatementCheck = ref<boolean>(false);
const statementCheckCard = ref<CardResponse | null>(null);
const payment = ref<PaymentForm>({ accountId: '', cardName: '', currency: '', year: 0, month: 0, reference: '', amountText: '', date: '', sourceAccountId: '', createTransfer: true });

const paymentSources = computed(() => getCardPaymentSourceAccounts(accountsStore.allVisiblePlainAccounts, payment.value.currency));
const paymentCents = computed<number | null>(() => parseAmountTextToCents(payment.value.amountText));
const canPay = computed<boolean>(() => {
    const p = payment.value;
    const amount = paymentCents.value;

    if (amount === null || amount > TRANSACTION_MAX_AMOUNT || !getCardPaymentUnixTime(p.date)) {
        return false;
    }

    return !p.createTransfer || (amount > 0 && !!p.sourceAccountId);
});

const firstDayOfWeek = computed<number>(() => userStore.currentUserFirstDayOfWeek);
const calendarItems = computed<BillsCalendarItem[]>(() => buildCalendarItems(occurrences.value, cards.value, plans.value, accountId => currencyOf(accountId)));
const itemsByDay = computed(() => groupItemsByDay(calendarItems.value, year.value, month.value));
const summary = computed(() => summarizeBills(calendarItems.value, year.value, month.value));
const selectedItems = computed<BillsCalendarItem[]>(() => (selectedDay.value ? itemsByDay.value[selectedDay.value] : undefined) ?? []);
const todayDay = computed<number | null>(() => {
    const now = getCurrentDateTime();
    return now.getGregorianCalendarYear() === year.value && now.getGregorianCalendarMonth() === month.value ? now.getGregorianCalendarDay() : null;
});

watch(viewMode, mode => saveBillsViewMode(mode));

// Today when it is in the month, otherwise the first day that has something due.
function pickDefaultDay(): void {
    const days = Object.keys(itemsByDay.value).map(Number).sort((a, b) => a - b);
    selectedDay.value = todayDay.value ?? days[0] ?? null;
}

function toggleItemPaid(item: BillsCalendarItem, paid: boolean): void {
    if (item.kind === 'bill') {
        const occ = occurrences.value.find(o => o.id === item.refId);

        if (occ) {
            toggleBillPaid(occ, paid);
        }
    } else if (item.kind === 'statement') {
        const card = cards.value.find(c => c.accountId === item.refId);

        if (!card?.statement || paid === (card.statement.status === 'paid')) {
            return;
        }

        // Paying opens the payment form; the toggle is re-created so it shows the saved state.
        toggleResetCount.value++;

        if (paid) {
            openPayment(card);
        } else {
            unmarkCardPaid(card);
        }
    }
}

const unpaidTotal = computed<number>(() => occurrences.value.filter(occ => !occ.paid).reduce((sum, occ) => sum + occ.expectedAmount, 0));

function getAccount(accountId: string): Account | undefined {
    return accountsStore.allAccountsMap[accountId];
}

function getCategory(categoryId: string): TransactionCategory | undefined {
    return categoriesStore.allTransactionCategoriesMap[categoryId];
}

function addToCalendar(): void {
    downloadDueDatesCalendar(cards.value, {
        bill: name => tt('format.misc.calendarBill', { name }),
        statement: name => tt('format.misc.calendarStatement', { name })
    }).then(added => {
        showToast(added ? 'Calendar file downloaded' : 'There are no fixed bills or cards to add');
    }).catch(error => {
        handleError(error, 'Unable to retrieve bills and statements');
    });
}

function reload(done?: () => void): void {
    loading.value = true;
    const requested = { year: year.value, month: month.value };

    Promise.all([
        accountsStore.loadAllAccounts({ force: false }),
        categoriesStore.loadAllCategories({ force: false }),
        services.getFinanceCards(requested),
        services.getRecurringBillOccurrences(requested),
        services.getAllInstallmentPlans().then(response => response.data?.result ?? []).catch(() => [] as InstallmentPlanResponse[])
    ]).then(([, , cardsResponse, occurrencesResponse, plansResponse]) => {
        if (requested.year !== year.value || requested.month !== month.value) {
            return;
        }

        cards.value = cardsResponse.data?.result ?? [];
        occurrences.value = occurrencesResponse.data?.result ?? [];
        plans.value = plansResponse;
        pickDefaultDay();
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

function readLastPaymentSource(): string | null {
    try {
        return localStorage.getItem(CARD_PAYMENT_LAST_SOURCE_KEY);
    } catch {
        return null;
    }
}

function rememberPaymentSource(accountId: string): void {
    try {
        localStorage.setItem(CARD_PAYMENT_LAST_SOURCE_KEY, accountId);
    } catch {
        // storage unavailable: the choice is just not remembered
    }
}

function invalidateLedgerStores(): void {
    accountsStore.updateAccountListInvalidState(true);
    transactionsStore.updateTransactionListInvalidState(true);
    overviewStore.updateTransactionOverviewInvalidState(true);
    statisticsStore.updateTransactionStatisticsInvalidState(true);
}

function replaceCardStatement(accountId: string, statement: CardStatementResponse): void {
    cards.value = cards.value.map(card => card.accountId === accountId ? { ...card, statement } : card);
}

function openStatementCheck(card: CardResponse): void {
    statementCheckCard.value = card;
    showStatementCheck.value = true;
}

function openPayment(card: CardResponse): void {
    const statement = card.statement;

    if (!statement) {
        return;
    }

    const sources = getCardPaymentSourceAccounts(accountsStore.allVisiblePlainAccounts, card.currency);
    const amount = Math.max(statement.amount, 0);

    payment.value = {
        accountId: card.accountId,
        cardName: card.name,
        currency: card.currency,
        year: statement.year,
        month: statement.month,
        reference: `${String(statement.month).padStart(2, '0')}/${statement.year}`,
        amountText: (amount / 100).toFixed(2).replace('.', ','),
        date: toDateInputValue(new Date()),
        sourceAccountId: pickCardPaymentSourceAccount(sources, readLastPaymentSource()),
        createTransfer: true
    };
    showPayment.value = true;
}

function payStatement(): void {
    const p = payment.value;
    const amount = paymentCents.value;

    if (!canPay.value || amount === null) {
        return;
    }

    submitting.value = true;

    services.markFinanceCardStatementPaid({
        accountId: p.accountId,
        year: p.year,
        month: p.month,
        paidAmount: amount,
        paidUnixTime: getCardPaymentUnixTime(p.date),
        createTransfer: p.createTransfer,
        sourceAccountId: p.createTransfer ? p.sourceAccountId : undefined
    }).then(response => {
        if (response.data?.result) {
            replaceCardStatement(p.accountId, response.data.result);
        }

        if (p.createTransfer) {
            rememberPaymentSource(p.sourceAccountId);
            invalidateLedgerStores();
            showToast('Statement paid and transfer created');
        }

        showPayment.value = false;
    }).catch(error => {
        handleError(error, 'Unable to update the statement');
    }).finally(() => {
        submitting.value = false;
    });
}

function unmarkCardPaid(card: CardResponse): void {
    const statement = card.statement;

    if (!statement) {
        return;
    }

    const hadTransfer = statement.paymentTransferCreated;
    submitting.value = true;

    services.unmarkFinanceCardStatementPaid({ accountId: card.accountId, year: statement.year, month: statement.month }).then(response => {
        if (response.data?.result) {
            replaceCardStatement(card.accountId, response.data.result);
        }

        if (hadTransfer) {
            invalidateLedgerStores();
        }
    }).catch(error => {
        handleError(error, 'Unable to update the statement');
    }).finally(() => {
        submitting.value = false;
    });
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
