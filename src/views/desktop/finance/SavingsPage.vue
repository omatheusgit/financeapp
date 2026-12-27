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
            <v-btn color="primary" variant="tonal" rounded="pill" :prepend-icon="mdiPlus"
                   :disabled="loading || submitting" data-tour="new" @click="openBoxDialog()">{{ tt('New savings box') }}</v-btn>
        </template>

        <template #content>
            <v-row class="match-height">
                <v-col cols="12">
                    <v-card>
                        <v-card-text>
                            <EmptyState illustration="piggy" :title="tt('No savings boxes yet')" :hint="tt('emptyStateSavingsHint')"
                                        v-if="!loading && boxes.length < 1" />

                            <div class="d-flex align-baseline ga-2 mb-4" v-if="boxes.length > 1">
                                <span class="text-medium-emphasis">{{ tt('Total saved') }}</span>
                                <span class="text-h5">{{ formatCents(totalSaved, defaultCurrency) }}</span>
                            </div>

                            <v-row>
                                <v-col cols="12" md="6" lg="4" :key="box.accountId" v-for="box in boxes">
                                    <v-card variant="flat" class="ebk-inner-card h-100 d-flex flex-column">
                                        <v-card-item>
                                            <template #prepend>
                                                <span class="ebk-tone-badge ebk-tone-badge--sm" :class="`ebk-tone--${getAccountTone()}`">
                                                    <ItemIcon size="32px" icon-type="account" :icon-id="box.icon" />
                                                </span>
                                            </template>
                                            <v-card-title class="text-wrap">{{ box.name }}</v-card-title>
                                            <v-card-subtitle class="text-wrap">{{ yieldLabel(box) }}</v-card-subtitle>
                                            <template #append>
                                                <v-btn density="compact" variant="text" :icon="true" :aria-label="tt('Edit')"
                                                       :disabled="submitting" @click="openBoxDialog(box)">
                                                    <v-icon :icon="mdiPencilOutline" size="20" />
                                                    <v-tooltip activator="parent">{{ tt('Edit') }}</v-tooltip>
                                                </v-btn>
                                                <v-btn density="compact" variant="text" :icon="true" :aria-label="tt('Delete')"
                                                       :disabled="submitting" @click="removeBox(box)">
                                                    <v-icon :icon="mdiDeleteOutline" size="20" />
                                                    <v-tooltip activator="parent">{{ tt('Delete') }}</v-tooltip>
                                                </v-btn>
                                            </template>
                                        </v-card-item>
                                        <v-card-text class="flex-grow-1">
                                            <div class="d-flex align-center justify-space-between ga-3 mb-3">
                                                <div>
                                                    <div class="text-h5">{{ formatCents(box.expected, box.currency) }}</div>
                                                    <div class="text-caption text-medium-emphasis" v-if="box.pendingYield">
                                                        {{ box.taxKind === 'exempt' ? tt('savingsEstimate') : tt('savingsEstimateBeforeTax') }}
                                                    </div>
                                                </div>
                                                <FinanceAssistant character="piggy" :size="64" :mood="box.expected > 0 ? 'normal' : 'empty'" />
                                            </div>
                                            <div class="d-flex justify-space-between">
                                                <span class="text-medium-emphasis">{{ tt('Deposited') }}</span>
                                                <span>{{ formatCents(box.principal, box.currency) }}</span>
                                            </div>
                                            <div class="d-flex justify-space-between">
                                                <span class="text-medium-emphasis">{{ tt('Earned') }}</span>
                                                <span>{{ formatCents(box.expected - box.principal, box.currency) }}</span>
                                            </div>
                                            <div class="savings-withdrawal" v-if="box.expected > 0">
                                                <div class="d-flex justify-space-between" v-if="box.withdrawal.iof">
                                                    <span class="text-medium-emphasis">{{ tt('IOF (estimated)') }}</span>
                                                    <span>{{ formatCents(-box.withdrawal.iof, box.currency) }}</span>
                                                </div>
                                                <div class="d-flex justify-space-between" v-if="box.withdrawal.ir">
                                                    <span class="text-medium-emphasis">{{ tt('Income tax (estimated)') }}</span>
                                                    <span>{{ formatCents(-box.withdrawal.ir, box.currency) }}</span>
                                                </div>
                                                <div class="d-flex justify-space-between" v-if="box.withdrawal.uncredited">
                                                    <span class="text-medium-emphasis">{{ tt('Yield not paid before the anniversary') }}</span>
                                                    <span>{{ formatCents(-box.withdrawal.uncredited, box.currency) }}</span>
                                                </div>
                                                <div class="d-flex justify-space-between" v-if="box.withdrawal.rule !== 'unknown' && box.withdrawal.locked">
                                                    <span class="text-medium-emphasis">{{ tt('Still locked') }}</span>
                                                    <span>{{ formatCents(-box.withdrawal.locked, box.currency) }}</span>
                                                </div>
                                                <v-divider class="my-2"/>
                                                <div class="d-flex align-center justify-space-between font-weight-bold">
                                                    <span class="d-flex align-center">
                                                        {{ box.withdrawal.rule === 'unknown' ? tt('Estimated after taxes') : tt('You can withdraw today') }}
                                                        <explain-tip :title="tt('When can I withdraw?')" :text="getWithdrawalHelp(box, tt, formatRateDate)" />
                                                    </span>
                                                    <span>{{ formatCents(box.withdrawal.rule === 'unknown' ? box.withdrawal.net : box.withdrawal.available, box.currency) }}</span>
                                                </div>
                                                <div class="text-caption text-medium-emphasis" v-if="box.withdrawal.rule !== 'unknown' && box.withdrawal.nextUnlockDate">
                                                    {{ tt('format.misc.savingsNextUnlock', { amount: formatCents(box.withdrawal.nextUnlockAmount, box.currency), date: formatRateDate(box.withdrawal.nextUnlockDate) }) }}
                                                </div>
                                                <template v-if="box.withdrawal.rule === 'unknown'">
                                                    <div class="text-caption text-warning">{{ tt('savingsUnknownRule') }}</div>
                                                    <v-btn class="px-0" variant="text" density="compact" color="primary"
                                                           :disabled="submitting" @click="openBoxDialog(box)">{{ tt('Set when I can withdraw') }}</v-btn>
                                                </template>
                                            </div>
                                            <div class="text-caption text-warning mt-2" v-if="box.rateDate && box.yieldKind !== 'none' && isRateStale(box.rateDate, new Date())">
                                                {{ tt('format.misc.savingsRateStale', { date: formatRateDate(box.rateDate) }) }}
                                            </div>
                                            <div class="text-caption text-medium-emphasis mt-2" v-else-if="!box.rateDate && box.openLots > 0 && box.yieldKind !== 'none'">{{ tt('savingsNoRateYet') }}</div>
                                            <div class="mt-2 text-warning" v-if="box.underIof">
                                                {{ tt('format.misc.savingsUnderIof', { amount: formatCents(box.underIof, box.currency), date: formatRateDate(box.iofFreeDate) }) }}
                                            </div>
                                            <v-expand-transition>
                                                <div class="savings-box-details mt-3" v-if="expanded.has(box.accountId)">
                                                    <div class="mb-2">{{ taxLabel(box.taxKind) }} · {{ assetClassLabel(box.assetClass) }}</div>
                                                    <div class="d-flex justify-space-between" v-if="box.pendingYield">
                                                        <span class="text-medium-emphasis">{{ tt('savingsConfirmed') }}</span>
                                                        <span>{{ formatCents(box.balance, box.currency) }}</span>
                                                    </div>
                                                    <div class="d-flex justify-space-between" v-if="box.monthYield">
                                                        <span class="text-medium-emphasis">{{ tt('Earned this month') }}</span>
                                                        <span>{{ formatCents(box.monthYield, box.currency) }}<span class="text-medium-emphasis" v-if="box.monthYieldEstimated"> · {{ tt('estimate') }}</span></span>
                                                    </div>
                                                <div class="mt-2" v-if="box.inflation">
                                                    <div>
                                                        {{ tt('format.misc.savingsVsIpcaMonth', { month: formatIpcaMonth(box.inflation.month), yield: formatRatePercent(box.inflation.monthYield), ipca: formatRatePercent(box.inflation.monthIpca) }) }}
                                                        <span :class="box.inflation.aboveMonth ? 'text-success' : 'text-warning'">{{ box.inflation.aboveMonth ? tt('Above inflation') : tt('Below inflation') }}</span>
                                                    </div>
                                                    <div v-if="box.inflation.has12">
                                                        {{ tt('format.misc.savingsVsIpca12', { yield: formatRatePercent(box.inflation.yield12), ipca: formatRatePercent(box.inflation.ipca12) }) }}
                                                        <span :class="box.inflation.above12 ? 'text-success' : 'text-warning'">{{ box.inflation.above12 ? tt('Above inflation') : tt('Below inflation') }}</span>
                                                    </div>
                                                </div>
                                                <div class="mt-2" v-if="box.dailyYield">
                                                    {{ tt('format.misc.savingsDailyYield', { amount: formatCents(box.dailyYield, box.currency) }) }}
                                                </div>
                                                    <div class="text-caption text-medium-emphasis" v-if="box.rateDate && !isRateStale(box.rateDate, new Date())">
                                                        {{ tt('format.misc.savingsRateDate', { date: formatRateDate(box.rateDate) }) }}
                                                    </div>
                                                <div class="mt-2 text-medium-emphasis" v-if="box.lastCheck">
                                                    {{ tt('format.misc.savingsLastCheck', { date: formatDate(box.lastCheck.checkedUnixTime) }) }}
                                                </div>
                                                <div class="mt-2 text-medium-emphasis" v-else>{{ tt('Never checked') }}</div>
                                                </div>
                                            </v-expand-transition>
                                        </v-card-text>
                                        <v-card-actions>
                                            <v-btn color="primary" variant="flat" :prepend-icon="mdiScaleBalance"
                                                   :disabled="submitting" @click="openCheckDialog(box)">{{ tt('Update value') }}</v-btn>
                                            <v-btn variant="text" :disabled="submitting" @click="openDetail(box)">{{ tt('Deposits') }}</v-btn>
                                            <v-spacer/>
                                            <v-btn variant="text" :aria-expanded="expanded.has(box.accountId)"
                                                   :append-icon="expanded.has(box.accountId) ? mdiChevronUp : mdiChevronDown"
                                                   @click="toggleDetails(box.accountId)">{{ tt('Details') }}</v-btn>
                                        </v-card-actions>
                                    </v-card>
                                </v-col>
                            </v-row>

                            <v-row class="mt-2" v-if="reserve || yieldByClass.months.length">
                                <v-col cols="12" :md="yieldByClass.months.length ? 5 : 12" v-if="reserve">
                                    <v-card variant="flat" class="ebk-inner-card h-100 savings-summary-card">
                                        <v-card-item :title="tt('Emergency reserve')" />
                                        <v-card-text>
                                            <div class="text-h6 mb-2">{{ tt('format.misc.reserveCovers', { months: formatMonths(reserve.months) }) }}</div>
                                            <v-progress-linear height="6" rounded color="primary" class="ebk-bar mb-2" :model-value="reserve.progress" />
                                            <div class="text-medium-emphasis">
                                                {{ tt('format.misc.reserveDetail', { total: formatCents(reserve.total, defaultCurrency), average: formatCents(reserve.averageExpense, defaultCurrency), target: RESERVE_TARGET_MONTHS }) }}
                                                <template v-if="reserve.estimated">{{ tt('savingsReserveEstimated') }}</template>
                                            </div>
                                        </v-card-text>
                                    </v-card>
                                </v-col>

                                <v-col cols="12" :md="reserve ? 7 : 12" v-if="yieldByClass.months.length">
                                    <v-card variant="flat" class="ebk-inner-card h-100 savings-summary-card">
                                        <v-card-item :title="tt('Yield by month')" :subtitle="tt('savingsYieldChartHint')" />
                                        <v-card-text>
                                            <v-chart autoresize class="savings-yield-chart" :option="yieldChartOptions"
                                                     :update-options="{ notMerge: true }" v-if="yieldByClass.months.length > 1" />
                                            <template v-else>
                                                <div class="text-h6">{{ formatCents(onlyMonthYield, defaultCurrency) }}</div>
                                                <div class="text-medium-emphasis">{{ formatMonth(yieldByClass.months[0]) }}</div>
                                                <div class="text-caption text-medium-emphasis mt-2">{{ tt('savingsYieldChartLater') }}</div>
                                            </template>
                                        </v-card-text>
                                    </v-card>
                                </v-col>
                            </v-row>

                            <div class="text-caption text-medium-emphasis mt-4">{{ tt('savingsPageHint') }}</div>
                        </v-card-text>
                    </v-card>
                </v-col>
            </v-row>

            <v-dialog width="600" v-model="showBoxDialog">
                <v-card class="pa-2">
                    <template #title>{{ boxForm.editing ? tt('Edit savings box') : tt('New savings box') }}</template>
                    <v-card-text>
                        <div class="text-medium-emphasis mb-4" v-if="!boxForm.editing">{{ tt('savingsBoxAccountHint') }}</div>
                        <v-row>
                            <v-col cols="12">
                                <v-select :label="tt('Account')" item-title="name" item-value="id"
                                          :disabled="boxForm.editing" :no-data-text="tt('No accounts available')"
                                          :items="boxForm.editing ? allAccountOptions : freeAccountOptions" v-model="boxForm.accountId" />
                            </v-col>
                            <v-col cols="12" v-if="boxForm.accountId === NEW_SAVINGS_ACCOUNT">
                                <v-text-field maxlength="64" :label="tt('onboarding.accountName')" v-model="newAccountName" />
                            </v-col>
                            <v-col cols="12" sm="6">
                                <v-select :label="tt('How it yields')" item-title="title" item-value="value"
                                          :items="yieldKindOptions" v-model="boxForm.yieldKind" />
                            </v-col>
                            <v-col cols="12" sm="6" v-if="boxForm.yieldKind !== 'none'">
                                <v-text-field :label="boxForm.yieldKind === 'cdi_percent' ? tt('Percent of CDI') : tt('Percent a year')"
                                              suffix="%" inputmode="decimal" :placeholder="boxForm.yieldKind === 'cdi_percent' ? '100' : '12,5'"
                                              :error-messages="rateError ? [tt('Type a number with up to two decimals')] : []"
                                              v-model="boxForm.rate" />
                            </v-col>
                            <v-col cols="12" sm="6">
                                <v-select :label="tt('Investment type')" item-title="title" item-value="value"
                                          :items="taxKindOptions" v-model="boxForm.taxKind" />
                            </v-col>
                            <v-col cols="12" sm="6">
                                <v-select :label="tt('Asset class')" item-title="title" item-value="value"
                                          :items="assetClassOptions" v-model="boxForm.assetClass" />
                            </v-col>
                            <v-col cols="12" sm="6" v-if="boxForm.taxKind !== 'exempt'">
                                <v-select :label="tt('When can the money leave?')" item-title="title" item-value="value"
                                          :items="redeemRuleOptions" v-model="boxForm.redeemRule" />
                            </v-col>
                            <v-col cols="12" sm="6" v-if="boxForm.taxKind !== 'exempt' && boxForm.redeemRule === 'grace'">
                                <v-text-field :label="tt('Grace period in days')" type="number" min="1" max="3650"
                                              v-model.number="boxForm.graceDays" />
                            </v-col>
                            <v-col cols="12" sm="6" v-if="boxForm.taxKind !== 'exempt' && boxForm.redeemRule === 'maturity'">
                                <v-text-field :label="tt('Maturity date')" type="date" v-model="boxForm.maturityDate" />
                            </v-col>
                            <v-col cols="12" sm="6">
                                <v-text-field :label="tt('Days for the money to arrive')" type="number" min="0" max="3650"
                                              :hint="tt('savingsLiquidityHint')" :persistent-hint="true"
                                              v-model.number="boxForm.liquidityDays" />
                            </v-col>
                            <template v-if="!boxForm.editing">
                                <v-col cols="12" sm="6">
                                    <amount-input :label="tt('Initial balance (money you already had)')" :currency="initialBalanceCurrency" :show-currency="true"
                                                  :persistent-placeholder="true"
                                                  v-model="boxForm.initialBalance" />
                                    <div class="text-caption text-medium-emphasis mt-1">{{ tt('savingsInitialBalanceHint') }}</div>
                                </v-col>
                                <v-col cols="12" sm="6" v-if="boxForm.initialBalance > 0">
                                    <v-text-field :label="tt('Initial balance date')" type="date" :max="todayDate()"
                                                  v-model="boxForm.initialDate" />
                                </v-col>
                            </template>
                        </v-row>
                    </v-card-text>
                    <v-card-actions class="justify-end">
                        <v-btn variant="text" :disabled="submitting" @click="showBoxDialog = false">{{ tt('Cancel') }}</v-btn>
                        <v-btn color="primary" variant="flat" :loading="submitting" :disabled="!canSubmitBox || submitting" @click="submitBox">{{ tt('Save') }}</v-btn>
                    </v-card-actions>
                </v-card>
            </v-dialog>

            <v-dialog width="600" v-model="showCheckDialog">
                <v-card class="pa-2">
                    <template #title>{{ tt('Update value') }}</template>
                    <template #subtitle>{{ checkBox?.name }}</template>
                    <v-card-text>
                        <div class="text-medium-emphasis mb-4">{{ tt('savingsCheckHint') }}</div>
                        <div class="text-medium-emphasis mb-4">{{ tt('savingsCheckSourceHint') }}</div>
                        <v-row>
                            <v-col cols="12">
                                <amount-input :label="tt('Value the bank shows')" :currency="checkBox?.currency || defaultCurrency" :show-currency="true"
                                              :persistent-placeholder="true" v-model="checkForm.value"
                                              @update:model-value="suggestion = null" />
                            </v-col>
                        </v-row>

                        <template v-if="suggestion">
                            <div class="d-flex justify-space-between">
                                <span class="text-medium-emphasis">{{ tt('In the app') }}</span>
                                <span>{{ formatCents(suggestion.recordedBalance, checkBox?.currency) }}</span>
                            </div>
                            <div class="d-flex justify-space-between" v-if="suggestion.expectedValue !== suggestion.recordedBalance">
                                <span class="text-medium-emphasis">{{ tt('Expected with yield') }}</span>
                                <span>{{ formatCents(suggestion.expectedValue, checkBox?.currency) }}</span>
                            </div>
                            <div class="d-flex justify-space-between mb-3">
                                <span class="text-medium-emphasis">{{ tt('Difference') }}</span>
                                <span>{{ formatSignedCents(suggestion.difference, checkBox?.currency) }}</span>
                            </div>

                            <v-radio-group v-model="checkForm.kind" :label="tt('What was it?')">
                                <v-radio :key="kind" :value="kind" :label="checkKindLabel(kind)" v-for="kind in suggestion.allowed" />
                            </v-radio-group>

                            <v-select :label="checkForm.kind === 'deposit' ? tt('Money came from') : tt('Money went to')"
                                      item-title="name" item-value="id" :no-data-text="tt('No accounts available')"
                                      :items="otherAccountOptions" v-model="checkForm.otherAccountId"
                                      v-if="checkForm.kind === 'deposit' || checkForm.kind === 'withdrawal'" />
                        </template>
                    </v-card-text>
                    <v-card-actions class="justify-end">
                        <v-btn variant="text" :disabled="submitting" @click="showCheckDialog = false">{{ tt('Cancel') }}</v-btn>
                        <v-btn variant="tonal" :loading="submitting && !suggestion" :disabled="!canCompare || submitting" @click="compare" v-if="!suggestion">{{ tt('Compare') }}</v-btn>
                        <v-btn color="primary" variant="flat" :loading="submitting" :disabled="!canConfirm || submitting" @click="confirmCheck" v-else>{{ tt('Confirm') }}</v-btn>
                    </v-card-actions>
                </v-card>
            </v-dialog>

            <v-dialog width="640" v-model="showDetail">
                <v-card class="pa-2">
                    <template #title>{{ tt('Deposits') }}</template>
                    <template #subtitle>{{ detail?.name }}</template>
                    <v-card-text>
                        <div class="text-center py-4" v-if="loadingDetail">
                            <v-progress-circular indeterminate size="24" />
                        </div>
                        <template v-else-if="detail">
                            <div class="text-medium-emphasis mb-2">{{ tt('savingsDepositsHint') }}</div>
                            <div class="text-center text-medium-emphasis py-4" v-if="detail.lots.length < 1">{{ tt('No money in this box') }}</div>
                            <v-list density="compact" v-else>
                                <v-list-item :key="lot.transactionId" v-for="lot in detail.lots">
                                    <v-list-item-title>{{ formatDate(lot.unixTime) }} · {{ tt('format.misc.savingsDaysHeld', { days: lot.tax.daysHeld }) }}</v-list-item-title>
                                    <v-list-item-subtitle v-if="lot.remaining !== lot.amount">
                                        {{ tt('format.misc.savingsLotPartial', { amount: formatCents(lot.amount, detail.currency) }) }}
                                    </v-list-item-subtitle>
                                    <v-list-item-subtitle class="savings-lot-tax">
                                        <span :class="lot.tax.iofPercent ? 'text-warning' : ''">{{ iofText(lot) }}</span>
                                        · {{ irText(lot) }}
                                        <template v-if="lot.unlockDate"> · {{ tt('format.misc.savingsLotUnlock', { date: formatRateDate(lot.unlockDate) }) }}</template>
                                    </v-list-item-subtitle>
                                    <template #append>
                                        <div class="text-end">
                                            <div>{{ formatCents(lot.remaining, detail.currency) }}</div>
                                            <div class="text-caption text-medium-emphasis" v-if="lot.gain">
                                                {{ tt('format.misc.savingsLotGain', { amount: formatCents(lot.gain, detail.currency) }) }}
                                            </div>
                                        </div>
                                    </template>
                                </v-list-item>
                            </v-list>

                            <template v-if="detail.lots.length && detail.yieldKind !== 'none' && detail.rateDate">
                                <div class="text-subtitle-1 mt-4">{{ tt('If you redeem everything today') }}</div>
                                <div class="d-flex justify-space-between">
                                    <span class="text-medium-emphasis">{{ tt('Estimated yield') }}</span>
                                    <span>{{ formatCents(detail.redemption.gain, detail.currency) }}</span>
                                </div>
                                <div class="d-flex justify-space-between">
                                    <span class="text-medium-emphasis">IOF</span>
                                    <span>{{ formatCents(detail.redemption.iof, detail.currency) }}</span>
                                </div>
                                <div class="d-flex justify-space-between">
                                    <span class="text-medium-emphasis">{{ tt('Income tax') }}</span>
                                    <span>{{ formatCents(detail.redemption.ir, detail.currency) }}</span>
                                </div>
                                <div class="d-flex justify-space-between" v-if="detail.withdrawal.uncredited">
                                    <span class="text-medium-emphasis">{{ tt('Yield not paid before the anniversary') }}</span>
                                    <span>{{ formatCents(-detail.withdrawal.uncredited, detail.currency) }}</span>
                                </div>
                                <div class="d-flex justify-space-between font-weight-bold">
                                    <span>{{ tt('You would receive') }}</span>
                                    <span>{{ formatCents(detail.redemption.net, detail.currency) }}</span>
                                </div>
                                <div class="text-caption text-medium-emphasis mt-1">{{ tt('savingsTaxHint') }}</div>
                            </template>

                            <div class="text-subtitle-1 mt-4" v-if="detail.checks.length">{{ tt('Value checks') }}</div>
                            <v-list density="compact" v-if="detail.checks.length">
                                <v-list-item :key="check.id" v-for="check in detail.checks">
                                    <v-list-item-title>{{ formatDate(check.checkedUnixTime) }} · {{ checkKindLabel(check.kind) }}</v-list-item-title>
                                    <v-list-item-subtitle>{{ tt('format.misc.savingsCheckTyped', { amount: formatCents(check.typedValue, detail.currency) }) }}</v-list-item-subtitle>
                                    <template #append>{{ check.kind === 'none' ? '' : formatCents(check.amount, detail.currency) }}</template>
                                </v-list-item>
                            </v-list>
                        </template>
                    </v-card-text>
                    <v-card-actions class="justify-end">
                        <v-btn variant="text" @click="showDetail = false">{{ tt('Close') }}</v-btn>
                    </v-card-actions>
                </v-card>
            </v-dialog>

            <confirm-dialog ref="confirmDialog"/>
        </template>
    </main-page-layout>
</template>

<script setup lang="ts">
import EmptyState from '@/components/common/EmptyState.vue';
import FinanceAssistant from '@/components/common/FinanceAssistant.vue';
import ExplainTip from '@/components/desktop/ExplainTip.vue';
import { ref, computed, onMounted, useTemplateRef } from 'vue';

import ConfirmDialog from '@/components/desktop/ConfirmDialog.vue';

import { useI18n } from '@/locales/helpers.ts';

import { useAccountsStore } from '@/stores/account.ts';
import { NEW_SAVINGS_ACCOUNT, createSavingsAccount } from '@/views/base/finance/savingsNewAccount.ts';
import { useUserStore } from '@/stores/user.ts';
import { useDesktopPageStore } from '@/stores/desktopPage.ts';

import { TRANSACTION_MAX_AMOUNT } from '@/consts/transaction.ts';
import type {
    SavingsBoxResponse,
    SavingsMonthResponse,
    SavingsBoxDetailResponse,
    SavingsCheckKind,
    SavingsLotViewResponse,
    SavingsSuggestionResponse,
    SavingsTaxKind,
    SavingsAssetClass,
    SavingsRedeemRule,
    SavingsYieldKind
} from '@/models/finance_savings.ts';

import { DEFAULT_CHART_COLORS } from '@/consts/color.ts';
import { getChartFontFamily } from '@/lib/ui/chart.ts';
import { getAccountTone } from '@/lib/tone.ts';
import services from '@/lib/services.ts';
import { getReserveCoverage, RESERVE_TARGET_MONTHS, type ReserveCoverage } from '@/lib/finance_reserve.ts';
import { parseBigDecimal } from '@/lib/numeral.ts';
import { parseDateTimeFromUnixTime, parseDateTimeFromString } from '@/lib/datetime.ts';
import { basisPointsToPercent, buildYieldByClass, formatRatePercent, getWithdrawalHelp, isRateStale, percentToBasisPoints } from '@/lib/finance/savings.ts';

import { mdiPlus, mdiRefresh, mdiPencilOutline, mdiDeleteOutline, mdiScaleBalance, mdiChevronDown, mdiChevronUp } from '@mdi/js';

type ConfirmDialogType = InstanceType<typeof ConfirmDialog>;

interface BoxForm {
    editing: boolean;
    accountId: string | null;
    yieldKind: SavingsYieldKind;
    rate: string;
    taxKind: SavingsTaxKind;
    assetClass: SavingsAssetClass;
    liquidityDays: number;
    redeemRule: SavingsRedeemRule;
    graceDays: number;
    maturityDate: string;
    goalId: string;
    initialBalance: number;
    initialDate: string;
}

interface CheckForm {
    value: number;
    kind: SavingsCheckKind | null;
    otherAccountId: string | null;
}

const { tt, formatAmountToLocalizedNumeralsWithCurrency, formatDateTimeToShortDate } = useI18n();

const accountsStore = useAccountsStore();
const userStore = useUserStore();
const desktopPageStore = useDesktopPageStore();

const confirmDialog = useTemplateRef<ConfirmDialogType>('confirmDialog');

const loading = ref<boolean>(true);
const submitting = ref<boolean>(false);
const boxes = ref<SavingsBoxResponse[]>([]);
const averageExpense = ref<number>(0);
const redeemRuleOptions = computed<{ value: SavingsRedeemRule, title: string }[]>(() => [
    { value: 'unknown', title: tt('I do not know yet') },
    { value: 'daily', title: tt('At any time (daily liquidity)') },
    { value: 'grace', title: tt('After a grace period') },
    { value: 'maturity', title: tt('Only at maturity') }
]);
const reserve = computed<ReserveCoverage | null>(() => getReserveCoverage(boxes.value, averageExpense.value, defaultCurrency.value));
const closedMonths = ref<SavingsMonthResponse[]>([]);
const expanded = ref<Set<string>>(new Set());

const showBoxDialog = ref<boolean>(false);
const boxForm = ref<BoxForm>(emptyBoxForm());

const showCheckDialog = ref<boolean>(false);
const checkBox = ref<SavingsBoxResponse | null>(null);
const checkForm = ref<CheckForm>({ value: 0, kind: null, otherAccountId: null });
const suggestion = ref<SavingsSuggestionResponse | null>(null);

const showDetail = ref<boolean>(false);
const loadingDetail = ref<boolean>(false);
const detail = ref<SavingsBoxDetailResponse | null>(null);

const defaultCurrency = computed<string>(() => userStore.currentUserDefaultCurrency);

const totalSaved = computed<number>(() => boxes.value.filter(box => box.currency === defaultCurrency.value)
    .reduce((sum, box) => sum + box.expected, 0));

const initialBalanceCurrency = computed<string>(() => {
    const account = accountsStore.allVisiblePlainAccounts.find(a => a.id === boxForm.value.accountId);
    return account?.currency || defaultCurrency.value;
});

// A box can sit on a hidden account, so the edit dialog lists every account (#148).
const allAccountOptions = computed(() => accountsStore.allPlainAccounts.map(account => ({ id: account.id, name: account.name })));

const freeAccountOptions = computed(() => {
    const used = new Set(boxes.value.map(box => box.accountId));
    const options = accountsStore.allVisiblePlainAccounts
        .filter(account => account.isAsset && !used.has(account.id))
        .map(account => ({ id: account.id, name: account.name }));
    return [...options, { id: NEW_SAVINGS_ACCOUNT, name: tt('savingsNewAccountOption') }];
});

const otherAccountOptions = computed(() => {
    const box = checkBox.value;
    return accountsStore.allVisiblePlainAccounts
        .filter(account => !!box && account.id !== box.accountId && account.currency === box.currency)
        .map(account => ({ id: account.id, name: account.name }));
});

const yieldKindOptions = computed(() => [
    { value: 'cdi_percent', title: tt('Percent of CDI') },
    { value: 'fixed_rate', title: tt('Fixed rate a year') },
    { value: 'none', title: tt('Does not yield') }
]);

const taxKindOptions = computed(() => [
    { value: 'ir_regressive', title: tt('savingsTaxIrRegressive') },
    { value: 'exempt', title: tt('savingsTaxExempt') },
    { value: 'lci', title: tt('savingsTaxLci') },
    { value: 'lca', title: tt('savingsTaxLca') }
]);

const assetClassOptions = computed(() => [
    { value: 'reserve', title: tt('savingsClassReserve') },
    { value: 'fixed_income', title: tt('savingsClassFixedIncome') },
    { value: 'variable_income', title: tt('savingsClassVariableIncome') }
]);

const rateBp = computed<number>(() => boxForm.value.yieldKind === 'none' ? 0 : percentToBasisPoints(boxForm.value.rate));
const rateError = computed<boolean>(() => boxForm.value.yieldKind !== 'none' && boxForm.value.rate.trim() !== '' && rateBp.value < 0);

const newAccountName = ref<string>('');

const canSubmitBox = computed<boolean>(() => {
    const f = boxForm.value;
    if (f.accountId === NEW_SAVINGS_ACCOUNT && !newAccountName.value.trim()) {
        return false;
    }

    const days = f.liquidityDays;
    if (f.taxKind !== 'exempt') {
        if (f.redeemRule === 'grace' && !(Number.isInteger(f.graceDays) && f.graceDays >= 1 && f.graceDays <= 3650)) {
            return false;
        }
        if (f.redeemRule === 'maturity' && !f.maturityDate) {
            return false;
        }
    }
    return !!f.accountId
        && (f.yieldKind === 'none' || (rateBp.value > 0 && rateBp.value <= 100000))
        && Number.isInteger(days) && days >= 0 && days <= 3650;
});

const canCompare = computed<boolean>(() => {
    const v = checkForm.value.value;
    return !!checkBox.value && Number.isInteger(v) && v >= 0 && v <= TRANSACTION_MAX_AMOUNT;
});

const canConfirm = computed<boolean>(() => {
    const f = checkForm.value;
    if (!suggestion.value || !f.kind || !suggestion.value.allowed.includes(f.kind)) {
        return false;
    }
    if (f.kind === 'deposit' || f.kind === 'withdrawal') {
        return !!f.otherAccountId;
    }
    return true;
});

function todayDate(): string {
    const d = new Date();
    return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
}

// 0 means "now" (today or no date); a past day is sent as noon local time of that day.
function initialUnixTime(f: BoxForm): number {
    if (f.initialBalance <= 0 || !f.initialDate || f.initialDate >= todayDate()) {
        return 0;
    }

    const ms = new Date(`${f.initialDate}T12:00:00`).getTime();
    return Number.isNaN(ms) ? 0 : Math.floor(ms / 1000);
}

function emptyBoxForm(): BoxForm {
    return {
        editing: false,
        accountId: null,
        yieldKind: 'cdi_percent',
        rate: '100',
        taxKind: 'ir_regressive',
        assetClass: 'reserve',
        liquidityDays: 0,
        redeemRule: 'unknown',
        graceDays: 0,
        maturityDate: '',
        goalId: '0',
        initialBalance: 0,
        initialDate: todayDate()
    };
}

function yieldLabel(box: SavingsBoxResponse): string {
    switch (box.yieldKind) {
        case 'cdi_percent':
            return tt('format.misc.savingsCdiPercent', { rate: basisPointsToPercent(box.yieldRateBp) });
        case 'fixed_rate':
            return tt('format.misc.savingsFixedRate', { rate: basisPointsToPercent(box.yieldRateBp) });
        default:
            return tt('Does not yield');
    }
}

function assetClassLabel(assetClass: SavingsAssetClass): string {
    return assetClassOptions.value.find(option => option.value === (assetClass || 'reserve'))?.title ?? assetClass;
}

function taxLabel(kind: SavingsTaxKind): string {
    return taxKindOptions.value.find(option => option.value === kind)?.title ?? kind;
}

function checkKindLabel(kind: SavingsCheckKind): string {
    switch (kind) {
        case 'yield':
            return tt('It was yield');
        case 'deposit':
            return tt('It was a deposit I did not record');
        case 'withdrawal':
            return tt('It was a withdrawal I did not record');
        default:
            return tt('The value is right');
    }
}

function formatCents(cents: number, currency?: string): string {
    return formatAmountToLocalizedNumeralsWithCurrency(parseBigDecimal(cents), currency || defaultCurrency.value);
}

function formatSignedCents(cents: number, currency?: string): string {
    return (cents > 0 ? '+' : '') + formatCents(cents, currency);
}

// App date format and time zone, not the browser's (#149).
function formatDate(unixTime?: number): string {
    return unixTime ? formatDateTimeToShortDate(parseDateTimeFromUnixTime(unixTime)) : '';
}

function formatRateDate(date: string): string {
    // The date has no time of day: read it as a calendar date, independent of the browser time zone (#213).
    const parsed = parseDateTimeFromString(date, 'YYYY-MM-DD');
    return parsed ? formatDateTimeToShortDate(parsed) : date;
}

// "2026-11-01" -> "11/2026": the IPCA is monthly, the day means nothing.
function formatIpcaMonth(date: string): string {
    const [year, month] = date.split('-');
    return `${month}/${year}`;
}

function formatBasisPoints(bp: number): string {
    return `${basisPointsToPercent(bp)}%`;
}

function iofText(lot: SavingsLotViewResponse): string {
    if (!lot.tax.iofNorm) {
        return tt('No IOF');
    }

    if (lot.tax.iofPercent) {
        return tt('format.misc.savingsIofUntil', { percent: lot.tax.iofPercent, date: formatRateDate(lot.tax.iofFreeDate) });
    }

    return tt('IOF free');
}

function irText(lot: SavingsLotViewResponse): string {
    if (!lot.tax.irRateBp) {
        return tt('No income tax');
    }

    if (lot.tax.nextIrDate) {
        return tt('format.misc.savingsIrNext', { rate: formatBasisPoints(lot.tax.irRateBp), next: formatBasisPoints(lot.tax.nextIrRateBp), date: formatRateDate(lot.tax.nextIrDate) });
    }

    return tt('format.misc.savingsIr', { rate: formatBasisPoints(lot.tax.irRateBp) });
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

const yieldByClass = computed(() => {
    const now = new Date();
    const currentMonth = `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}`;

    return buildYieldByClass(closedMonths.value, boxes.value, currentMonth);
});

const onlyMonthYield = computed<number>(() => Object.values(yieldByClass.value.series)
    .reduce((sum, values) => sum + (values[0] ?? 0), 0));

const yieldChartOptions = computed<object>(() => {
    const { months, series } = yieldByClass.value;
    const currency = defaultCurrency.value;

    return {
        textStyle: { fontFamily: getChartFontFamily() },
        color: DEFAULT_CHART_COLORS.map(color => `#${color}`),
        animation: false,
        grid: { left: 16, right: 16, top: 32, bottom: 8, containLabel: true },
        legend: { top: 0 },
        tooltip: {
            trigger: 'axis',
            axisPointer: { type: 'shadow' },
            valueFormatter: (value: number) => formatCents(value, currency)
        },
        xAxis: { type: 'category', data: months.map(formatMonth) },
        // Values are whole centavos: without minInterval small amounts repeat labels.
        yAxis: { type: 'value', minInterval: 1, axisLabel: { formatter: (value: number) => formatCents(value, currency) } },
        series: assetClassOptions.value.map(option => ({
            name: option.title,
            type: 'bar',
            stack: 'yield',
            barMaxWidth: 48,
            data: series[option.value as keyof typeof series]
        }))
    };
});

function formatMonths(months: number): string {
    return String(months).replace('.', ',');
}

function formatMonth(month: string | undefined): string {
    return month ? `${month.slice(5)}/${month.slice(0, 4)}` : '';
}

function toggleDetails(accountId: string): void {
    const next = new Set(expanded.value);

    if (!next.delete(accountId)) {
        next.add(accountId);
    }

    expanded.value = next;
}

// The reserve card is extra: without the average the page works as before.
function loadAverageExpense(): void {
    services.getProjection(3).then(response => {
        averageExpense.value = response.data?.result?.averageExpense ?? 0;
    }).catch(() => {
        averageExpense.value = 0;
    });
}

function reload(): Promise<void> {
    loadAverageExpense();
    loading.value = true;

    return Promise.all([
        accountsStore.loadAllAccounts({ force: false }),
        services.getAllSavingsBoxes(),
        services.getSavingsMonths()
    ]).then(([, response, monthsResponse]) => {
        boxes.value = response.data?.result ?? [];
        closedMonths.value = monthsResponse.data?.result ?? [];
    }).catch(error => {
        handleError(error, 'Unable to retrieve savings boxes');
    }).finally(() => {
        loading.value = false;
    });
}

function openBoxDialog(box?: SavingsBoxResponse): void {
    if (box) {
        boxForm.value = {
            editing: true,
            accountId: box.accountId,
            yieldKind: box.yieldKind,
            rate: box.yieldKind === 'none' ? '' : basisPointsToPercent(box.yieldRateBp),
            taxKind: box.taxKind,
            assetClass: box.assetClass || 'reserve',
            liquidityDays: box.liquidityDays,
            redeemRule: box.redeemRule || 'unknown',
            graceDays: box.graceDays,
            maturityDate: box.maturityDate,
            goalId: box.goalId || '0',
            initialBalance: 0,
            initialDate: todayDate()
        };
    } else {
        boxForm.value = emptyBoxForm();
    }

    showBoxDialog.value = true;
}

function submitBox(): void {
    if (!canSubmitBox.value || !boxForm.value.accountId) {
        return;
    }

    const f = boxForm.value;
    submitting.value = true;

    const accountReady = f.accountId === NEW_SAVINGS_ACCOUNT
        ? createSavingsAccount(newAccountName.value, defaultCurrency.value).then(id => { f.accountId = id; })
        : Promise.resolve();

    accountReady.then(() => services.saveSavingsBox({
        accountId: f.accountId as string,
        yieldKind: f.yieldKind,
        yieldRateBp: rateBp.value,
        taxKind: f.taxKind,
        assetClass: f.assetClass,
        liquidityDays: f.liquidityDays,
        redeemRule: f.redeemRule,
        graceDays: f.redeemRule === 'grace' ? f.graceDays : 0,
        maturityDate: f.redeemRule === 'maturity' ? f.maturityDate : '',
        goalId: f.goalId,
        initialBalance: f.editing ? 0 : Math.max(0, Math.round(f.initialBalance || 0)),
        initialUnixTime: f.editing ? 0 : initialUnixTime(f)
    })).then(() => {
        showBoxDialog.value = false;
        newAccountName.value = '';
        desktopPageStore.addToast('Savings box saved');
        accountsStore.updateAccountListInvalidState(true);
        return reload();
    }).catch(error => {
        handleError(error, 'Unable to save savings box');
    }).finally(() => {
        submitting.value = false;
    });
}

function removeBox(box: SavingsBoxResponse): void {
    confirmDialog.value?.open('Are you sure you want to delete this savings box?').then(() => {
        submitting.value = true;

        return services.deleteSavingsBox({ accountId: box.accountId }).then(() => {
            desktopPageStore.addToast('Savings box deleted');
            return reload();
        }).catch(error => {
            handleError(error, 'Unable to delete savings box');
        }).finally(() => {
            submitting.value = false;
        });
    });
}

function openCheckDialog(box: SavingsBoxResponse): void {
    checkBox.value = box;
    checkForm.value = { value: box.expected, kind: null, otherAccountId: null };
    suggestion.value = null;
    showCheckDialog.value = true;
}

function compare(): void {
    const box = checkBox.value;

    if (!canCompare.value || !box) {
        return;
    }

    submitting.value = true;

    services.checkSavingsBox({ accountId: box.accountId, value: checkForm.value.value }).then(response => {
        const result = response.data?.result ?? null;
        suggestion.value = result;
        checkForm.value.kind = result?.kind ?? null;
        checkForm.value.otherAccountId = null;
    }).catch(error => {
        handleError(error, 'Unable to compare the value');
    }).finally(() => {
        submitting.value = false;
    });
}

function confirmCheck(): void {
    const box = checkBox.value;
    const s = suggestion.value;
    const f = checkForm.value;

    if (!canConfirm.value || !box || !s || !f.kind) {
        return;
    }

    submitting.value = true;

    services.confirmSavingsBoxCheck({
        accountId: box.accountId,
        value: s.typedValue,
        recordedBalance: s.recordedBalance,
        kind: f.kind,
        categoryId: '0',
        otherAccountId: f.otherAccountId || '0',
        unixTime: 0
    }).then(() => {
        showCheckDialog.value = false;
        desktopPageStore.addToast('Savings box value updated');
        return Promise.all([reload(), accountsStore.loadAllAccounts({ force: true })]);
    }).catch(error => {
        handleError(error, 'Unable to update the value');
    }).finally(() => {
        submitting.value = false;
    });
}

function openDetail(box: SavingsBoxResponse): void {
    detail.value = null;
    showDetail.value = true;
    loadingDetail.value = true;

    services.getSavingsBox({ accountId: box.accountId }).then(response => {
        detail.value = response.data?.result ?? null;
    }).catch(error => {
        handleError(error, 'Unable to retrieve deposits');
    }).finally(() => {
        loadingDetail.value = false;
    });
}

onMounted(() => {
    reload();
});
</script>

<style>
.savings-yield-chart {
    width: 100%;
    height: 220px;
}

@media (prefers-reduced-motion: no-preference) {
    /* The boxes rise first; the reserve and the yield come after them. */
    html[data-ebk-nav='enter'] .v-main .savings-summary-card {
        --ebk-step: 4;
    }
}

.savings-lot-tax {
    white-space: normal;
    -webkit-line-clamp: unset;
    line-clamp: unset;
}
</style>
