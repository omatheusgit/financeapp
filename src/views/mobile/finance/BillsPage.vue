<template>
    <f7-page ptr class="bills-page" ref="page" @ptr:refresh="reload">
        <f7-navbar>
            <f7-nav-left :back-link="tt('Back')"></f7-nav-left>
            <f7-nav-title :title="tt('Bills and statements')"></f7-nav-title>
            <f7-nav-right>
                <screen-help path="/finance/bills" />
                <f7-link icon-f7="plus" :aria-label="tt('New fixed bill')" data-tour="new" :class="{ disabled: loading }" @click="openBill()"></f7-link>
            </f7-nav-right>
        </f7-navbar>

        <section-tabs current="/finance/bills" />

        <template #fixed>
            <main-tab-bar active="menu" />
        </template>

        <div class="bills-month-row">
            <f7-block class="finance-month-switcher no-margin" data-tour="month">
                <f7-link icon-f7="chevron_left" :aria-label="tt('Previous month')" @click="changeMonth(-1)"></f7-link>
                <span class="finance-month-label">{{ shortMonthLabel }}</span>
                <f7-link icon-f7="chevron_right" :aria-label="tt('Next month')" @click="changeMonth(1)"></f7-link>
            </f7-block>
            <f7-button round class="bills-view-button" :icon-f7="viewMode === 'list' ? 'calendar' : 'list_bullet'"
                       :text="viewMode === 'list' ? tt('Calendar view') : tt('List view')"
                       @click="viewMode = viewMode === 'list' ? 'calendar' : 'list'"></f7-button>
        </div>

        <div class="bills-totals">
            <div class="bills-total">
                <div class="bills-total-label">{{ tt('Left to pay') }}<ExplainTip :title="tt('Left to pay')" :text="tt('explain.toPay')" /></div>
                <div class="bills-total-value text-expense" :key="total.currency" v-for="total in shownToPayTotals">{{ formatCents(total.cents, total.currency) }}</div>
            </div>
            <div class="bills-total">
                <div class="bills-total-label">{{ tt('Paid so far') }}</div>
                <div class="bills-total-value" :key="total.currency" v-for="total in paidTotals">{{ formatCents(total.cents, total.currency) }}</div>
            </div>
        </div>

        <f7-block class="margin-vertical-half display-flex align-items-center bills-card-totals" v-if="cards.length">
            <f7-button tonal round class="flex-grow-1" :class="{ disabled: loading }" @click="showCardTotals = true">{{ tt('All card totals') }}</f7-button>
            <ExplainTip :title="tt('Credit card statements')" :text="tt('explain.cardTotal')" />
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

        <template v-else>
            <f7-block class="margin-vertical-half" :class="{ 'skeleton-text': loading }" v-if="!sections.length">
                <EmptyState class="finance-empty-state" illustration="calendar" :title="tt('No fixed bills this month')" :hint="tt('emptyStateBillsHint')" />
            </f7-block>

            <template :key="section.name" v-for="section in sections">
                <f7-block-title>{{ tt(section.name) }}</f7-block-title>
                <f7-list strong inset dividers class="bills-rows margin-vertical-half">
                    <f7-list-item link="#" no-chevron :key="row.key" :class="{ 'bills-row--overdue': section.name === 'Overdue bills', 'bills-just-paid': isJustPaid(row) }" v-for="row in section.rows" @click="openRowActions(row)">
                        <template #media>
                            <span class="ebk-tone-badge ebk-tone--primary">
                                <ItemIcon :icon-type="getAccountIconType(getAccount(row.accountId)?.iconType)"
                                          :icon-id="getAccount(row.accountId)?.icon ?? ''" :color="getAccount(row.accountId)?.color"
                                          v-if="row.card" />
                                <ItemIcon :icon-type="getCategoryIconType(row.category.iconType)" :icon-id="row.category.icon" :color="row.category.color"
                                          v-else-if="row.category" />
                                <f7-icon f7="doc_text" v-else></f7-icon>
                            </span>
                        </template>
                        <template #title>
                            <div class="bills-row-name">{{ row.name }}</div>
                            <div class="bills-row-note" :class="`bills-row-note-${row.noteTone}`">{{ row.note }}</div>
                        </template>
                        <template #after>
                            <div class="bills-row-after">
                                <span :class="{ 'text-expense': !row.paid && row.amount > 0 }">{{ formatCents(row.amount, row.currency) }}</span>
                                <span class="bills-row-pay ebk-press" role="button" tabindex="0" :aria-label="`${tt('Pay')} ${row.name}`" v-if="row.payable"
                                      @click.stop.prevent="payRow(row)" @keydown.enter.stop.prevent="payRow(row)">{{ tt('Pay') }}</span>
                            </div>
                        </template>
                    </f7-list-item>
                </f7-list>
            </template>

            <template v-if="bills.length">
                <f7-block-title>{{ tt('All fixed bills') }}</f7-block-title>
                <f7-list strong inset dividers class="margin-vertical-half">
                    <f7-list-item link="#" no-chevron :key="bill.id" v-for="bill in bills" :title="bill.name"
                                  :footer="tt('format.misc.dueDayNumber', { day: bill.dueDay }) + (bill.active ? '' : ' · ' + tt('Inactive'))"
                                  :after="formatCents(bill.expectedAmount, currencyOf(bill.accountId))" class="bills-fixed-item"
                                  @click="openBill(bill)"></f7-list-item>
                </f7-list>
            </template>
        </template>

        <f7-block class="margin-vertical-half">
            <f7-button tonal round :class="{ disabled: loading }" @click="addToCalendar">{{ tt('Add due dates to calendar') }}</f7-button>
        </f7-block>

        <f7-block class="margin-vertical-half text-color-gray finance-page-hint">{{ tt('billsPhoneHint') }}</f7-block>

        <f7-actions close-by-outside-click close-on-escape :opened="showRowActions" @actions:closed="showRowActions = false">
            <f7-actions-group v-if="actionRow">
                <f7-actions-label>{{ actionRow.name }}</f7-actions-label>
                <f7-actions-button @click="payRow(actionRow)" v-if="actionRow.payable">{{ tt(actionRow.card ? 'Pay statement' : 'Pay bill') }}</f7-actions-button>
                <f7-actions-button @click="unmarkRowPaid(actionRow)" v-if="actionRow.paid">{{ tt('Unmark as paid') }}</f7-actions-button>
                <f7-actions-button @click="openBill(actionRow.bill)" v-if="actionRow.bill">{{ tt('Edit fixed bill') }}</f7-actions-button>
                <f7-actions-button @click="openTotal(actionRow.card)" v-if="actionRow.card?.statement && actionRow.card.statement.status !== 'paid'">{{ tt('Inform total') }}</f7-actions-button>
                <f7-actions-button @click="openStatementCheck(actionRow.card)" v-if="actionRow.card?.statement">{{ tt('Check statement PDF') }}</f7-actions-button>
                <f7-actions-button @click="openCardDays(actionRow.card)" v-if="actionRow.card">
                    {{ actionRow.card.configured ? tt('format.misc.cardDays', { closing: actionRow.card.closingDay, due: actionRow.card.dueDay }) : tt('Set days') }}
                </f7-actions-button>
            </f7-actions-group>
            <f7-actions-group>
                <f7-actions-button bold close>{{ tt('Cancel') }}</f7-actions-button>
            </f7-actions-group>
        </f7-actions>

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
                        <option :key="account.id" :value="account.id" v-for="account in billAccounts">{{ account.name }}</option>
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
                <f7-block class="text-color-orange margin-bottom-half" v-if="billPayment.createExpense && !billPayment.categoryId">{{ tt('Choose a category to save.') }}</f7-block>
                <f7-block class="text-color-gray" v-if="billPayment.createExpense">{{ tt('billPaymentExpenseHint') }}</f7-block>
            </f7-page>
        </f7-popup>

        <f7-popup push swipe-to-close :opened="showTotal" @popup:closed="showTotal = false">
            <f7-page>
                <f7-navbar>
                    <f7-nav-left><f7-link popup-close :text="tt('Cancel')"></f7-link></f7-nav-left>
                    <f7-nav-title :title="tt('Statement total')"></f7-nav-title>
                    <f7-nav-right>
                        <f7-link :class="{ disabled: totalCents === null || submitting }" :text="tt('Save')" @click="saveTotal"></f7-link>
                    </f7-nav-right>
                </f7-navbar>
                <f7-block-title>{{ totalForm.cardName }} · {{ totalForm.reference }}</f7-block-title>
                <f7-block strong inset v-if="totalForm.openingDebt > 0">
                    <p class="text-color-orange">{{ tt('format.misc.cardOpeningDebtWarning', { amount: formatCents(totalForm.openingDebt, totalForm.currency) }) }}</p>
                    <f7-button tonal round :class="{ disabled: submitting }" @click="clearOpeningDebt">{{ tt('Clear opening balance') }}</f7-button>
                </f7-block>
                <f7-list strong inset dividers>
                    <f7-list-input type="text" inputmode="decimal" :label="tt('Statement total')"
                                   :value="totalForm.totalText" @input="totalForm.totalText = $event.target.value" />
                </f7-list>
                <f7-block class="text-color-gray">{{ tt('cardTotalHint') }}</f7-block>
            </f7-page>
        </f7-popup>

        <CardTotalsPopup v-model:opened="showCardTotals" :cards="cards" :year="year" :month="month" :month-label="monthLabel"
                         @changed="refreshLedger" @saved="showToast('Card totals saved')"
                         @error="handleError($event, 'Unable to update the statement')" />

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
                                   :value="cardForm.closingDay || ''" @input="cardForm.closingDay = Number($event.target.value)" />
                    <f7-list-input type="number" min="1" max="31" :label="tt('Due day')"
                                   :value="cardForm.dueDay || ''" @input="cardForm.dueDay = Number($event.target.value)" />
                </f7-list>
                <f7-block v-if="!cardForm.configured">
                    <p class="text-color-gray">{{ tt('cardTotalNeedsDays') }}</p>
                    <f7-button tonal round :class="{ disabled: !canSaveCardForm(cardForm) || submitting }" @click="saveDaysAndInformTotal">{{ tt('Set days and inform total') }}</f7-button>
                </f7-block>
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
import ScreenHelp from '@/components/mobile/ScreenHelp.vue';
import ExplainTip from '@/components/mobile/ExplainTip.vue';
import CardTotalsPopup from '@/components/mobile/CardTotalsPopup.vue';
import MainTabBar from '@/components/mobile/MainTabBar.vue';
import SectionTabs from '@/components/mobile/SectionTabs.vue';
import EmptyState from '@/components/common/EmptyState.vue';
import StatementCheckPanel from '@/components/common/StatementCheckPanel.vue';
import BillsCalendar from '@/components/common/BillsCalendar.vue';
import BillsDayItems from '@/components/common/BillsDayItems.vue';
import { ref, computed, watch, nextTick, onBeforeUnmount, useTemplateRef, type ComponentPublicInstance } from 'vue';

import { announceBillPaid } from '@/lib/announce_saved.ts';
import { useI18nUIComponents } from '@/lib/ui/mobile.ts';
import { useCountUp } from '@/lib/count_up.ts';
import { useMobileFinancePage } from './financePageHelpers.ts';
import { withLinkedAccount } from '@/lib/finance/linked.ts';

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
import { ignoreUpToDate } from '@/lib/finance_card_totals.ts';
import { downloadDueDatesCalendar } from '@/lib/finance_ics_download.ts';
import {
    buildCalendarItems,
    groupItemsByDay,
    readBillsViewMode,
    saveBillsViewMode,
    summarizeBills,
    getItemDate,
    type BillsCalendarItem,
    type BillsViewMode
} from '@/lib/bills_calendar.ts';
import { getAccountIconType, getCategoryIconType } from '@/lib/icon.ts';
import { getCurrentDateTime, parseDateTimeFromUnixTime } from '@/lib/datetime.ts';
import { useI18n } from '@/locales/helpers.ts';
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
    wasOverdue?: boolean;
}

const { showConfirm } = useI18nUIComponents();
const { formatDateTimeToLongMonthDay, getAllLongMonthNames } = useI18n();
const { tt, showToast, year, month, monthLabel, shiftMonth, currencyOf, formatCents, defaultCurrency, handleError } = useMobileFinancePage();

const accountsStore = useAccountsStore();
const categoriesStore = useTransactionCategoriesStore();
const transactionsStore = useTransactionsStore();
const overviewStore = useOverviewStore();
const statisticsStore = useStatisticsStore();
const userStore = useUserStore();

const page = useTemplateRef<ComponentPublicInstance>('page');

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
const cardForm = ref<CardForm>({ accountId: '', name: '', configured: false, closingDay: 0, dueDay: 0 });

const showTotal = ref<boolean>(false);
const showCardTotals = ref<boolean>(false);
const totalForm = ref<{ accountId: string, cardName: string, currency: string, year: number, month: number, reference: string, totalText: string, openingDebt: number, openingTransactionId: string }>({ accountId: '', cardName: '', currency: '', year: 0, month: 0, reference: '', totalText: '', openingDebt: 0, openingTransactionId: '' });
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
// The account and category a bill already points to stay in its form after being hidden.
const billAccounts = computed(() => withLinkedAccount(accountsStore.allVisiblePlainAccounts, billForm.value.accountId, accountsStore.allAccountsMap));
const expenseCategories = computed(() => {
    const linked = showBill.value ? billForm.value.categoryId : null;
    return (categoriesStore.allTransactionCategories[CategoryType.Expense] || [])
        .filter(primary => !primary.hidden || (primary.subCategories || []).some(sub => sub.id === linked))
        .map(primary => ({ id: primary.id, name: primary.name, subCategories: (primary.subCategories || []).filter(sub => !sub.hidden || sub.id === linked) }));
});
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
const summary = computed(() => summarizeBills(calendarItems.value, year.value, month.value, undefined, true));
const selectedItems = computed<BillsCalendarItem[]>(() => (selectedDay.value ? itemsByDay.value[selectedDay.value] : undefined) ?? []);
const todayDay = computed<number | null>(() => {
    const now = getCurrentDateTime();
    return now.getGregorianCalendarYear() === year.value && now.getGregorianCalendarMonth() === month.value ? now.getGregorianCalendarDay() : null;
});

watch(viewMode, mode => {
    saveBillsViewMode(mode);
    slideFrom = mode === 'calendar' ? 26 : -26;
    slideIn();
});

// Another month or view slides in from its side, once its content is there. The tabs stay.
let slideFrom = 0;

function slideIn(): void {
    const offset = slideFrom;
    slideFrom = 0;

    if (!offset || document.documentElement.classList.contains('ebk-still') || window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
        return;
    }

    nextTick(() => page.value?.$el.querySelectorAll('.page-content > :not(.section-tabs, .ptr-preloader)').forEach((block: Element) => {
        block.animate([{ opacity: 0, transform: `translateX(${offset}px)` }, { opacity: 1, transform: 'none' }],
            { duration: 220, easing: 'cubic-bezier(0.2, 0.8, 0.2, 1)' });
    }));
}

// The bill or card that was just paid lights up once, after the server confirmed it.
const PAID_FLASH_MS = 1600;
const paidBillId = ref<string>('');
const paidCardId = ref<string>('');
let paidTimer: number | undefined;

function flashPaid(billId: string, cardId: string): void {
    paidBillId.value = billId;
    paidCardId.value = cardId;
    window.clearTimeout(paidTimer);
    paidTimer = window.setTimeout(() => {
        paidBillId.value = '';
        paidCardId.value = '';
    }, PAID_FLASH_MS);
}

function isJustPaid(row: BillRow): boolean {
    if (!row.paid) {
        return false;
    }

    return row.occurrence ? row.occurrence.id === paidBillId.value : row.card?.accountId === paidCardId.value;
}

onBeforeUnmount(() => window.clearTimeout(paidTimer));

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

interface BillRow {
    key: string;
    name: string;
    accountId: string;
    currency: string;
    amount: number;
    dueUnixTime: number;
    paid: boolean;
    overdue: boolean;
    payable: boolean;
    note: string;
    noteTone: 'over' | 'warning' | 'link' | 'muted';
    category?: TransactionCategory;
    occurrence?: RecurringBillOccurrenceResponse;
    bill?: RecurringBillResponse;
    card?: CardResponse;
}

// The year only shows when it is not the current one.
const shortMonthLabel = computed<string>(() => {
    if (year.value !== new Date().getFullYear()) {
        return monthLabel.value;
    }

    const name = getAllLongMonthNames()[month.value - 1] ?? '';
    return name.charAt(0).toLocaleUpperCase() + name.slice(1);
});

const actionRow = ref<BillRow | null>(null);
const showRowActions = ref<boolean>(false);

function dueNote(dueUnixTime: number, paid: boolean, overdue: boolean): { note: string, noteTone: BillRow['noteTone'] } {
    // "20 de dezembro", not "20 de Dezembro"
    const date = formatDateTimeToLongMonthDay(parseDateTimeFromUnixTime(dueUnixTime))
        .replace(/ de \p{Lu}/u, part => part.toLocaleLowerCase());

    if (paid) {
        return { note: date, noteTone: 'muted' };
    }

    if (overdue) {
        return { note: tt('format.misc.billOverdueSince', { date }), noteTone: 'over' };
    }

    const due = getItemDate(dueUnixTime);
    const now = new Date();
    const days = Math.round((new Date(due.year, due.month - 1, due.day).getTime() - new Date(now.getFullYear(), now.getMonth(), now.getDate()).getTime()) / 86400000);

    if (days === 0) {
        return { note: tt('format.misc.billDueToday', { date }), noteTone: 'warning' };
    }

    if (days === 1) {
        return { note: tt('format.misc.billDueTomorrow', { date }), noteTone: 'warning' };
    }

    if (days > 1 && days <= 7) {
        return { note: tt('format.misc.billDueInDays', { days, date }), noteTone: 'warning' };
    }

    return { note: date, noteTone: 'muted' };
}

// Installments are not listed: they are charged on the card or posted as transactions.
const rows = computed<BillRow[]>(() => {
    const result: BillRow[] = calendarItems.value.filter(item => item.kind !== 'installment').map(item => {
        const occurrence = item.kind === 'bill' ? occurrences.value.find(occ => occ.id === item.refId) : undefined;
        const card = item.kind === 'statement' ? cards.value.find(c => c.accountId === item.refId) : undefined;

        return {
            ...item,
            name: card ? tt('format.misc.billStatementOf', { name: item.name }) : item.name,
            ...dueNote(item.dueUnixTime, item.paid, item.overdue && item.amount > 0),
            payable: !item.paid && (item.kind === 'bill' || item.amount > 0),
            occurrence,
            bill: occurrence ? bills.value.find(bill => bill.id === occurrence.billId) : undefined,
            category: occurrence ? getCategory(occurrence.categoryId) : undefined,
            card
        };
    });

    // A card without its days has no statement yet, but what is owed on it is still to be paid.
    for (const card of cards.value) {
        if (!card.configured) {
            result.push({
                key: `card-${card.accountId}`,
                name: tt('format.misc.billStatementOf', { name: card.name }),
                accountId: card.accountId,
                currency: card.currency,
                amount: Math.max(-(getAccount(card.accountId)?.numericBalance ?? 0), 0),
                dueUnixTime: Number.MAX_SAFE_INTEGER,
                paid: false,
                overdue: false,
                payable: false,
                note: tt('Set due date'),
                noteTone: 'link',
                card
            });
        }
    }

    return result.sort((a, b) => a.dueUnixTime - b.dueUnixTime || a.name.localeCompare(b.name));
});

const sections = computed(() => [
    { name: 'Overdue bills', rows: rows.value.filter(row => !row.paid && row.overdue && row.amount > 0) },
    { name: 'Upcoming bills', rows: rows.value.filter(row => !row.paid && !(row.overdue && row.amount > 0)) },
    { name: 'Paid bills', rows: rows.value.filter(row => row.paid) }
].filter(section => section.rows.length));

// The default currency comes first; a month with nothing shows zero.
function toTotals(byCurrency: Record<string, number>): { currency: string, cents: number }[] {
    const totals = Object.entries(byCurrency)
        .filter(([, cents]) => cents > 0)
        .map(([currency, cents]) => ({ currency, cents }))
        .sort((a, b) => Number(b.currency === defaultCurrency.value) - Number(a.currency === defaultCurrency.value));

    return totals.length ? totals : [{ currency: defaultCurrency.value, cents: 0 }];
}

const toPayTotals = computed(() => toTotals(summary.value.toPayByCurrency));
// The total counts to its new value after a payment. Another month shows its own at once.
let lastToPay: { month: string, value: number } | null = null;
const shownMonth = (): string => `${year.value}-${month.value}`;
const countedToPay = useCountUp(() => loading.value ? null : summary.value.toPayByCurrency[defaultCurrency.value] ?? 0,
    () => lastToPay?.month === shownMonth() ? lastToPay.value : null,
    value => lastToPay = { month: shownMonth(), value });
// The last payment leaves nothing to pay: the total counts down to the zero shown then.
const shownToPayTotals = computed(() => toPayTotals.value.map(total =>
    !loading.value && total.currency === defaultCurrency.value ? { ...total, cents: countedToPay.value } : total));
const paidTotals = computed(() => {
    const byCurrency: Record<string, number> = {};

    for (const row of rows.value) {
        const date = row.paid ? getItemDate(row.dueUnixTime) : null;

        if (date && date.year === year.value && date.month === month.value) {
            byCurrency[row.currency] = (byCurrency[row.currency] ?? 0) + row.amount;
        }
    }

    return toTotals(byCurrency);
});

function openRowActions(row: BillRow): void {
    if (row.card && !row.card.configured) {
        openCardDays(row.card);
        return;
    }

    actionRow.value = row;
    showRowActions.value = true;
}

function payRow(row: BillRow): void {
    if (row.occurrence) {
        toggleBillPaid(row.occurrence, true);
    } else if (row.card) {
        openPayment(row.card);
    }
}

function unmarkRowPaid(row: BillRow): void {
    if (row.occurrence) {
        toggleBillPaid(row.occurrence, false);
    } else if (row.card) {
        unmarkCardPaid(row.card);
    }
}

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
        slideIn();
    }).catch(error => {
        handleError(error, 'Unable to retrieve bills and statements');
    }).finally(() => {
        loading.value = false;
        done?.();
    });
}

function changeMonth(delta: number): void {
    shiftMonth(delta);
    slideFrom = delta > 0 ? 26 : -26;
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

// Balances and the category created on first use come from the server.
// The page reloads after the forced loads: a load in progress is shared, and would fail the reload.
function refreshLedger(): Promise<void> {
    invalidateLedgerStores();
    return ignoreUpToDate([accountsStore.loadAllAccounts({ force: true }), categoriesStore.loadAllCategories({ force: true })])
        .catch(error => handleError(error, 'Unable to retrieve bills and statements'))
        .then(() => reload());
}

function openStatementCheck(card: CardResponse): void {
    statementCheckCard.value = card;
    showStatementCheck.value = true;
}

// An empty field removes the informed total.
const totalCents = computed<number | null>(() => {
    const amount = parseAmountTextToCents(totalForm.value.totalText || '0');
    return amount !== null && amount >= 0 && amount <= TRANSACTION_MAX_AMOUNT ? amount : null;
});

function openTotal(card: CardResponse): void {
    const statement = card.statement;

    if (!statement) {
        return;
    }

    totalForm.value = {
        accountId: card.accountId,
        cardName: card.name,
        currency: card.currency,
        year: statement.year,
        month: statement.month,
        reference: `${String(statement.month).padStart(2, '0')}/${statement.year}`,
        totalText: statement.declaredTotal ? toCentsText(statement.declaredTotal) : '',
        openingDebt: card.openingDebt,
        openingTransactionId: card.openingTransactionId
    };
    showTotal.value = true;
}

function clearOpeningDebt(): void {
    submitting.value = true;

    services.deleteTransaction({ id: totalForm.value.openingTransactionId }).then(() => {
        totalForm.value.openingDebt = 0;
        return refreshLedger();
    }).catch(error => {
        handleError(error, 'Unable to update the statement');
    }).finally(() => {
        submitting.value = false;
    });
}

function saveTotal(): void {
    const f = totalForm.value;
    const total = totalCents.value;

    if (total === null || submitting.value) {
        return;
    }

    submitting.value = true;

    services.setFinanceCardStatementTotal({ accountId: f.accountId, year: f.year, month: f.month, total }).then(response => {
        if (response.data?.result) {
            replaceCardStatement(f.accountId, response.data.result);
        }

        showTotal.value = false;
        return refreshLedger();
    }).catch(error => {
        handleError(error, 'Unable to update the statement');
    }).finally(() => {
        submitting.value = false;
    });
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
        createTransfer: true,
        wasOverdue: statement.overdue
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
            flashPaid('', p.accountId);
        }

        const announced = announceBillPaid({ kind: 'statement', wasOverdue: !!p.wasOverdue, statementPaidUnixTime: response.data?.result?.paidUnixTime });

        if (p.createTransfer) {
            rememberPaymentSource(p.sourceAccountId);
            invalidateLedgerStores();

            if (!announced) {
                showToast('Statement paid and transfer created');
            }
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
        flashPaid(response.data?.result?.id ?? '', '');

        const announced = announceBillPaid({ kind: 'bill', wasOverdue: !!p.occurrence?.overdue });

        if (p.createExpense) {
            rememberPaymentSource(p.accountId);
            invalidateLedgerStores();

            if (!announced) {
                showToast('Bill paid and entry added');
            }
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
        closingDay: card.configured ? card.closingDay : accountsStore.allAccountsMap[card.accountId]?.creditCardStatementDate ?? 0,
        dueDay: card.configured ? card.dueDay : 0
    };
    showCardDays.value = true;
}

function changeCardSettings(request: ReturnType<typeof services.saveFinanceCardSettings> | ReturnType<typeof services.deleteFinanceCardSettings>, done?: () => void): void {
    submitting.value = true;

    request.then(() => {
        showCardDays.value = false;
        reload(done);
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

function saveDaysAndInformTotal(): void {
    const f = cardForm.value;

    if (canSaveCardForm(f) && !submitting.value) {
        changeCardSettings(services.saveFinanceCardSettings({ accountId: f.accountId, closingDay: f.closingDay, dueDay: f.dueDay }), () => {
            const card = cards.value.find(c => c.accountId === f.accountId);

            if (card) {
                openTotal(card);
            }
        });
    }
}

function deleteCardDays(): void {
    changeCardSettings(services.deleteFinanceCardSettings({ accountId: cardForm.value.accountId }));
}

reload();
</script>

<style>
.bills-month-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    margin: 8px 16px;
}

.bills-month-row .finance-month-switcher {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 0;
}

.bills-month-row .finance-month-switcher .link {
    min-width: 32px;
    min-height: 44px;
}

.bills-month-row .bills-view-button {
    flex: 0 0 auto;
    width: auto;
    height: 36px;
    padding: 0 14px;
    gap: 6px;
    background: var(--f7-list-strong-bg-color);
    color: var(--f7-text-color);
    text-transform: none;
}

.bills-view-button i {
    font-size: 16px;
}

.bills-totals {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 12px;
    margin: 0 16px 12px;
}

.bills-total {
    padding: 14px 16px;
    border-radius: 16px;
    background: var(--f7-list-strong-bg-color);
}

.bills-total-label {
    font-size: 13px;
    color: var(--f7-list-item-footer-text-color);
}

.bills-total-value {
    font-size: 18px;
    line-height: 24px;
    font-weight: 700;
    white-space: nowrap;
}

.bills-rows .item-title {
    flex: 1;
    min-width: 0;
}

.bills-rows .item-content {
    min-height: 64px;
}

.bills-row-name,
.bills-row-note {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
}

.bills-row-note {
    font-size: 13px;
    color: var(--f7-list-item-footer-text-color);
}

.bills-row-note-over {
    color: var(--f7-color-red);
}

.bills-row-note-warning {
    color: #8a5a00;
}

.dark .bills-row-note-warning {
    color: #f2b134;
}

.bills-row-note-link,
.bills-row-pay {
    color: var(--f7-theme-color);
}

.bills-row-after {
    display: flex;
    flex-direction: column;
    align-items: flex-end;
    font-weight: 600;
    color: var(--f7-text-color);
}

.bills-row-pay {
    display: flex;
    align-items: center;
    justify-content: flex-end;
    min-width: 44px;
    min-height: 28px;
}

.bills-fixed-item .item-after {
    color: rgb(var(--ebk-amount-color-expense));
}

@keyframes bills-just-paid {
    0%, 35% {
        background-color: rgba(var(--f7-theme-color-rgb), 0.22);
    }
}

@keyframes bills-drop-in {
    from {
        opacity: 0;
        transform: translate3d(0, -14px, 0);
    }
}

@media (prefers-reduced-motion: no-preference) {
    /* The month row and the totals rise with the cards of the screen (base/_motion.scss). */
    :root:not(.ebk-still) .bills-page:not([data-ebk-entered], [data-ebk-slide]) .page-content {
        > .bills-month-row,
        > .bills-totals {
            animation: ebk-rise 240ms var(--ebk-enter) var(--ebk-step-delay, 0ms) backwards;
        }
    }

    /* The paid row comes down once the payment form is out of the way. */
    :root:not(.ebk-still) .bills-rows .bills-just-paid {
        animation: bills-drop-in 300ms cubic-bezier(0.2, 0.8, 0.2, 1) 300ms backwards;
    }

    :root:not(.ebk-still) .bills-rows .bills-just-paid .item-content {
        animation: bills-just-paid 1200ms ease-out 300ms backwards;
    }
}
</style>
