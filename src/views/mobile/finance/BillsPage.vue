<template>
    <f7-page ptr @ptr:refresh="reload">
        <f7-navbar>
            <f7-nav-left :back-link="tt('Back')"></f7-nav-left>
            <f7-nav-title :title="tt('Bills and statements')"></f7-nav-title>
            <f7-nav-right>
                <f7-link icon-f7="plus" :aria-label="tt('New fixed bill')" :class="{ disabled: loading }" @click="openBill()"></f7-link>
            </f7-nav-right>
        </f7-navbar>

        <section-tabs current="/finance/bills" />

        <template #fixed>
            <main-tab-bar active="plan" />
        </template>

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
                    <template #actions>
                        <template v-if="card.statement">
                            <f7-button small round outline :class="{ disabled: submitting }" @click="openStatementCheck(card)">{{ tt('Check statement PDF') }}</f7-button>
                            <f7-button small round tonal :class="{ disabled: submitting }" v-if="card.statement.status !== 'paid'"
                                       @click="openPayment(card)">{{ tt('Pay statement') }}</f7-button>
                            <f7-button small round outline :class="{ disabled: submitting }" v-else
                                       @click="unmarkCardPaid(card)">{{ tt('Unmark as paid') }}</f7-button>
                        </template>
                        <f7-button small round :outline="card.configured" :fill="!card.configured" :class="{ disabled: submitting }" @click="openCardDays(card)">
                            {{ card.configured ? tt('format.misc.cardDays', { closing: card.closingDay, due: card.dueDay }) : tt('Set days') }}
                        </f7-button>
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

        <template v-if="bills.length">
            <f7-block-title>{{ tt('All fixed bills') }}</f7-block-title>
            <f7-list strong inset dividers class="margin-vertical-half">
                <f7-list-item link="#" no-chevron :key="bill.id" v-for="bill in bills" :title="bill.name"
                              :footer="tt('format.misc.dueDayNumber', { day: bill.dueDay }) + (bill.active ? '' : ' · ' + tt('Inactive'))"
                              :after="formatCents(bill.expectedAmount, currencyOf(bill.accountId))"
                              @click="openBill(bill)"></f7-list-item>
            </f7-list>
        </template>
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

        <f7-popup push swipe-to-close :opened="showBill" @popup:closed="showBill = false">
            <f7-page>
                <f7-navbar>
                    <f7-nav-left><f7-link popup-close :text="tt('Cancel')"></f7-link></f7-nav-left>
                    <f7-nav-title :title="billForm.id ? tt('Edit fixed bill') : tt('New fixed bill')"></f7-nav-title>
                    <f7-nav-right>
                        <f7-link :class="{ disabled: !canSaveBillForm(billForm) || !billAmountValid || submitting }" :text="tt('Save')" @click="saveBill"></f7-link>
                    </f7-nav-right>
                </f7-navbar>
                <f7-list strong inset dividers>
                    <f7-list-input type="text" :label="tt('Name')" :placeholder="tt('e.g. Rent')"
                                   :value="billForm.name" @input="billForm.name = $event.target.value" />
                    <f7-list-input type="text" inputmode="decimal" :label="tt('Expected amount')" placeholder="0,00"
                                   :value="billAmountText" @input="billAmountText = $event.target.value" />
                    <f7-list-input type="number" min="1" max="31" :label="tt('Due day')"
                                   :value="billForm.dueDay" @input="billForm.dueDay = Number($event.target.value)" />
                    <f7-list-input type="select" :label="tt('Account (optional)')"
                                   :value="billForm.accountId ?? ''" @change="billForm.accountId = $event.target.value || null">
                        <option value="">{{ tt('None') }}</option>
                        <option :key="account.id" :value="account.id" v-for="account in payableAccounts">{{ account.name }}</option>
                    </f7-list-input>
                    <f7-list-input type="select" :label="tt('Category (optional)')"
                                   :value="billForm.categoryId ?? ''" @change="billForm.categoryId = $event.target.value || null">
                        <option value="">{{ tt('None') }}</option>
                        <optgroup :key="primary.id" :label="primary.name" v-for="primary in expenseCategories">
                            <option :key="sub.id" :value="sub.id" v-for="sub in primary.subCategories">{{ sub.name }}</option>
                        </optgroup>
                    </f7-list-input>
                    <f7-list-input type="month" :label="tt('First month')"
                                   :value="billForm.startMonth" @input="billForm.startMonth = $event.target.value" />
                    <f7-list-input type="month" :label="tt('Last month (optional)')"
                                   :value="billForm.endMonth ?? ''" @input="billForm.endMonth = $event.target.value || null" />
                    <f7-list-item :title="tt('Bill active')">
                        <template #after>
                            <f7-toggle :checked="billForm.active" @toggle:change="billForm.active = $event"></f7-toggle>
                        </template>
                    </f7-list-item>
                </f7-list>
                <f7-block v-if="billForm.id">
                    <f7-button color="red" :class="{ disabled: submitting }" @click="deleteBill">{{ tt('Delete') }}</f7-button>
                </f7-block>
            </f7-page>
        </f7-popup>

        <f7-popup push swipe-to-close :opened="showBillPayment" @popup:closed="showBillPayment = false">
            <f7-page>
                <f7-navbar>
                    <f7-nav-left><f7-link popup-close :text="tt('Cancel')"></f7-link></f7-nav-left>
                    <f7-nav-title :title="tt('Pay bill')"></f7-nav-title>
                    <f7-nav-right>
                        <f7-link :class="{ disabled: !canPayBill || submitting }" :text="tt('Save')" @click="payBill"></f7-link>
                    </f7-nav-right>
                </f7-navbar>
                <f7-block-title>{{ billPayment.occurrence?.name }}</f7-block-title>
                <f7-list strong inset dividers>
                    <f7-list-input type="text" inputmode="decimal" :label="tt('Amount paid')"
                                   :value="billPayment.amountText" @input="billPayment.amountText = $event.target.value" />
                    <f7-list-input type="date" :label="tt('Payment date')"
                                   :value="billPayment.date" @input="billPayment.date = $event.target.value" />
                    <f7-list-item :title="tt('Add the expense')">
                        <template #after>
                            <f7-toggle :checked="billPayment.createExpense" @toggle:change="billPayment.createExpense = $event"></f7-toggle>
                        </template>
                    </f7-list-item>
                    <f7-list-input type="select" :label="tt('Pay with account')" v-if="billPayment.createExpense"
                                   :value="billPayment.accountId" @change="billPayment.accountId = $event.target.value">
                        <option :key="account.id" :value="account.id" v-for="account in payableAccounts">{{ account.name }}</option>
                    </f7-list-input>
                    <f7-list-input type="select" :label="tt('Category')" v-if="billPayment.createExpense"
                                   :value="billPayment.categoryId" @change="billPayment.categoryId = $event.target.value">
                        <option value="">{{ tt('None') }}</option>
                        <optgroup :key="primary.id" :label="primary.name" v-for="primary in expenseCategories">
                            <option :key="sub.id" :value="sub.id" v-for="sub in primary.subCategories">{{ sub.name }}</option>
                        </optgroup>
                    </f7-list-input>
                </f7-list>
                <f7-block class="text-color-gray" v-if="billPayment.createExpense">{{ tt('billPaymentExpenseHint') }}</f7-block>
            </f7-page>
        </f7-popup>

        <f7-popup push swipe-to-close :opened="showCardDays" @popup:closed="showCardDays = false">
            <f7-page>
                <f7-navbar>
                    <f7-nav-left><f7-link popup-close :text="tt('Cancel')"></f7-link></f7-nav-left>
                    <f7-nav-title :title="cardForm.name"></f7-nav-title>
                    <f7-nav-right>
                        <f7-link :class="{ disabled: !canSaveCardForm(cardForm) || submitting }" :text="tt('Save')" @click="saveCardDays"></f7-link>
                    </f7-nav-right>
                </f7-navbar>
                <f7-list strong inset dividers>
                    <f7-list-input type="number" min="1" max="31" :label="tt('Closing day')"
                                   :value="cardForm.closingDay" @input="cardForm.closingDay = Number($event.target.value)" />
                    <f7-list-input type="number" min="1" max="31" :label="tt('Due day')"
                                   :value="cardForm.dueDay" @input="cardForm.dueDay = Number($event.target.value)" />
                </f7-list>
                <f7-block class="text-color-gray" v-if="cardDaysHintKey(cardForm)">{{ tt(cardDaysHintKey(cardForm)) }}</f7-block>
                <f7-block v-if="cardForm.configured">
                    <f7-button color="red" :class="{ disabled: submitting }" @click="deleteCardDays">{{ tt('Remove') }}</f7-button>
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
import MainTabBar from '@/components/mobile/MainTabBar.vue';
import SectionTabs from '@/components/mobile/SectionTabs.vue';
import EmptyState from '@/components/common/EmptyState.vue';
import StatementCheckPanel from '@/components/common/StatementCheckPanel.vue';
import BillsCalendar from '@/components/common/BillsCalendar.vue';
import BillsCardBlock from '@/components/common/BillsCardBlock.vue';
import BillsDayItems from '@/components/common/BillsDayItems.vue';
import BillsSummary from '@/components/common/BillsSummary.vue';
import BillsViewToggle from '@/components/common/BillsViewToggle.vue';
import { ref, computed, watch } from 'vue';

import { useI18nUIComponents } from '@/lib/ui/mobile.ts';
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
import type { CardResponse, CardStatementResponse, RecurringBillOccurrenceResponse, RecurringBillResponse } from '@/models/finance_bills.ts';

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
import { getCurrentDateTime } from '@/lib/datetime.ts';
import { parseAmountTextToCents } from '@/lib/finance_amount_text.ts';
import {
    CARD_PAYMENT_LAST_SOURCE_KEY,
    getCardPaymentSourceAccounts,
    pickCardPaymentSourceAccount,
    toDateInputValue,
    getCardPaymentUnixTime
} from '@/lib/finance/cardPayment.ts';
import {
    billFormFrom,
    canSaveBillForm,
    canSaveCardForm,
    cardDaysHintKey,
    emptyBillForm,
    pickBillPaymentAccount,
    toBillSaveRequest,
    type BillForm,
    type CardForm
} from '@/lib/bill_form.ts';
import { CategoryType } from '@/core/category.ts';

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

const { showConfirm } = useI18nUIComponents();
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

const bills = ref<RecurringBillResponse[]>([]);
const showBill = ref<boolean>(false);
const billForm = ref<BillForm>(emptyBillForm(year.value, month.value));
const billAmountText = ref<string>('');
const showBillPayment = ref<boolean>(false);
const billPayment = ref<{ occurrence: RecurringBillOccurrenceResponse | null, amountText: string, date: string, createExpense: boolean, accountId: string, categoryId: string }>({ occurrence: null, amountText: '', date: '', createExpense: true, accountId: '', categoryId: '' });
const showCardDays = ref<boolean>(false);
const cardForm = ref<CardForm>({ accountId: '', name: '', configured: false, closingDay: 1, dueDay: 10 });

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

const payableAccounts = computed(() => accountsStore.allVisiblePlainAccounts);
const expenseCategories = computed(() => (categoriesStore.allTransactionCategories[CategoryType.Expense] || [])
    .filter(primary => !primary.hidden)
    .map(primary => ({ id: primary.id, name: primary.name, subCategories: (primary.subCategories || []).filter(sub => !sub.hidden) })));
// An empty field is an amount of zero.
const billAmountValid = computed<boolean>(() => {
    const amount = parseAmountTextToCents(billAmountText.value || '0');
    return amount !== null && amount <= TRANSACTION_MAX_AMOUNT;
});
const canPayBill = computed<boolean>(() => {
    const p = billPayment.value;
    const amount = parseAmountTextToCents(p.amountText);

    if (amount === null || amount > TRANSACTION_MAX_AMOUNT || !getCardPaymentUnixTime(p.date)) {
        return false;
    }

    return !p.createExpense || (amount > 0 && !!p.accountId && !!p.categoryId);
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
        services.getAllInstallmentPlans().then(response => response.data?.result ?? []).catch(() => [] as InstallmentPlanResponse[]),
        services.getAllRecurringBills()
    ]).then(([, , cardsResponse, occurrencesResponse, plansResponse, billsResponse]) => {
        if (requested.year !== year.value || requested.month !== month.value) {
            return;
        }

        cards.value = cardsResponse.data?.result ?? [];
        occurrences.value = occurrencesResponse.data?.result ?? [];
        plans.value = plansResponse;
        bills.value = billsResponse.data?.result ?? [];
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

function toCentsText(cents: number): string {
    return (cents / 100).toFixed(2).replace('.', ',');
}

function replaceOccurrence(updated: RecurringBillOccurrenceResponse | undefined): void {
    if (updated) {
        occurrences.value = occurrences.value.map(item => item.id === updated.id ? updated : item);
    }
}

function toggleBillPaid(occ: RecurringBillOccurrenceResponse, paid: boolean): void {
    if (paid === occ.paid) {
        return;
    }

    if (paid) {
        // Paying opens the payment form; the toggle is re-created so it shows the saved state.
        toggleResetCount.value++;
        billPayment.value = {
            occurrence: occ,
            amountText: toCentsText(occ.expectedAmount),
            date: toDateInputValue(new Date()),
            createExpense: true,
            accountId: pickBillPaymentAccount(payableAccounts.value.map(account => account.id), occ.accountId, readLastPaymentSource()),
            categoryId: occ.categoryId && occ.categoryId !== '0' ? occ.categoryId : ''
        };
        showBillPayment.value = true;
        return;
    }

    submitting.value = true;

    services.unmarkRecurringBillPaid({ id: occ.id }).then(response => {
        replaceOccurrence(response.data?.result);

        if (occ.hasExpense) {
            invalidateLedgerStores();
            showToast('Payment unmarked and entry deleted');
        }
    }).catch(error => {
        handleError(error, 'Unable to update the bill');
        toggleResetCount.value++;
    }).finally(() => {
        submitting.value = false;
    });
}

function payBill(): void {
    const p = billPayment.value;
    const amount = parseAmountTextToCents(p.amountText);

    if (!p.occurrence || !canPayBill.value || amount === null || submitting.value) {
        return;
    }

    submitting.value = true;

    services.markRecurringBillPaid({
        id: p.occurrence.id,
        paidAmount: amount,
        paidUnixTime: getCardPaymentUnixTime(p.date),
        createExpense: p.createExpense,
        accountId: p.createExpense ? p.accountId : undefined,
        categoryId: p.createExpense ? p.categoryId : undefined
    }).then(response => {
        replaceOccurrence(response.data?.result);

        if (p.createExpense) {
            rememberPaymentSource(p.accountId);
            invalidateLedgerStores();
            showToast('Bill paid and entry added');
        }

        showBillPayment.value = false;
    }).catch(error => {
        handleError(error, 'Unable to update the bill');
    }).finally(() => {
        submitting.value = false;
    });
}

function openBill(bill?: RecurringBillResponse): void {
    billForm.value = bill ? billFormFrom(bill) : emptyBillForm(year.value, month.value);
    billAmountText.value = bill ? toCentsText(bill.expectedAmount) : '';
    showBill.value = true;
}

function saveBill(): void {
    const form = { ...billForm.value, expectedAmount: parseAmountTextToCents(billAmountText.value || '0') ?? -1 };

    if (!canSaveBillForm(form) || submitting.value) {
        return;
    }

    const req = toBillSaveRequest(form);
    submitting.value = true;

    (req.id ? services.modifyRecurringBill(req) : services.addRecurringBill(req)).then(() => {
        showBill.value = false;
        showToast('Fixed bill saved');
        reload();
    }).catch(error => {
        handleError(error, 'Unable to save the fixed bill');
    }).finally(() => {
        submitting.value = false;
    });
}

function deleteBill(): void {
    const form = billForm.value;

    showConfirm(tt('format.misc.deleteFixedBillConfirm', { name: form.name }), () => {
        submitting.value = true;

        services.deleteRecurringBill({ id: form.id }).then(() => {
            showBill.value = false;
            showToast('Fixed bill deleted');
            reload();
        }).catch(error => {
            handleError(error, 'Unable to delete the fixed bill');
        }).finally(() => {
            submitting.value = false;
        });
    });
}

function openCardDays(card: CardResponse): void {
    cardForm.value = {
        accountId: card.accountId,
        name: card.name,
        configured: card.configured,
        closingDay: card.configured ? card.closingDay : 1,
        dueDay: card.configured ? card.dueDay : 10
    };
    showCardDays.value = true;
}

function changeCardSettings(request: ReturnType<typeof services.saveFinanceCardSettings> | ReturnType<typeof services.deleteFinanceCardSettings>): void {
    submitting.value = true;

    request.then(() => {
        showCardDays.value = false;
        reload();
    }).catch(error => {
        handleError(error, 'Unable to save the card days');
    }).finally(() => {
        submitting.value = false;
    });
}

function saveCardDays(): void {
    const f = cardForm.value;

    if (canSaveCardForm(f) && !submitting.value) {
        changeCardSettings(services.saveFinanceCardSettings({ accountId: f.accountId, closingDay: f.closingDay, dueDay: f.dueDay }));
    }
}

function deleteCardDays(): void {
    changeCardSettings(services.deleteFinanceCardSettings({ accountId: cardForm.value.accountId }));
}

reload();
</script>
