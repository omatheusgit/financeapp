<template>
    <f7-page ptr @ptr:refresh="reload">
        <f7-navbar>
            <f7-nav-left class="destination-title">{{ tt('navSave') }}</f7-nav-left>
            <f7-nav-right>
                <screen-help path="/finance/savings" />
                <f7-link icon-f7="plus" :aria-label="tt('New savings box')" @click="openForm()"></f7-link>
            </f7-nav-right>
        </f7-navbar>

        <section-tabs current="/finance/savings" />

        <template #fixed>
            <main-tab-bar active="save" />
        </template>

        <f7-block class="margin-vertical-half" v-if="boxes.length > 1">
            <span class="text-color-gray">{{ tt('Total saved') }}</span> <strong>{{ formatCents(totalSaved) }}</strong>
        </f7-block>

        <f7-list strong inset dividers class="margin-vertical-half" :class="{ 'skeleton-text': loading && !boxes.length }">
            <f7-list-item v-if="!loading && !boxes.length">
                <template #inner>
                    <EmptyState class="finance-empty-state" illustration="piggy" :title="tt('No savings boxes yet')" :hint="tt('savingsPageHint')" />
                </template>
            </f7-list-item>
            <f7-list-item swipeout link="#" :key="box.accountId" v-for="box in boxes" :title="box.name"
                          @click="openActions(box)">
                <template #media>
                    <span class="ebk-tone-badge" :class="`ebk-tone--${getAccountTone()}`">
                        <ItemIcon icon-type="account" :icon-id="box.icon" :color="box.color || DEFAULT_ACCOUNT_COLOR" />
                    </span>
                </template>
                <template #footer>
                    <!-- Under the name, not beside it: a balance on the side squeezes these lines into a narrow column. -->
                    <div class="savings-box-top">
                        <div>
                            <div class="savings-box-balance">{{ formatCents(box.expected, box.currency) }}</div>
                            <div v-if="box.pendingYield">{{ box.taxKind === 'exempt' ? tt('savingsEstimate') : tt('savingsEstimateBeforeTax') }}</div>
                            <div>{{ yieldLabel(box) }}</div>
                        </div>
                        <FinanceAssistant character="piggy" :size="56" :mood="box.expected > 0 ? 'normal' : 'empty'" />
                    </div>
                    <div>{{ tt('Deposited') }} {{ formatCents(box.principal, box.currency) }} · {{ tt('Earned') }} {{ formatCents(box.expected - box.principal, box.currency) }}</div>
                    <template v-if="box.expected > 0">
                        <div v-if="box.withdrawal.iof">{{ tt('IOF (estimated)') }} {{ formatCents(-box.withdrawal.iof, box.currency) }}</div>
                        <div v-if="box.withdrawal.ir">{{ tt('Income tax (estimated)') }} {{ formatCents(-box.withdrawal.ir, box.currency) }}</div>
                        <div v-if="box.withdrawal.uncredited">{{ tt('Yield not paid before the anniversary') }} {{ formatCents(-box.withdrawal.uncredited, box.currency) }}</div>
                        <div v-if="box.withdrawal.rule !== 'unknown' && box.withdrawal.locked">{{ tt('Still locked') }} {{ formatCents(-box.withdrawal.locked, box.currency) }}</div>
                        <div class="savings-box-withdrawal">
                            <strong>{{ box.withdrawal.rule === 'unknown' ? tt('Estimated after taxes') : tt('You can withdraw today') }}
                                {{ formatCents(box.withdrawal.rule === 'unknown' ? box.withdrawal.net : box.withdrawal.available, box.currency) }}</strong>
                            <explain-tip :title="tt('When can I withdraw?')" :text="getWithdrawalHelp(box, tt, formatIsoDate)" />
                        </div>
                        <div v-if="box.withdrawal.rule !== 'unknown' && box.withdrawal.nextUnlockDate">
                            {{ tt('format.misc.savingsNextUnlock', { amount: formatCents(box.withdrawal.nextUnlockAmount, box.currency), date: formatIsoDate(box.withdrawal.nextUnlockDate) }) }}
                        </div>
                        <template v-if="box.withdrawal.rule === 'unknown'">
                            <div class="finance-text-warning">{{ tt('savingsUnknownRule') }}</div>
                            <div class="savings-box-more" role="button" @click.stop.prevent="openForm(box)">{{ tt('Set when I can withdraw') }}</div>
                        </template>
                    </template>
                    <div class="finance-text-warning" v-if="box.underIof">
                        {{ tt('format.misc.savingsUnderIof', { amount: formatCents(box.underIof, box.currency), date: formatIsoDate(box.iofFreeDate) }) }}
                    </div>
                    <div class="finance-text-warning" v-if="box.rateDate && box.yieldKind !== 'none' && isRateStale(box.rateDate, new Date())">
                        {{ tt('format.misc.savingsRateStale', { date: formatIsoDate(box.rateDate) }) }}
                    </div>
                    <div v-if="!box.rateDate && box.openLots > 0 && box.yieldKind !== 'none'">{{ tt('savingsNoRateYet') }}</div>
                    <template v-if="expanded.has(box.accountId)">
                        <div v-if="box.pendingYield">{{ tt('savingsConfirmed') }} {{ formatCents(box.balance, box.currency) }}</div>
                        <div v-if="box.monthYield">{{ tt('Earned this month') }} {{ formatCents(box.monthYield, box.currency) }}<template v-if="box.monthYieldEstimated"> ({{ tt('estimate') }})</template></div>
                        <div v-if="box.inflation">
                            {{ tt('format.misc.savingsVsIpcaMonth', { month: formatIpcaMonth(box.inflation.month), yield: formatRatePercent(box.inflation.monthYield), ipca: formatRatePercent(box.inflation.monthIpca) }) }}
                            <span :class="box.inflation.aboveMonth ? 'finance-text-ok' : 'finance-text-warning'">{{ box.inflation.aboveMonth ? tt('Above inflation') : tt('Below inflation') }}</span>
                        </div>
                        <div v-if="box.inflation && box.inflation.has12">
                            {{ tt('format.misc.savingsVsIpca12', { yield: formatRatePercent(box.inflation.yield12), ipca: formatRatePercent(box.inflation.ipca12) }) }}
                            <span :class="box.inflation.above12 ? 'finance-text-ok' : 'finance-text-warning'">{{ box.inflation.above12 ? tt('Above inflation') : tt('Below inflation') }}</span>
                        </div>
                        <div v-if="box.dailyYield">{{ tt('format.misc.savingsDailyYield', { amount: formatCents(box.dailyYield, box.currency) }) }}</div>
                        <div v-if="box.lastCheck">{{ tt('format.misc.savingsLastCheck', { date: formatDate(box.lastCheck.checkedUnixTime) }) }}</div>
                        <div v-else>{{ tt('Never checked') }}</div>
                    </template>
                    <div class="savings-box-more" role="button" :aria-expanded="expanded.has(box.accountId)"
                         @click.stop.prevent="toggleDetails(box.accountId)">{{ tt('Details') }}</div>
                </template>
                <f7-swipeout-actions right>
                    <f7-swipeout-button color="red" :text="tt('Delete')" @click="remove(box)"></f7-swipeout-button>
                </f7-swipeout-actions>
            </f7-list-item>
        </f7-list>

        <f7-block-title v-if="yieldRows.length">{{ tt('Yield by month') }}</f7-block-title>
        <f7-list strong inset dividers class="margin-vertical-half" v-if="yieldRows.length">
            <f7-list-item :key="row.month" :title="row.month" v-for="row in yieldRows">
                <template #after><span>{{ formatCents(row.total) }}</span></template>
                <template #footer>
                    <div :key="part.title" v-for="part in row.parts">{{ part.title }}: {{ formatCents(part.amount) }}</div>
                </template>
            </f7-list-item>
        </f7-list>

        <f7-block strong inset class="margin-vertical-half" v-if="reserve">
            <div class="text-color-gray">{{ tt('Emergency reserve') }}</div>
            <strong>{{ tt('format.misc.reserveCovers', { months: formatMonths(reserve.months) }) }}</strong>
            <f7-progressbar class="margin-vertical-half" :progress="reserve.progress" />
            <div class="text-color-gray">
                {{ tt('format.misc.reserveDetail', { total: formatCents(reserve.total), average: formatCents(reserve.averageExpense), target: RESERVE_TARGET_MONTHS }) }}
                <template v-if="reserve.estimated">{{ tt('savingsReserveEstimated') }}</template>
            </div>
        </f7-block>

        <f7-block class="margin-vertical-half text-color-gray finance-page-hint">{{ tt('savingsPageHint') }}</f7-block>

        <f7-actions :opened="showActions" @actions:closed="showActions = false">
            <f7-actions-group>
                <f7-actions-label>{{ actionBox?.name }}</f7-actions-label>
                <f7-actions-button bold @click="openCheck(actionBox)">{{ tt('Update value') }}</f7-actions-button>
                <f7-actions-button @click="openDetail(actionBox)">{{ tt('Deposits') }}</f7-actions-button>
                <f7-actions-button @click="openForm(actionBox)">{{ tt('Edit') }}</f7-actions-button>
            </f7-actions-group>
            <f7-actions-group>
                <f7-actions-button color="red">{{ tt('Cancel') }}</f7-actions-button>
            </f7-actions-group>
        </f7-actions>

        <f7-popup push swipe-to-close :opened="showForm" @popup:closed="showForm = false">
            <f7-page>
                <f7-navbar>
                    <f7-nav-left><f7-link popup-close :text="tt('Cancel')"></f7-link></f7-nav-left>
                    <f7-nav-title :title="form.editing ? tt('Edit savings box') : tt('New savings box')"></f7-nav-title>
                    <f7-nav-right>
                        <f7-link :class="{ disabled: !canSubmitForm || submitting }" :text="tt('Save')" @click="submitForm"></f7-link>
                    </f7-nav-right>
                </f7-navbar>
                <f7-block class="text-color-gray" v-if="!form.editing">{{ tt('savingsBoxAccountHint') }}</f7-block>
                <f7-list strong inset dividers>
                    <f7-list-input type="select" :label="tt('Account')" :disabled="form.editing"
                                   :value="form.accountId" @change="form.accountId = $event.target.value">
                        <option value="">-</option>
                        <option :key="account.id" :value="account.id" v-for="account in formAccountOptions">{{ account.name }}</option>
                        <option :value="NEW_SAVINGS_ACCOUNT" v-if="!form.editing">{{ tt('savingsNewAccountOption') }}</option>
                    </f7-list-input>
                    <f7-list-input type="text" maxlength="64" :label="tt('onboarding.accountName')" v-if="form.accountId === NEW_SAVINGS_ACCOUNT"
                                   :value="newAccountName" @input="newAccountName = $event.target.value" />
                    <f7-list-input type="select" :label="tt('How it yields')"
                                   :value="form.yieldKind" @change="form.yieldKind = $event.target.value">
                        <option value="cdi_percent">{{ tt('Percent of CDI') }}</option>
                        <option value="fixed_rate">{{ tt('Fixed rate a year') }}</option>
                        <option value="none">{{ tt('Does not yield') }}</option>
                    </f7-list-input>
                    <f7-list-input type="text" inputmode="decimal" v-if="form.yieldKind !== 'none'"
                                   :label="form.yieldKind === 'cdi_percent' ? tt('Percent of CDI') : tt('Percent a year')"
                                   :error-message="tt('Type a number with up to two decimals')" :error-message-force="rateError"
                                   :value="form.rate" @input="form.rate = $event.target.value" />
                    <f7-list-input type="select" :label="tt('Investment type')"
                                   :value="form.taxKind" @change="form.taxKind = $event.target.value">
                        <option :key="option.value" :value="option.value" v-for="option in taxKindOptions">{{ option.title }}</option>
                    </f7-list-input>
                    <f7-list-input type="select" :label="tt('Asset class')"
                                   :value="form.assetClass" @change="form.assetClass = $event.target.value">
                        <option :key="option.value" :value="option.value" v-for="option in assetClassOptions">{{ option.title }}</option>
                    </f7-list-input>
                    <f7-list-input type="select" :label="tt('When can the money leave?')" v-if="form.taxKind !== 'exempt'"
                                   :value="form.redeemRule" @change="form.redeemRule = $event.target.value">
                        <option value="unknown">{{ tt('I do not know yet') }}</option>
                        <option value="daily">{{ tt('At any time (daily liquidity)') }}</option>
                        <option value="grace">{{ tt('After a grace period') }}</option>
                        <option value="maturity">{{ tt('Only at maturity') }}</option>
                    </f7-list-input>
                    <f7-list-input type="number" inputmode="numeric" :label="tt('Grace period in days')"
                                   v-if="form.taxKind !== 'exempt' && form.redeemRule === 'grace'"
                                   :value="form.graceDays" @input="form.graceDays = Number($event.target.value)" />
                    <f7-list-input type="date" :label="tt('Maturity date')"
                                   v-if="form.taxKind !== 'exempt' && form.redeemRule === 'maturity'"
                                   :value="form.maturityDate" @input="form.maturityDate = $event.target.value" />
                    <f7-list-input type="number" inputmode="numeric" :label="tt('Days for the money to arrive')"
                                   :value="form.liquidityDays" @input="form.liquidityDays = Number($event.target.value)" />
                    <f7-list-input type="text" inputmode="decimal" v-if="!form.editing"
                                   :label="tt('Initial balance (money you already had)')" placeholder="0,00"
                                   :error-message="tt('Type a valid amount')" :error-message-force="initialError"
                                   :value="form.initialText" @input="form.initialText = $event.target.value" />
                    <f7-list-input type="date" v-if="!form.editing && initialCents > 0"
                                   :label="tt('Initial balance date')" :max="todayDate()"
                                   :value="form.initialDate" @input="form.initialDate = $event.target.value" />
                </f7-list>
                <f7-block class="text-color-gray" v-if="!form.editing">{{ tt('savingsInitialBalanceHint') }}</f7-block>
                <f7-block class="text-color-gray">{{ tt('savingsLiquidityHint') }}</f7-block>
            </f7-page>
        </f7-popup>

        <f7-popup push swipe-to-close :opened="showCheck" @popup:closed="showCheck = false">
            <f7-page>
                <f7-navbar>
                    <f7-nav-left><f7-link popup-close :text="tt('Cancel')"></f7-link></f7-nav-left>
                    <f7-nav-title :title="checkBox?.name || tt('Update value')"></f7-nav-title>
                    <f7-nav-right>
                        <f7-link v-if="!suggestion" :class="{ disabled: !canCompare || submitting }" :text="tt('Compare')" @click="compare"></f7-link>
                        <f7-link v-else :class="{ disabled: !canConfirm || submitting }" :text="tt('Confirm')" @click="confirmCheck"></f7-link>
                    </f7-nav-right>
                </f7-navbar>
                <f7-block class="text-color-gray">{{ tt('savingsCheckHint') }}</f7-block>
                <f7-list strong inset dividers>
                    <f7-list-input type="text" inputmode="decimal" :label="tt('Value the bank shows')"
                                   :value="check.valueText" @input="onValueInput($event.target.value)" />
                </f7-list>

                <template v-if="suggestion">
                    <f7-list strong inset dividers>
                        <f7-list-item :title="tt('In the app')" :after="formatCents(suggestion.recordedBalance, checkBox?.currency)" />
                        <f7-list-item v-if="suggestion.expectedValue !== suggestion.recordedBalance" :title="tt('Expected with yield')"
                                      :after="formatCents(suggestion.expectedValue, checkBox?.currency)" />
                        <f7-list-item :title="tt('Difference')" :after="formatSignedCents(suggestion.difference, checkBox?.currency)" />
                    </f7-list>
                    <f7-list strong inset dividers>
                        <f7-list-input type="select" :label="tt('What was it?')"
                                       :value="check.kind" @change="check.kind = $event.target.value">
                            <option :key="kind" :value="kind" v-for="kind in suggestion.allowed">{{ checkKindLabel(kind) }}</option>
                        </f7-list-input>
                        <f7-list-input type="select" v-if="check.kind === 'deposit' || check.kind === 'withdrawal'"
                                       :label="check.kind === 'deposit' ? tt('Money came from') : tt('Money went to')"
                                       :value="check.otherAccountId" @change="check.otherAccountId = $event.target.value">
                            <option value="">-</option>
                            <option :key="account.id" :value="account.id" v-for="account in otherAccountOptions">{{ account.name }}</option>
                        </f7-list-input>
                    </f7-list>
                </template>
            </f7-page>
        </f7-popup>

        <f7-popup push swipe-to-close :opened="showDetail" @popup:closed="showDetail = false">
            <f7-page>
                <f7-navbar>
                    <f7-nav-left><f7-link popup-close :text="tt('Close')"></f7-link></f7-nav-left>
                    <f7-nav-title :title="detail?.name || tt('Deposits')"></f7-nav-title>
                </f7-navbar>
                <f7-block class="text-align-center" v-if="loadingDetail"><f7-preloader /></f7-block>
                <template v-else-if="detail">
                    <f7-block class="text-color-gray">{{ tt('savingsDepositsHint') }}</f7-block>
                    <f7-list strong inset dividers v-if="detail.lots.length">
                        <f7-list-item :key="lot.transactionId" v-for="lot in detail.lots"
                                      :title="`${formatDate(lot.unixTime)} · ${tt('format.misc.savingsDaysHeld', { days: lot.tax.daysHeld })}`"
                                      :after="formatCents(lot.remaining, detail.currency)">
                            <template #footer>
                                <div v-if="lot.remaining !== lot.amount">{{ tt('format.misc.savingsLotPartial', { amount: formatCents(lot.amount, detail.currency) }) }}</div>
                                <div :class="lot.tax.iofPercent ? 'finance-text-warning' : ''">{{ iofText(lot) }}</div>
                                <div>{{ irText(lot) }}</div>
                                <div v-if="lot.unlockDate">{{ tt('format.misc.savingsLotUnlock', { date: formatIsoDate(lot.unlockDate) }) }}</div>
                                <div v-if="lot.gain">{{ tt('format.misc.savingsLotGain', { amount: formatCents(lot.gain, detail.currency) }) }}</div>
                            </template>
                        </f7-list-item>
                    </f7-list>
                    <f7-block class="text-align-center text-color-gray" v-else>{{ tt('No money in this box') }}</f7-block>

                    <template v-if="detail.lots.length && detail.yieldKind !== 'none' && detail.rateDate">
                        <f7-block-title>{{ tt('If you redeem everything today') }}</f7-block-title>
                        <f7-list strong inset dividers>
                            <f7-list-item :title="tt('Estimated yield')" :after="formatCents(detail.redemption.gain, detail.currency)" />
                            <f7-list-item title="IOF" :after="formatCents(detail.redemption.iof, detail.currency)" />
                            <f7-list-item :title="tt('Income tax')" :after="formatCents(detail.redemption.ir, detail.currency)" />
                            <f7-list-item :title="tt('Yield not paid before the anniversary')" v-if="detail.withdrawal.uncredited"
                                          :after="formatCents(-detail.withdrawal.uncredited, detail.currency)" />
                            <f7-list-item :title="tt('You would receive')" :after="formatCents(detail.redemption.net, detail.currency)" />
                        </f7-list>
                        <f7-block class="text-color-gray">{{ tt('savingsTaxHint') }}</f7-block>
                    </template>

                    <template v-if="detail.checks.length">
                        <f7-block-title>{{ tt('Value checks') }}</f7-block-title>
                        <f7-list strong inset dividers>
                            <f7-list-item :key="item.id" v-for="item in detail.checks"
                                          :title="`${formatDate(item.checkedUnixTime)} · ${checkKindLabel(item.kind)}`"
                                          :footer="tt('format.misc.savingsCheckTyped', { amount: formatCents(item.typedValue, detail.currency) })"
                                          :after="item.kind === 'none' ? '' : formatCents(item.amount, detail.currency)" />
                        </f7-list>
                    </template>
                </template>
            </f7-page>
        </f7-popup>
    </f7-page>
</template>

<script setup lang="ts">
import MainTabBar from '@/components/mobile/MainTabBar.vue';
import SectionTabs from '@/components/mobile/SectionTabs.vue';
import EmptyState from '@/components/common/EmptyState.vue';
import ExplainTip from '@/components/mobile/ExplainTip.vue';
import ScreenHelp from '@/components/mobile/ScreenHelp.vue';
import FinanceAssistant from '@/components/common/FinanceAssistant.vue';
import { ref, computed } from 'vue';

import { useI18nUIComponents } from '@/lib/ui/mobile.ts';
import { useMobileFinancePage } from './financePageHelpers.ts';

import { useAccountsStore } from '@/stores/account.ts';
import { NEW_SAVINGS_ACCOUNT, createSavingsAccount } from '@/views/base/finance/savingsNewAccount.ts';

import { DEFAULT_ACCOUNT_COLOR } from '@/consts/color.ts';
import { TRANSACTION_MAX_AMOUNT } from '@/consts/transaction.ts';
import type {
    SavingsBoxResponse,
    SavingsBoxDetailResponse,
    SavingsCheckKind,
    SavingsLotViewResponse,
    SavingsSuggestionResponse,
    SavingsTaxKind,
    SavingsAssetClass,
    SavingsRedeemRule,
    SavingsMonthResponse,
    SavingsYieldKind
} from '@/models/finance_savings.ts';

import services from '@/lib/services.ts';
import { parseAmountTextToCents } from '@/lib/finance_amount_text.ts';
import { getReserveCoverage, RESERVE_TARGET_MONTHS, type ReserveCoverage } from '@/lib/finance_reserve.ts';
import { basisPointsToPercent, buildYieldByClass, formatRatePercent, getWithdrawalHelp, percentToBasisPoints, isRateStale } from '@/lib/finance/savings.ts';
import { getAccountTone } from '@/lib/tone.ts';

interface BoxForm {
    editing: boolean;
    accountId: string;
    yieldKind: SavingsYieldKind;
    rate: string;
    taxKind: SavingsTaxKind;
    assetClass: SavingsAssetClass;
    liquidityDays: number;
    redeemRule: SavingsRedeemRule;
    graceDays: number;
    maturityDate: string;
    goalId: string;
    initialText: string;
    initialDate: string;
}

const { showConfirm } = useI18nUIComponents();
const { tt, showToast, defaultCurrency, formatCents, formatDate, formatDateString, handleError } = useMobileFinancePage();

const accountsStore = useAccountsStore();

const loading = ref<boolean>(true);
const submitting = ref<boolean>(false);
const boxes = ref<SavingsBoxResponse[]>([]);
const averageExpense = ref<number>(0);
const reserve = computed<ReserveCoverage | null>(() => getReserveCoverage(boxes.value, averageExpense.value, defaultCurrency.value));

const expanded = ref<Set<string>>(new Set());
const totalSaved = computed<number>(() => boxes.value.filter(box => box.currency === defaultCurrency.value)
    .reduce((sum, box) => sum + box.expected, 0));

function toggleDetails(accountId: string): void {
    const next = new Set(expanded.value);

    if (!next.delete(accountId)) {
        next.add(accountId);
    }

    expanded.value = next;
}

const showActions = ref<boolean>(false);
const actionBox = ref<SavingsBoxResponse | null>(null);

const showForm = ref<boolean>(false);
const form = ref<BoxForm>(emptyForm());

const showCheck = ref<boolean>(false);
const checkBox = ref<SavingsBoxResponse | null>(null);
const check = ref<{ valueText: string, kind: SavingsCheckKind | '', otherAccountId: string }>({ valueText: '', kind: '', otherAccountId: '' });
const suggestion = ref<SavingsSuggestionResponse | null>(null);

const showDetail = ref<boolean>(false);
const loadingDetail = ref<boolean>(false);
const detail = ref<SavingsBoxDetailResponse | null>(null);

const assetClassOptions = computed(() => [
    { value: 'reserve', title: tt('savingsClassReserve') },
    { value: 'fixed_income', title: tt('savingsClassFixedIncome') },
    { value: 'variable_income', title: tt('savingsClassVariableIncome') }
]);

const closedMonths = ref<SavingsMonthResponse[]>([]);

const yieldRows = computed(() => {
    const now = new Date();
    const currentMonth = `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}`;
    const { months, series } = buildYieldByClass(closedMonths.value, boxes.value, currentMonth);

    return months.map((month, index) => ({
        month: `${month.slice(5)}/${month.slice(0, 4)}`,
        parts: assetClassOptions.value
            .map(option => ({ title: option.title, amount: series[option.value as keyof typeof series][index] ?? 0 }))
            .filter(part => part.amount !== 0),
        total: (series.reserve[index] ?? 0) + (series.fixed_income[index] ?? 0) + (series.variable_income[index] ?? 0)
    })).reverse();
});

const taxKindOptions = computed(() => [
    { value: 'ir_regressive', title: tt('savingsTaxIrRegressive') },
    { value: 'exempt', title: tt('savingsTaxExempt') },
    { value: 'lci', title: tt('savingsTaxLci') },
    { value: 'lca', title: tt('savingsTaxLca') }
]);

// A box can sit on a hidden account, so editing lists every account; a new box only the free visible assets.
const formAccountOptions = computed(() => {
    if (form.value.editing) {
        return accountsStore.allPlainAccounts.map(account => ({ id: account.id, name: account.name }));
    }

    const used = new Set(boxes.value.map(box => box.accountId));
    return accountsStore.allVisiblePlainAccounts
        .filter(account => account.isAsset && !used.has(account.id))
        .map(account => ({ id: account.id, name: account.name }));
});

const otherAccountOptions = computed(() => {
    const box = checkBox.value;
    return accountsStore.allVisiblePlainAccounts
        .filter(account => !!box && account.id !== box.accountId && account.currency === box.currency)
        .map(account => ({ id: account.id, name: account.name }));
});

const rateBp = computed<number>(() => form.value.yieldKind === 'none' ? 0 : percentToBasisPoints(form.value.rate));
const rateError = computed<boolean>(() => form.value.yieldKind !== 'none' && form.value.rate.trim() !== '' && rateBp.value < 0);

const initialParsed = computed<number | null>(() => form.value.initialText.trim() ? parseAmountTextToCents(form.value.initialText) : 0);
const initialCents = computed<number>(() => initialParsed.value ?? 0);
const initialError = computed<boolean>(() => !form.value.editing && initialParsed.value === null);

const newAccountName = ref<string>('');

const canSubmitForm = computed<boolean>(() => {
    const f = form.value;
    if (f.accountId === NEW_SAVINGS_ACCOUNT && !newAccountName.value.trim()) {
        return false;
    }
    if (initialError.value || initialCents.value > TRANSACTION_MAX_AMOUNT) {
        return false;
    }

    if (f.taxKind !== 'exempt') {
        if (f.redeemRule === 'grace' && !(Number.isInteger(f.graceDays) && f.graceDays >= 1 && f.graceDays <= 3650)) {
            return false;
        }
        if (f.redeemRule === 'maturity' && !f.maturityDate) {
            return false;
        }
    }

    const days = f.liquidityDays;
    return !!f.accountId
        && (f.yieldKind === 'none' || (rateBp.value > 0 && rateBp.value <= 100000))
        && Number.isInteger(days) && days >= 0 && days <= 3650;
});

const typedCents = computed<number | null>(() => parseAmountTextToCents(check.value.valueText));
const canCompare = computed<boolean>(() => {
    const v = typedCents.value;
    return !!checkBox.value && v !== null && v >= 0 && v <= TRANSACTION_MAX_AMOUNT;
});
const canConfirm = computed<boolean>(() => {
    const k = check.value.kind;
    if (!suggestion.value || !k || !suggestion.value.allowed.includes(k)) {
        return false;
    }
    return k === 'deposit' || k === 'withdrawal' ? !!check.value.otherAccountId : true;
});

function todayDate(): string {
    const d = new Date();
    return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
}

// 0 means "now" (today or no date); a past day is sent as noon local time of that day.
function initialUnixTime(f: BoxForm): number {
    if (initialCents.value <= 0 || !f.initialDate || f.initialDate >= todayDate()) {
        return 0;
    }

    const ms = new Date(`${f.initialDate}T12:00:00`).getTime();
    return Number.isNaN(ms) ? 0 : Math.floor(ms / 1000);
}

function emptyForm(): BoxForm {
    return { editing: false, accountId: '', yieldKind: 'cdi_percent', rate: '100', taxKind: 'ir_regressive', assetClass: 'reserve', liquidityDays: 0, redeemRule: 'unknown', graceDays: 0, maturityDate: '', goalId: '0', initialText: '', initialDate: todayDate() };
}

function centsToText(cents: number): string {
    return (cents / 100).toFixed(2).replace('.', ',');
}

function yieldLabel(box: SavingsBoxResponse): string {
    const rate = basisPointsToPercent(box.yieldRateBp);
    const tax = taxKindOptions.value.find(option => option.value === box.taxKind)?.title ?? box.taxKind;

    switch (box.yieldKind) {
        case 'cdi_percent':
            return `${tt('format.misc.savingsCdiPercent', { rate })} · ${tax}`;
        case 'fixed_rate':
            return `${tt('format.misc.savingsFixedRate', { rate })} · ${tax}`;
        default:
            return `${tt('Does not yield')} · ${tax}`;
    }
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

// Dates that come as "YYYY-MM-DD" from the server (no time zone involved).
function formatIsoDate(date: string): string {
    return formatDateString(date);
}

// "2026-11-01" -> "11/2026": the IPCA is monthly, the day means nothing.
function formatIpcaMonth(date: string): string {
    const [year, month] = date.split('-');
    return `${month}/${year}`;
}

function formatSignedCents(cents: number, currency?: string): string {
    return (cents > 0 ? '+' : '') + formatCents(cents, currency);
}

function iofText(lot: SavingsLotViewResponse): string {
    if (!lot.tax.iofNorm) {
        return tt('No IOF');
    }

    if (lot.tax.iofPercent) {
        return tt('format.misc.savingsIofUntil', { percent: lot.tax.iofPercent, date: formatIsoDate(lot.tax.iofFreeDate) });
    }

    return tt('IOF free');
}

function irText(lot: SavingsLotViewResponse): string {
    if (!lot.tax.irRateBp) {
        return tt('No income tax');
    }

    const rate = `${basisPointsToPercent(lot.tax.irRateBp)}%`;

    if (lot.tax.nextIrDate) {
        return tt('format.misc.savingsIrNext', { rate, next: `${basisPointsToPercent(lot.tax.nextIrRateBp)}%`, date: formatIsoDate(lot.tax.nextIrDate) });
    }

    return tt('format.misc.savingsIr', { rate });
}

function openActions(box: SavingsBoxResponse): void {
    actionBox.value = box;
    showActions.value = true;
}

function openForm(box?: SavingsBoxResponse | null): void {
    form.value = box ? {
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
        initialText: '',
        initialDate: todayDate()
    } : emptyForm();
    showForm.value = true;
}

function submitForm(): void {
    const f = form.value;

    if (!canSubmitForm.value) {
        return;
    }

    submitting.value = true;

    const accountReady = f.accountId === NEW_SAVINGS_ACCOUNT
        ? createSavingsAccount(newAccountName.value, defaultCurrency.value).then(id => { f.accountId = id; })
        : Promise.resolve();

    accountReady.then(() => services.saveSavingsBox({
        accountId: f.accountId,
        yieldKind: f.yieldKind,
        yieldRateBp: rateBp.value,
        taxKind: f.taxKind,
        assetClass: f.assetClass,
        liquidityDays: f.liquidityDays,
        redeemRule: f.redeemRule,
        graceDays: f.redeemRule === 'grace' ? f.graceDays : 0,
        maturityDate: f.redeemRule === 'maturity' ? f.maturityDate : '',
        goalId: f.goalId,
        initialBalance: f.editing ? 0 : initialCents.value,
        initialUnixTime: f.editing ? 0 : initialUnixTime(f)
    })).then(() => {
        showForm.value = false;
        newAccountName.value = '';
        showToast('Savings box saved');
        accountsStore.updateAccountListInvalidState(true);
        reload();
    }).catch(error => {
        handleError(error, 'Unable to save savings box');
    }).finally(() => {
        submitting.value = false;
    });
}

function remove(box: SavingsBoxResponse): void {
    showConfirm('Are you sure you want to delete this savings box?', () => {
        services.deleteSavingsBox({ accountId: box.accountId }).then(() => {
            showToast('Savings box deleted');
            reload();
        }).catch(error => {
            handleError(error, 'Unable to delete savings box');
        });
    });
}

function openCheck(box: SavingsBoxResponse | null): void {
    if (!box) {
        return;
    }

    checkBox.value = box;
    check.value = { valueText: centsToText(box.expected), kind: '', otherAccountId: '' };
    suggestion.value = null;
    showCheck.value = true;
}

function onValueInput(text: string): void {
    check.value.valueText = text;
    suggestion.value = null;
}

function compare(): void {
    const box = checkBox.value;
    const value = typedCents.value;

    if (!canCompare.value || !box || value === null) {
        return;
    }

    submitting.value = true;

    services.checkSavingsBox({ accountId: box.accountId, value }).then(response => {
        const result = response.data?.result ?? null;
        suggestion.value = result;
        check.value.kind = result?.kind ?? '';
        check.value.otherAccountId = '';
    }).catch(error => {
        handleError(error, 'Unable to compare the value');
    }).finally(() => {
        submitting.value = false;
    });
}

function confirmCheck(): void {
    const box = checkBox.value;
    const s = suggestion.value;
    const kind = check.value.kind;

    if (!canConfirm.value || !box || !s || !kind) {
        return;
    }

    submitting.value = true;

    services.confirmSavingsBoxCheck({
        accountId: box.accountId,
        value: s.typedValue,
        recordedBalance: s.recordedBalance,
        kind,
        categoryId: '0',
        otherAccountId: check.value.otherAccountId || '0',
        unixTime: 0
    }).then(() => {
        showCheck.value = false;
        showToast('Savings box value updated');
        return Promise.all([accountsStore.loadAllAccounts({ force: true }), reload()]);
    }).catch(error => {
        handleError(error, 'Unable to update the value');
    }).finally(() => {
        submitting.value = false;
    });
}

function openDetail(box: SavingsBoxResponse | null): void {
    if (!box) {
        return;
    }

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

function formatMonths(months: number): string {
    return String(months).replace('.', ',');
}

// The reserve block is extra: without the average the page works as before.
function loadAverageExpense(): void {
    services.getProjection(3).then(response => {
        averageExpense.value = response.data?.result?.averageExpense ?? 0;
    }).catch(() => {
        averageExpense.value = 0;
    });
}

function reload(done?: () => void): Promise<void> {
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
        done?.();
    });
}

reload();
</script>

<style>
.savings-box-top {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
}

.savings-box-more {
    color: var(--f7-theme-color);
    font-weight: 700;
    padding: 12px 0 4px;
}

.savings-box-withdrawal {
    display: flex;
    align-items: center;
    gap: 4px;
    padding-top: 8px;
}

.savings-box-balance {
    font-size: var(--f7-list-item-title-font-size, 17px);
    color: var(--f7-list-item-title-text-color);
}
</style>
