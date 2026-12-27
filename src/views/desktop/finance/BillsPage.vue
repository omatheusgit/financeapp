<template>
    <main-page-layout no-navbar>
        <template #page-actions>
            <v-btn density="compact" color="default" variant="text" class="ms-2"
                   :aria-label="tt('Refresh')" :icon="true" :disabled="loading || submitting"
                   :loading="loading" @click="reload">
                <template #loader>
                    <v-progress-circular indeterminate size="20"/>
                </template>
                <v-icon :icon="mdiRefresh" size="24" />
                <v-tooltip activator="parent">{{ tt('Refresh') }}</v-tooltip>
            </v-btn>
        </template>

        <template #page-filters>
            <div class="d-flex align-center">
                <v-btn density="comfortable" variant="text" :icon="true" :aria-label="tt('Previous month')"
                       :disabled="loading" @click="shiftMonth(-1)">
                    <v-icon :icon="mdiChevronLeft" />
                    <v-tooltip activator="parent">{{ tt('Previous month') }}</v-tooltip>
                </v-btn>
                <span class="text-subtitle-1 mx-2 month-label">{{ monthLabel }}</span>
                <v-btn density="comfortable" variant="text" :icon="true" :aria-label="tt('Next month')"
                       :disabled="loading" @click="shiftMonth(1)">
                    <v-icon :icon="mdiChevronRight" />
                    <v-tooltip activator="parent">{{ tt('Next month') }}</v-tooltip>
                </v-btn>
            </div>
        </template>

        <template #content>
            <v-row class="match-height">
                <v-col cols="12">
                    <v-card>
                        <v-card-text ref="content">
                            <div class="text-medium-emphasis mb-4" data-tour="page-hint">{{ tt('billsPageHint') }}</div>

                            <BillsSummary class="bills-block mb-6" :summary="shownSummary">
                                <template #to-pay-tip>
                                    <ExplainTip :title="tt('Still to pay this month')" :text="tt('explain.toPay')" />
                                </template>
                            </BillsSummary>

                            <div class="bills-block bills-block--2 d-flex align-center flex-wrap ga-3 mb-6">
                                <BillsViewToggle v-model="viewMode" />
                                <v-spacer/>
                                <v-btn color="default" variant="text" size="small" :disabled="loading" @click="addToCalendar">{{ tt('Add due dates to calendar') }}</v-btn>
                                <v-btn color="primary" variant="flat" size="small" :prepend-icon="mdiPlus"
                                       :disabled="loading || submitting" data-tour="new" @click="openBillDialog()">{{ tt('New fixed bill') }}</v-btn>
                            </div>

                            <v-row class="bills-block bills-block--3 mb-4" v-if="viewMode === 'calendar'">
                                <v-col cols="12" md="7">
                                    <BillsCalendar :year="year" :month="month" :first-day-of-week="firstDayOfWeek"
                                                   :items-by-day="itemsByDay" :selected-day="selectedDay" :today-day="todayDay"
                                                   @select="selectedDay = $event" />
                                </v-col>
                                <v-col cols="12" md="5">
                                    <BillsDayItems :year="year" :month="month" :day="selectedDay" :items="selectedItems">
                                        <template #action="{ item }">
                                            <v-checkbox-btn class="d-inline-flex" :aria-label="tt('Paid?')" :model-value="item.paid"
                                                            :disabled="submitting" v-if="item.kind === 'bill'"
                                                            @update:model-value="toggleItemPaid(item, !!$event)" />
                                            <v-checkbox-btn class="d-inline-flex" :aria-label="tt('Paid?')" :model-value="item.paid"
                                                            :disabled="submitting" v-else-if="item.kind === 'statement'"
                                                            @update:model-value="toggleItemPaid(item, !!$event)" />
                                        </template>
                                    </BillsDayItems>
                                </v-col>
                            </v-row>

                            <div class="bills-block bills-block--3 d-flex align-center mb-3">
                                <span class="text-h6">{{ tt('Credit card statements') }}</span>
                                <ExplainTip class="ms-2" :title="tt('Credit card statements')" :text="tt('explain.cardTotal')" />
                                <v-spacer/>
                                <v-btn variant="tonal" size="small" :prepend-icon="mdiCashEdit" :disabled="loading || submitting"
                                       v-if="cards.length > 0" @click="showCardTotals = true">{{ tt('All card totals') }}</v-btn>
                            </div>

                            <EmptyState illustration="wallet" :title="tt('No credit card accounts yet')" :hint="tt('emptyStateCardsHint')"
                                        v-if="!loading && cards.length < 1" />

                            <div class="bills-card-grid bills-block bills-block--4 mb-8" v-if="cards.length > 0">
                                <BillsCardBlock :class="{ 'bills-just-paid': paidCardId === card.accountId }"
                                                :key="card.accountId" v-for="card in cards" :card="card" :account="accountsStore.allAccountsMap[card.accountId]">
                                    <template #actions>
                                        <template v-if="card.configured && card.statement">
                                            <v-checkbox-btn class="bills-paid-check" :label="tt('Paid?')"
                                                            :model-value="card.statement.status === 'paid'"
                                                            :disabled="submitting"
                                                            @update:model-value="toggleCardPaid(card, !!$event)" />
                                        </template>
                                        <v-btn size="small" variant="tonal" :prepend-icon="mdiCashEdit"
                                               :disabled="submitting" v-if="!card.configured || (card.statement && card.statement.status !== 'paid')"
                                               @click="informTotal(card)">{{ tt('Inform total') }}</v-btn>
                                        <v-spacer/>
                                        <v-btn size="small" variant="text" :prepend-icon="mdiFilePdfBox"
                                               :disabled="submitting" v-if="card.configured"
                                               @click="openStatementCheck(card)">{{ tt('Check statement PDF') }}</v-btn>
                                        <v-btn size="small" variant="text" :prepend-icon="mdiCalendarEdit"
                                               :disabled="submitting" @click="openCardDialog(card)">
                                            {{ card.configured ? tt('format.misc.cardDays', { closing: card.closingDay, due: card.dueDay }) : tt('Set days') }}
                                        </v-btn>
                                    </template>
                                </BillsCardBlock>
                            </div>

                            <div class="bills-block bills-block--5" v-if="viewMode === 'list'">
                            <div class="d-flex align-center mb-2">
                                <span class="text-h6">{{ tt('Fixed bills') }}</span>
                                <v-spacer/>
                                <span class="text-medium-emphasis" v-if="occurrences.length > 0">
                                    {{ tt('To pay') }}: <span class="text-expense">{{ unpaidTotals.length ? unpaidTotals.map(total => formatCents(total.amount, total.currency)).join(' + ') : formatCents(0, defaultCurrency) }}</span>
                                </span>
                            </div>

                            <EmptyState illustration="calendar" :title="tt('No fixed bills this month')" :hint="tt('emptyStateBillsHint')"
                                        v-if="!loading && occurrences.length < 1" />

                            <v-table density="comfortable" v-if="occurrences.length > 0">
                                <thead>
                                <tr>
                                    <th>{{ tt('Name') }}</th>
                                    <th class="text-end">{{ tt('Amount') }}</th>
                                    <th>{{ tt('Due date') }}</th>
                                    <th class="text-center">{{ tt('Paid?') }}</th>
                                    <th class="text-end"></th>
                                </tr>
                                </thead>
                                <transition-group tag="tbody" name="bills-row">
                                <tr :key="row.key" v-for="row in billRows"
                                    :class="{ 'bills-paid-header': !row.occ, 'text-error': row.occ?.overdue, 'bills-just-paid': row.occ && paidBillId === row.occ.id }">
                                    <th colspan="5" v-if="!row.occ">{{ tt('Paid bills') }}</th>
                                    <template v-else>
                                    <td>
                                        <div>{{ row.occ.name }}</div>
                                        <div class="text-caption text-medium-emphasis" v-if="row.occ.accountId !== '0' && getAccountName(row.occ.accountId)">
                                            {{ getAccountName(row.occ.accountId) }}
                                        </div>
                                    </td>
                                    <td class="text-end">
                                        <span>{{ formatCents(row.occ.paid ? row.occ.paidAmount : row.occ.expectedAmount, currencyOf(row.occ.accountId)) }}</span>
                                    </td>
                                    <td>
                                        <span>{{ formatDate(row.occ.dueUnixTime) }}</span>
                                        <span class="ms-1" v-if="row.occ.overdue">· {{ tt('Overdue') }}</span>
                                        <span class="ms-1 text-medium-emphasis" v-if="row.occ.paid && row.occ.paidUnixTime">· {{ tt('format.misc.paidOn', { date: formatDate(row.occ.paidUnixTime) }) }}</span>
                                    </td>
                                    <td class="text-center">
                                        <v-checkbox-btn class="d-inline-flex" :aria-label="tt('Paid?')"
                                                        :model-value="row.occ.paid" :disabled="submitting"
                                                        @update:model-value="toggleBillPaid(row.occ, !!$event)" />
                                    </td>
                                    <td class="text-end">
                                        <v-btn size="small" variant="text" :icon="true" :aria-label="tt('Edit')"
                                               :disabled="submitting || !billsById[row.occ.billId]"
                                               @click="openBillDialog(billsById[row.occ.billId])">
                                            <v-icon :icon="mdiPencilOutline" size="20" />
                                            <v-tooltip activator="parent">{{ tt('Edit') }}</v-tooltip>
                                        </v-btn>
                                    </td>
                                    </template>
                                </tr>
                                </transition-group>
                            </v-table>

                            <v-expansion-panels class="mt-6" variant="accordion" v-if="bills.length > 0">
                                <v-expansion-panel>
                                    <v-expansion-panel-title>{{ tt('All fixed bills') }} ({{ bills.length }})</v-expansion-panel-title>
                                    <v-expansion-panel-text>
                                        <v-table density="compact">
                                            <tbody>
                                            <tr :key="bill.id" v-for="bill in bills">
                                                <td>
                                                    <span>{{ bill.name }}</span>
                                                    <v-chip class="ms-2" size="x-small" v-if="!bill.active">{{ tt('Inactive') }}</v-chip>
                                                </td>
                                                <td class="text-end">{{ formatCents(bill.expectedAmount, currencyOf(bill.accountId)) }}</td>
                                                <td>{{ tt('format.misc.dueDayNumber', { day: bill.dueDay }) }}</td>
                                                <td>{{ formatBillRange(bill) }}</td>
                                                <td class="text-end">
                                                    <v-btn size="small" variant="text" :icon="true" :aria-label="tt('Edit')"
                                                           :disabled="submitting" @click="openBillDialog(bill)">
                                                        <v-icon :icon="mdiPencilOutline" size="20" />
                                                        <v-tooltip activator="parent">{{ tt('Edit') }}</v-tooltip>
                                                    </v-btn>
                                                    <v-btn size="small" variant="text" color="error" :icon="true" :aria-label="tt('Delete')"
                                                           :disabled="submitting" @click="deleteBill(bill)">
                                                        <v-icon :icon="mdiDeleteOutline" size="20" />
                                                        <v-tooltip activator="parent">{{ tt('Delete') }}</v-tooltip>
                                                    </v-btn>
                                                </td>
                                            </tr>
                                            </tbody>
                                        </v-table>
                                    </v-expansion-panel-text>
                                </v-expansion-panel>
                            </v-expansion-panels>
                            </div>
                        </v-card-text>
                    </v-card>
                </v-col>
            </v-row>

            <v-dialog width="560" v-model="showBillDialog">
                <v-card class="pa-2">
                    <template #title>{{ billForm.id ? tt('Edit fixed bill') : tt('New fixed bill') }}</template>
                    <v-card-text>
                        <v-row>
                            <v-col cols="12">
                                <v-text-field :label="tt('Name')" :placeholder="tt('e.g. Rent')" :counter="255" v-model="billForm.name" />
                            </v-col>
                            <v-col cols="12" sm="8">
                                <amount-input :label="tt('Expected amount')" :currency="currencyOf(billForm.accountId)" :show-currency="true"
                                              :persistent-placeholder="true" v-model="billForm.expectedAmount" />
                            </v-col>
                            <v-col cols="12" sm="4">
                                <v-text-field :label="tt('Due day')" type="number" min="1" max="31" v-model.number="billForm.dueDay" />
                            </v-col>
                            <v-col cols="12">
                                <v-select :label="tt('Account (optional)')" item-title="name" item-value="id" clearable
                                          :items="billAccounts" v-model="billForm.accountId" />
                            </v-col>
                            <v-col cols="12">
                                <div class="d-flex align-center ga-2">
                                    <div class="flex-grow-1">
                                        <two-column-select primary-key-field="id" primary-value-field="id" primary-title-field="name"
                                                 primary-icon-field="icon" primary-icon-type-field="iconType" primary-icon-type="category" primary-color-field="color"
                                                 primary-hidden-field="hidden" primary-sub-items-field="subCategories"
                                                 secondary-key-field="id" secondary-value-field="id" secondary-title-field="name"
                                                 secondary-icon-field="icon" secondary-icon-type-field="iconType" secondary-icon-type="category" secondary-color-field="color"
                                                 secondary-hidden-field="hidden"
                                                 :enable-filter="true" :filter-placeholder="tt('Find category')" :filter-no-items-text="tt('No available category')"
                                                 :show-selection-primary-text="true"
                                                 :custom-selection-primary-text="getTransactionPrimaryCategoryName(billForm.categoryId, categoriesStore.allTransactionCategories[CategoryType.Expense])"
                                                 :custom-selection-secondary-text="getTransactionSecondaryCategoryName(billForm.categoryId, categoriesStore.allTransactionCategories[CategoryType.Expense])"
                                                 :label="tt('Category (optional)')" :placeholder="tt('Category (optional)')"
                                                 :items="categoriesStore.allTransactionCategories[CategoryType.Expense] || []"
                                                 v-model="billForm.categoryId" />
                                    </div>
                                    <v-btn variant="text" :disabled="!billForm.categoryId" @click="billForm.categoryId = null">{{ tt('Clear') }}</v-btn>
                                </div>
                            </v-col>
                            <v-col cols="6">
                                <v-text-field :label="tt('First month')" type="month" v-model="billForm.startMonth" />
                            </v-col>
                            <v-col cols="6">
                                <v-text-field :label="tt('Last month (optional)')" type="month" clearable v-model="billForm.endMonth" />
                            </v-col>
                            <v-col cols="12">
                                <v-switch color="primary" :label="tt('Bill active')" hide-details v-model="billForm.active" />
                            </v-col>
                        </v-row>
                    </v-card-text>
                    <v-card-actions class="justify-end">
                        <v-btn variant="text" :disabled="submitting" @click="showBillDialog = false">{{ tt('Cancel') }}</v-btn>
                        <v-btn color="primary" variant="flat" :loading="submitting" :disabled="!canSaveBill || submitting" @click="saveBill">{{ tt('Save') }}</v-btn>
                    </v-card-actions>
                </v-card>
            </v-dialog>

            <v-dialog width="460" v-model="showBillPayment">
                <v-card class="pa-2">
                    <template #title>{{ tt('Pay bill') }}</template>
                    <template #subtitle>{{ billPayment.occurrence?.name }}</template>
                    <v-card-text>
                        <v-row>
                            <v-col cols="12" sm="7">
                                <amount-input :label="tt('Amount paid')" :currency="currencyOf(billPayment.accountId)" :show-currency="true"
                                              :persistent-placeholder="true" v-model="billPayment.amount" />
                            </v-col>
                            <v-col cols="12" sm="5">
                                <v-text-field :label="tt('Payment date')" type="date" v-model="billPayment.date" />
                            </v-col>
                            <v-col cols="12">
                                <v-switch color="primary" hide-details :label="tt('Add the expense')" v-model="billPayment.createExpense" />
                                <div class="text-caption text-medium-emphasis">{{ tt('billPaymentExpenseHint') }}</div>
                            </v-col>
                            <template v-if="billPayment.createExpense">
                                <v-col cols="12">
                                    <v-select :label="tt('Pay with account')" item-title="name" item-value="id"
                                              :items="availableAccounts" v-model="billPayment.accountId" />
                                </v-col>
                                <v-col cols="12">
                                    <two-column-select primary-key-field="id" primary-value-field="id" primary-title-field="name"
                                             primary-icon-field="icon" primary-icon-type-field="iconType" primary-icon-type="category" primary-color-field="color"
                                             primary-hidden-field="hidden" primary-sub-items-field="subCategories"
                                             secondary-key-field="id" secondary-value-field="id" secondary-title-field="name"
                                             secondary-icon-field="icon" secondary-icon-type-field="iconType" secondary-icon-type="category" secondary-color-field="color"
                                             secondary-hidden-field="hidden"
                                             :enable-filter="true" :filter-placeholder="tt('Find category')" :filter-no-items-text="tt('No available category')"
                                             :show-selection-primary-text="true"
                                             :custom-selection-primary-text="getTransactionPrimaryCategoryName(billPayment.categoryId, categoriesStore.allTransactionCategories[CategoryType.Expense])"
                                             :custom-selection-secondary-text="getTransactionSecondaryCategoryName(billPayment.categoryId, categoriesStore.allTransactionCategories[CategoryType.Expense])"
                                             :label="tt('Category')" :placeholder="tt('Category')"
                                             :items="categoriesStore.allTransactionCategories[CategoryType.Expense] || []"
                                             v-model="billPayment.categoryId" />
                                    <div class="text-caption text-warning" v-if="!billPayment.categoryId">{{ tt('Choose a category to save.') }}</div>
                                </v-col>
                            </template>
                        </v-row>
                    </v-card-text>
                    <v-card-actions class="justify-end">
                        <v-btn variant="text" :disabled="submitting" @click="showBillPayment = false">{{ tt('Cancel') }}</v-btn>
                        <v-btn color="primary" variant="flat" :loading="submitting" :disabled="!canPayBill || submitting" @click="payBill">{{ tt('Mark as paid') }}</v-btn>
                    </v-card-actions>
                </v-card>
            </v-dialog>

            <v-dialog width="460" v-model="showPaymentDialog">
                <v-card class="pa-2">
                    <template #title>{{ tt('Pay statement') }}</template>
                    <template #subtitle>{{ paymentForm.cardName }} · {{ paymentForm.reference }}</template>
                    <v-card-text>
                        <v-row>
                            <v-col cols="12" sm="7">
                                <amount-input :label="tt('Amount paid')" :currency="paymentForm.currency" :show-currency="true"
                                              :persistent-placeholder="true" v-model="paymentForm.amount" />
                            </v-col>
                            <v-col cols="12" sm="5">
                                <v-text-field :label="tt('Payment date')" type="date" v-model="paymentForm.date" />
                            </v-col>
                            <v-col cols="12">
                                <v-switch color="primary" hide-details :label="tt('Create the transfer')" v-model="paymentForm.createTransfer" />
                                <div class="text-caption text-medium-emphasis">{{ tt('cardPaymentTransferHint') }}</div>
                            </v-col>
                            <v-col cols="12" v-if="paymentForm.createTransfer">
                                <v-select :label="tt('Pay with account')" item-title="name" item-value="id"
                                          :items="paymentSources" :no-data-text="tt('No account in this currency')"
                                          v-model="paymentForm.sourceAccountId" />
                            </v-col>
                        </v-row>
                    </v-card-text>
                    <v-card-actions class="justify-end">
                        <v-btn variant="text" :disabled="submitting" @click="showPaymentDialog = false">{{ tt('Cancel') }}</v-btn>
                        <v-btn color="primary" variant="flat" :loading="submitting" :disabled="!canPay || submitting" @click="payStatement">{{ tt('Mark as paid') }}</v-btn>
                    </v-card-actions>
                </v-card>
            </v-dialog>

            <v-dialog width="640" scrollable v-model="showStatementCheck">
                <v-card class="pa-2">
                    <template #title>{{ tt('Check statement PDF') }}</template>
                    <template #subtitle>{{ statementCheckCard?.name }} · {{ String(month).padStart(2, '0') }}/{{ year }}</template>
                    <v-card-text>
                        <StatementCheckPanel v-if="statementCheckCard" :account-id="statementCheckCard.accountId"
                                             :currency="statementCheckCard.currency" :year="year" :month="month"
                                             @error="handleError($event, 'Unable to check the statement')" />
                    </v-card-text>
                    <v-card-actions class="justify-end">
                        <v-btn variant="text" @click="showStatementCheck = false">{{ tt('Close') }}</v-btn>
                    </v-card-actions>
                </v-card>
            </v-dialog>

            <v-dialog width="460" v-model="showTotalDialog">
                <v-card class="pa-2">
                    <template #title>{{ tt('Statement total') }}</template>
                    <template #subtitle>{{ totalForm.cardName }} · {{ totalForm.reference }}</template>
                    <v-card-text>
                        <v-alert class="mb-4" type="warning" variant="tonal" density="compact" v-if="totalForm.openingDebt > 0">
                            <div>{{ tt('format.misc.cardOpeningDebtWarning', { amount: formatCents(totalForm.openingDebt, totalForm.currency) }) }}</div>
                            <v-btn class="mt-2" size="small" variant="outlined" :disabled="submitting" @click="clearOpeningDebt">{{ tt('Clear opening balance') }}</v-btn>
                        </v-alert>
                        <amount-input :label="tt('Statement total')" :currency="totalForm.currency" :show-currency="true"
                                      :persistent-placeholder="true" v-model="totalForm.total" />
                        <div class="text-caption text-medium-emphasis mt-3">{{ tt('cardTotalHint') }}</div>
                    </v-card-text>
                    <v-card-actions class="justify-end">
                        <v-btn variant="text" :disabled="submitting" @click="showTotalDialog = false">{{ tt('Cancel') }}</v-btn>
                        <v-btn color="primary" variant="flat" :loading="submitting" :disabled="!canSaveTotal || submitting" @click="saveTotal">{{ tt('Save') }}</v-btn>
                    </v-card-actions>
                </v-card>
            </v-dialog>

            <CardTotalsDialog v-model="showCardTotals" :cards="cards" :year="year" :month="month" :month-label="monthLabel"
                              @changed="refreshLedger" @saved="desktopPageStore.addToast('Card totals saved')"
                              @error="handleError($event, 'Unable to update the statement')" />

            <v-dialog width="420" v-model="showCardDialog">
                <v-card class="pa-2">
                    <template #title>{{ cardForm.name }}</template>
                    <v-card-text>
                        <div class="text-medium-emphasis mb-4" v-if="totalAfterDays">{{ tt('cardTotalNeedsDays') }}</div>
                        <v-row>
                            <v-col cols="6">
                                <v-text-field :label="tt('Closing day')" type="number" min="1" max="31" :model-value="cardForm.closingDay || ''" @update:model-value="cardForm.closingDay = Number($event)" />
                            </v-col>
                            <v-col cols="6">
                                <v-text-field :label="tt('Due day')" type="number" min="1" max="31" :model-value="cardForm.dueDay || ''" @update:model-value="cardForm.dueDay = Number($event)" />
                            </v-col>
                        </v-row>
                        <div class="text-medium-emphasis" v-if="cardDaysHint">{{ cardDaysHint }}</div>
                    </v-card-text>
                    <v-card-actions>
                        <v-btn variant="text" color="error" :disabled="submitting" v-if="cardForm.configured" @click="deleteCardSettings">{{ tt('Remove') }}</v-btn>
                        <v-spacer/>
                        <v-btn variant="text" :disabled="submitting" @click="showCardDialog = false">{{ tt('Cancel') }}</v-btn>
                        <v-btn color="primary" variant="flat" :loading="submitting" :disabled="!canSaveCard || submitting" @click="saveCardSettings">{{ tt('Save') }}</v-btn>
                    </v-card-actions>
                </v-card>
            </v-dialog>
        </template>
    </main-page-layout>
</template>

<script setup lang="ts">
import EmptyState from '@/components/common/EmptyState.vue';
import StatementCheckPanel from '@/components/common/StatementCheckPanel.vue';
import BillsCalendar from '@/components/common/BillsCalendar.vue';
import CardTotalsDialog from '@/components/desktop/CardTotalsDialog.vue';
import BillsCardBlock from '@/components/common/BillsCardBlock.vue';
import BillsDayItems from '@/components/common/BillsDayItems.vue';
import BillsSummary from '@/components/common/BillsSummary.vue';
import ExplainTip from '@/components/desktop/ExplainTip.vue';
import BillsViewToggle from '@/components/common/BillsViewToggle.vue';
import { ref, computed, watch, onMounted, onBeforeUnmount, nextTick, useTemplateRef, type ComponentPublicInstance } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import { announceBillPaid } from '@/lib/announce_saved.ts';
import { useCountUp } from '@/lib/count_up.ts';
import { sumByCurrency, withLinkedAccount } from '@/lib/finance/linked.ts';

import { useAccountsStore } from '@/stores/account.ts';
import { useTransactionCategoriesStore } from '@/stores/transactionCategory.ts';
import { useUserStore } from '@/stores/user.ts';
import { useTransactionsStore } from '@/stores/transaction.ts';
import { useOverviewStore } from '@/stores/overview.ts';
import { useStatisticsStore } from '@/stores/statistics.ts';
import { useExplorersStore } from '@/stores/explorer.ts';
import { useDesktopPageStore } from '@/stores/desktopPage.ts';

import { CategoryType } from '@/core/category.ts';
import { getTransactionPrimaryCategoryName, getTransactionSecondaryCategoryName } from '@/lib/category.ts';
import { TRANSACTION_MAX_AMOUNT } from '@/consts/transaction.ts';
import type {
    CardResponse,
    CardStatementResponse,
    RecurringBillResponse,
    RecurringBillOccurrenceResponse
} from '@/models/finance_bills.ts';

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
    type BillsCalendarItem,
    type BillsViewMode
} from '@/lib/bills_calendar.ts';
import { parseBigDecimal } from '@/lib/numeral.ts';
import { getCurrentDateTime, getYearMonthDayDateTime, parseDateTimeFromUnixTime } from '@/lib/datetime.ts';
import {
    CARD_PAYMENT_LAST_SOURCE_KEY,
    getCardPaymentSourceAccounts,
    getCardPaymentUnixTime,
    pickCardPaymentSourceAccount,
    toDateInputValue
} from '@/lib/finance/cardPayment.ts';
import {
    billFormFrom,
    canSaveBillForm,
    canSaveCardForm,
    cardDaysHintKey,
    emptyBillForm,
    isIntegerBetween,
    pickBillPaymentAccount,
    toBillSaveRequest,
    type BillForm,
    type CardForm
} from '@/lib/bill_form.ts';

import {
    mdiPlus,
    mdiRefresh,
    mdiChevronLeft,
    mdiChevronRight,
    mdiPencilOutline,
    mdiDeleteOutline,
    mdiCalendarEdit,
    mdiFilePdfBox,
    mdiCashEdit
} from '@mdi/js';

interface PaymentForm {
    accountId: string;
    cardName: string;
    currency: string;
    year: number;
    month: number;
    reference: string;
    amount: number;
    date: string;
    sourceAccountId: string;
    createTransfer: boolean;
    wasOverdue?: boolean;
}

const { tt, formatAmountToLocalizedNumeralsWithCurrency, formatDateTimeToGregorianLikeLongYearMonth, formatDateTimeToShortDate } = useI18n();

const accountsStore = useAccountsStore();
const categoriesStore = useTransactionCategoriesStore();
const userStore = useUserStore();
const transactionsStore = useTransactionsStore();
const overviewStore = useOverviewStore();
const statisticsStore = useStatisticsStore();
const explorersStore = useExplorersStore();
const desktopPageStore = useDesktopPageStore();

const today = new Date();
const content = useTemplateRef<ComponentPublicInstance>('content');

const loading = ref<boolean>(true);
const submitting = ref<boolean>(false);
const year = ref<number>(today.getFullYear());
const month = ref<number>(today.getMonth() + 1);
const cards = ref<CardResponse[]>([]);
const occurrences = ref<RecurringBillOccurrenceResponse[]>([]);
const bills = ref<RecurringBillResponse[]>([]);
const plans = ref<InstallmentPlanResponse[]>([]);
const viewMode = ref<BillsViewMode>(readBillsViewMode());
const selectedDay = ref<number | null>(null);
const showBillDialog = ref<boolean>(false);
const showCardDialog = ref<boolean>(false);
const billForm = ref<BillForm>(emptyBillForm(year.value, month.value));
const cardForm = ref<CardForm>({ accountId: '', name: '', configured: false, closingDay: 0, dueDay: 0 });
const showTotalDialog = ref<boolean>(false);
const showCardTotals = ref<boolean>(false);
const totalForm = ref<{ accountId: string, cardName: string, currency: string, year: number, month: number, reference: string, total: number, openingDebt: number, openingTransactionId: string }>({ accountId: '', cardName: '', currency: '', year: 0, month: 0, reference: '', total: 0, openingDebt: 0, openingTransactionId: '' });
// The days dialog was opened by "Inform total": the total is asked right after it.
const totalAfterDays = ref<boolean>(false);
const showPaymentDialog = ref<boolean>(false);
const showStatementCheck = ref<boolean>(false);
const statementCheckCard = ref<CardResponse | null>(null);
const showBillPayment = ref<boolean>(false);
const billPayment = ref<{ occurrence: RecurringBillOccurrenceResponse | null, amount: number, date: string, createExpense: boolean, accountId: string, categoryId: string | null }>({ occurrence: null, amount: 0, date: '', createExpense: true, accountId: '', categoryId: null });
const paymentForm = ref<PaymentForm>({ accountId: '', cardName: '', currency: '', year: 0, month: 0, reference: '', amount: 0, date: '', sourceAccountId: '', createTransfer: true });

const defaultCurrency = computed<string>(() => userStore.currentUserDefaultCurrency);

const monthLabel = computed<string>(() => formatDateTimeToGregorianLikeLongYearMonth(getYearMonthDayDateTime(year.value, month.value, 1)));

const billsById = computed<Record<string, RecurringBillResponse>>(() => {
    const result: Record<string, RecurringBillResponse> = {};

    for (const bill of bills.value) {
        result[bill.id] = bill;
    }

    return result;
});

const firstDayOfWeek = computed<number>(() => userStore.currentUserFirstDayOfWeek);

const calendarItems = computed<BillsCalendarItem[]>(() => buildCalendarItems(occurrences.value, cards.value, plans.value, accountId => currencyOf(accountId)));
const itemsByDay = computed(() => groupItemsByDay(calendarItems.value, year.value, month.value));
const summary = computed(() => summarizeBills(calendarItems.value, year.value, month.value, undefined, true));
// The total counts to its new value after a payment. Another month shows its own at once.
let lastToPay: { month: string, value: number } | null = null;
const shownMonth = (): string => `${year.value}-${month.value}`;
const countedToPay = useCountUp(() => loading.value ? null : summary.value.toPayByCurrency[defaultCurrency.value] ?? 0,
    () => lastToPay?.month === shownMonth() ? lastToPay.value : null,
    value => lastToPay = { month: shownMonth(), value });
const shownSummary = computed(() => {
    const toPayByCurrency = summary.value.toPayByCurrency;

    if (!toPayByCurrency[defaultCurrency.value]) {
        return summary.value;
    }

    return { ...summary.value, toPayByCurrency: { ...toPayByCurrency, [defaultCurrency.value]: countedToPay.value } };
});

// What is still to be paid stays on top; what is paid goes under its own header.
const billRows = computed<{ key: string, occ?: RecurringBillOccurrenceResponse }[]>(() => {
    const toRow = (occ: RecurringBillOccurrenceResponse) => ({ key: occ.id, occ });
    const unpaid = occurrences.value.filter(occ => !occ.paid).map(toRow);
    const paid = occurrences.value.filter(occ => occ.paid).map(toRow);

    return paid.length ? [...unpaid, { key: 'paid-header' }, ...paid] : unpaid;
});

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

onBeforeUnmount(() => window.clearTimeout(paidTimer));

// Another month or view slides in from its side, once its content is there.
let slideFrom = 0;

function slideIn(): void {
    const offset = slideFrom;
    slideFrom = 0;

    if (!offset || window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
        return;
    }

    nextTick(() => content.value?.$el.animate([{ opacity: 0, transform: `translateX(${offset}px)` }, { opacity: 1, transform: 'none' }],
        { duration: 220, easing: 'cubic-bezier(0.2, 0.8, 0.2, 1)' }));
}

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

        if (card) {
            toggleCardPaid(card, paid);
        }
    }
}

// One total per currency: amounts in different currencies are never added together.
const unpaidTotals = computed<{ currency: string, amount: number }[]>(() => sumByCurrency(occurrences.value.filter(occ => !occ.paid)
    .map(occ => ({ currency: currencyOf(occ.accountId), amount: occ.expectedAmount }))));

const availableAccounts = computed(() => accountsStore.allVisiblePlainAccounts.map(account => ({ id: account.id, name: account.name })));
// The account a bill already points to stays in its form after being hidden, so it shows its name.
const billAccounts = computed(() => withLinkedAccount(accountsStore.allVisiblePlainAccounts, billForm.value.accountId, accountsStore.allAccountsMap)
    .map(account => ({ id: account.id, name: account.name })));

const paymentSources = computed(() => getCardPaymentSourceAccounts(accountsStore.allVisiblePlainAccounts, paymentForm.value.currency)
    .map(account => ({ id: account.id, name: account.name })));

const canSaveBill = computed<boolean>(() => canSaveBillForm(billForm.value));

const canPay = computed<boolean>(() => {
    const f = paymentForm.value;

    if (!isIntegerBetween(f.amount, 0, TRANSACTION_MAX_AMOUNT) || !getCardPaymentUnixTime(f.date)) {
        return false;
    }

    return !f.createTransfer || (f.amount > 0 && !!f.sourceAccountId);
});

const canSaveCard = computed<boolean>(() => canSaveCardForm(cardForm.value));

const cardDaysHint = computed<string>(() => {
    const key = cardDaysHintKey(cardForm.value);
    return key ? tt(key) : '';
});

const canPayBill = computed<boolean>(() => {
    const f = billPayment.value;

    if (!isIntegerBetween(f.amount, 0, TRANSACTION_MAX_AMOUNT) || !getCardPaymentUnixTime(f.date)) {
        return false;
    }

    return !f.createExpense || (f.amount > 0 && !!f.accountId && !!f.categoryId);
});

function getAccountName(accountId: string): string {
    return accountsStore.allAccountsMap[accountId]?.name ?? '';
}

function currencyOf(accountId: string | null): string {
    return (accountId && accountsStore.allAccountsMap[accountId]?.currency) || defaultCurrency.value;
}

function formatCents(cents: number, currency: string): string {
    return formatAmountToLocalizedNumeralsWithCurrency(parseBigDecimal(cents), currency);
}

// App date format and time zone, not the browser's (same rule as the installments page, #65).
function formatDate(unixTime?: number): string {
    if (!unixTime) {
        return '';
    }

    return formatDateTimeToShortDate(parseDateTimeFromUnixTime(unixTime));
}

function formatBillRange(bill: RecurringBillResponse): string {
    const start = `${String(bill.startMonth).padStart(2, '0')}/${bill.startYear}`;

    if (!bill.endYear) {
        return tt('format.misc.sinceMonth', { start });
    }

    return `${start} – ${String(bill.endMonth).padStart(2, '0')}/${bill.endYear}`;
}

function handleError(error: unknown, fallback: string): void {
    const e = error as { response?: { data?: { errorMessage?: string } }, processed?: boolean, isUpToDate?: boolean };

    // A forced reload rejects when nothing changed, which is not a failure.
    if (e?.isUpToDate) {
        return;
    }

    if (e?.response?.data?.errorMessage) {
        desktopPageStore.addErrorToast({ error: e.response.data as never });
    } else if (!e?.processed) {
        desktopPageStore.addErrorToast(fallback);
    }
}

function addToCalendar(): void {
    downloadDueDatesCalendar(cards.value, {
        bill: name => tt('format.misc.calendarBill', { name }),
        statement: name => tt('format.misc.calendarStatement', { name })
    }).then(added => {
        desktopPageStore.addToast(added ? 'Calendar file downloaded' : 'There are no fixed bills or cards to add');
    }).catch(error => {
        handleError(error, 'Unable to retrieve bills and statements');
    });
}

function reload(): Promise<void> {
    loading.value = true;
    const req = { year: year.value, month: month.value };

    return Promise.all([
        accountsStore.loadAllAccounts({ force: false }),
        categoriesStore.loadAllCategories({ force: false }),
        services.getFinanceCards(req),
        services.getRecurringBillOccurrences(req),
        services.getAllRecurringBills(),
        services.getAllInstallmentPlans().then(response => response.data?.result ?? []).catch(() => [] as InstallmentPlanResponse[])
    ]).then(([, , cardsResponse, occurrencesResponse, billsResponse, plansResponse]) => {
        cards.value = cardsResponse.data?.result ?? [];
        occurrences.value = occurrencesResponse.data?.result ?? [];
        bills.value = billsResponse.data?.result ?? [];
        plans.value = plansResponse;
        pickDefaultDay();
        slideIn();
    }).catch(error => {
        handleError(error, 'Unable to retrieve bills and statements');
    }).finally(() => {
        loading.value = false;
    });
}

function shiftMonth(delta: number): void {
    const date = new Date(year.value, month.value - 1 + delta, 1);
    year.value = date.getFullYear();
    month.value = date.getMonth() + 1;
    slideFrom = delta > 0 ? 26 : -26;
    reload();
}

function replaceCardStatement(accountId: string, statement: CardStatementResponse): void {
    cards.value = cards.value.map(card => card.accountId === accountId ? { ...card, statement } : card);
}

const canSaveTotal = computed<boolean>(() => totalForm.value.total >= 0 && totalForm.value.total <= TRANSACTION_MAX_AMOUNT);

function openTotalDialog(card: CardResponse): void {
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
        total: statement.declaredTotal,
        openingDebt: card.openingDebt,
        openingTransactionId: card.openingTransactionId
    };
    showTotalDialog.value = true;
}

function informTotal(card: CardResponse): void {
    if (card.configured) {
        openTotalDialog(card);
        return;
    }

    openCardDialog(card);
    totalAfterDays.value = true;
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

    if (!canSaveTotal.value) {
        return;
    }

    submitting.value = true;

    services.setFinanceCardStatementTotal({ accountId: f.accountId, year: f.year, month: f.month, total: f.total }).then(response => {
        if (response.data?.result) {
            replaceCardStatement(f.accountId, response.data.result);
        }
        showTotalDialog.value = false;
        return refreshLedger();
    }).catch(error => {
        handleError(error, 'Unable to update the statement');
    }).finally(() => {
        submitting.value = false;
    });
}

// Balances and the category created on first use come from the server.
// The page reloads after the forced loads: a load in progress is shared, and would fail the reload.
function refreshLedger(): Promise<void> {
    invalidateLedgerStores();
    return ignoreUpToDate([accountsStore.loadAllAccounts({ force: true }), categoriesStore.loadAllCategories({ force: true })])
        .catch(error => handleError(error, 'Unable to retrieve bills and statements'))
        .then(() => reload());
}

function toggleCardPaid(card: CardResponse, paid: boolean): void {
    if (!card.statement) {
        return;
    }

    if (paid) {
        openPaymentDialog(card, card.statement);
        return;
    }

    const hadTransfer = card.statement.paymentTransferCreated;
    submitting.value = true;

    services.unmarkFinanceCardStatementPaid({ accountId: card.accountId, year: card.statement.year, month: card.statement.month }).then(response => {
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

function openStatementCheck(card: CardResponse): void {
    statementCheckCard.value = card;
    showStatementCheck.value = true;
}

function openPaymentDialog(card: CardResponse, statement: CardStatementResponse): void {
    const sources = getCardPaymentSourceAccounts(accountsStore.allVisiblePlainAccounts, card.currency);

    paymentForm.value = {
        accountId: card.accountId,
        cardName: card.name,
        currency: card.currency,
        year: statement.year,
        month: statement.month,
        reference: `${String(statement.month).padStart(2, '0')}/${statement.year}`,
        amount: Math.max(statement.amount, 0),
        date: toDateInputValue(new Date()),
        sourceAccountId: pickCardPaymentSourceAccount(sources, readLastPaymentSource()),
        createTransfer: true,
        wasOverdue: statement.overdue
    };
    showPaymentDialog.value = true;
}

function invalidateLedgerStores(): void {
    accountsStore.updateAccountListInvalidState(true);
    transactionsStore.updateTransactionListInvalidState(true);
    overviewStore.updateTransactionOverviewInvalidState(true);
    statisticsStore.updateTransactionStatisticsInvalidState(true);
    explorersStore.updateTransactionExplorerInvalidState(true);
}

function payStatement(): void {
    if (!canPay.value) {
        return;
    }

    const f = paymentForm.value;
    submitting.value = true;

    services.markFinanceCardStatementPaid({
        accountId: f.accountId,
        year: f.year,
        month: f.month,
        paidAmount: f.amount,
        paidUnixTime: getCardPaymentUnixTime(f.date),
        createTransfer: f.createTransfer,
        sourceAccountId: f.createTransfer ? f.sourceAccountId : undefined
    }).then(response => {
        if (response.data?.result) {
            replaceCardStatement(f.accountId, response.data.result);
            flashPaid('', f.accountId);
        }
        const announced = announceBillPaid({ kind: 'statement', wasOverdue: !!f.wasOverdue, statementPaidUnixTime: response.data?.result?.paidUnixTime });

        if (f.createTransfer) {
            rememberPaymentSource(f.sourceAccountId);
            invalidateLedgerStores();

            if (!announced) {
                desktopPageStore.addToast('Statement paid and transfer created');
            }
        }
        showPaymentDialog.value = false;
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

    if (paid) {
        const accountIds = availableAccounts.value.map(account => account.id);

        billPayment.value = {
            occurrence: occ,
            amount: occ.expectedAmount,
            date: toDateInputValue(new Date()),
            createExpense: true,
            accountId: pickBillPaymentAccount(accountIds, occ.accountId, readLastPaymentSource()),
            categoryId: occ.categoryId && occ.categoryId !== '0' ? occ.categoryId : null
        };
        showBillPayment.value = true;
        return;
    }

    submitting.value = true;

    services.unmarkRecurringBillPaid({ id: occ.id }).then(response => {
        replaceOccurrence(response.data?.result);

        if (occ.hasExpense) {
            invalidateLedgerStores();
            desktopPageStore.addToast('Payment unmarked and entry deleted');
        }
    }).catch(error => {
        handleError(error, 'Unable to update the bill');
    }).finally(() => {
        submitting.value = false;
    });
}

function replaceOccurrence(updated: RecurringBillOccurrenceResponse | undefined): void {
    if (updated) {
        occurrences.value = occurrences.value.map(item => item.id === updated.id ? updated : item);
    }
}

function payBill(): void {
    const f = billPayment.value;

    if (!f.occurrence || !canPayBill.value) {
        return;
    }

    submitting.value = true;

    services.markRecurringBillPaid({
        id: f.occurrence.id,
        paidAmount: f.amount,
        paidUnixTime: getCardPaymentUnixTime(f.date),
        createExpense: f.createExpense,
        accountId: f.createExpense ? f.accountId : undefined,
        categoryId: f.createExpense ? f.categoryId ?? undefined : undefined
    }).then(response => {
        replaceOccurrence(response.data?.result);
        flashPaid(response.data?.result?.id ?? '', '');

        const announced = announceBillPaid({ kind: 'bill', wasOverdue: !!f.occurrence?.overdue });

        if (f.createExpense) {
            rememberPaymentSource(f.accountId);
            invalidateLedgerStores();

            if (!announced) {
                desktopPageStore.addToast('Bill paid and entry added');
            }
        }

        showBillPayment.value = false;
    }).catch(error => {
        handleError(error, 'Unable to update the bill');
    }).finally(() => {
        submitting.value = false;
    });
}

function openBillDialog(bill?: RecurringBillResponse): void {
    billForm.value = bill ? billFormFrom(bill) : emptyBillForm(year.value, month.value);
    showBillDialog.value = true;
}

function saveBill(): void {
    if (!canSaveBill.value) {
        return;
    }

    const req = toBillSaveRequest(billForm.value);
    submitting.value = true;

    (req.id ? services.modifyRecurringBill(req) : services.addRecurringBill(req)).then(() => {
        showBillDialog.value = false;
        desktopPageStore.addToast('Fixed bill saved');
        return reload();
    }).catch(error => {
        handleError(error, 'Unable to save the fixed bill');
    }).finally(() => {
        submitting.value = false;
    });
}

function deleteBill(bill: RecurringBillResponse): void {
    if (!window.confirm(tt('format.misc.deleteFixedBillConfirm', { name: bill.name }))) {
        return;
    }

    submitting.value = true;

    services.deleteRecurringBill({ id: bill.id }).then(() => {
        desktopPageStore.addToast('Fixed bill deleted');
        return reload();
    }).catch(error => {
        handleError(error, 'Unable to delete the fixed bill');
    }).finally(() => {
        submitting.value = false;
    });
}

function openCardDialog(card: CardResponse): void {
    totalAfterDays.value = false;
    cardForm.value = {
        accountId: card.accountId,
        name: card.name,
        configured: card.configured,
        closingDay: card.configured ? card.closingDay : 0,
        dueDay: card.configured ? card.dueDay : 0
    };
    showCardDialog.value = true;
}

function saveCardSettings(): void {
    if (!canSaveCard.value) {
        return;
    }

    const f = cardForm.value;
    submitting.value = true;

    services.saveFinanceCardSettings({ accountId: f.accountId, closingDay: f.closingDay, dueDay: f.dueDay }).then(() => {
        showCardDialog.value = false;
        desktopPageStore.addToast('Card days saved');
        return reload().then(() => {
            const card = cards.value.find(c => c.accountId === f.accountId);

            if (totalAfterDays.value && card) {
                openTotalDialog(card);
            }
        });
    }).catch(error => {
        handleError(error, 'Unable to save the card days');
    }).finally(() => {
        submitting.value = false;
    });
}

function deleteCardSettings(): void {
    submitting.value = true;

    services.deleteFinanceCardSettings({ accountId: cardForm.value.accountId }).then(() => {
        showCardDialog.value = false;
        return reload();
    }).catch(error => {
        handleError(error, 'Unable to save the card days');
    }).finally(() => {
        submitting.value = false;
    });
}

onMounted(() => {
    reload();
});
</script>

<style>
.month-label {
    min-width: 10rem;
    text-align: center;
}

.month-label::first-letter {
    text-transform: uppercase;
}

.bills-paid-check {
    flex: 0 0 auto;
    width: auto;
}

.bills-paid-check .v-label {
    white-space: nowrap;
}

.bills-card-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
    gap: 16px;
}
</style>

<style scoped>
.bills-paid-header th {
    height: 36px !important;
    font-size: 0.875rem;
    opacity: 0.7;
}

@keyframes bills-just-paid {
    0%, 35% {
        background-color: rgba(var(--v-theme-primary), 0.22);
    }
}

@media (prefers-reduced-motion: no-preference) {
    /* The blocks rise one after the other when the screen is opened from the menu. */
    html[data-ebk-nav='enter'] .bills-block {
        animation: ebk-rise var(--ebk-rise-time) var(--ebk-ease-in) backwards;
        animation-delay: var(--ebk-step-gap);
    }

    html[data-ebk-nav='enter'] .bills-block--2 {
        animation-delay: 60ms;
    }

    html[data-ebk-nav='enter'] .bills-block--3 {
        animation-delay: 90ms;
    }

    html[data-ebk-nav='enter'] .bills-block--4 {
        animation-delay: 120ms;
    }

    html[data-ebk-nav='enter'] .bills-block--5 {
        animation-delay: 150ms;
    }

    /* The paid row goes down once the payment dialog is out of the way. */
    .bills-row-move {
        transition: transform 300ms cubic-bezier(0.2, 0.8, 0.2, 1) 150ms;
    }

    .bills-just-paid {
        animation: bills-just-paid 1.4s ease 150ms;
    }

    :deep(.bills-toggle__btn:active) {
        transform: scale(0.94);
    }
}
</style>
