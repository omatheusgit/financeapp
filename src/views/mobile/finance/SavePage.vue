<template>
    <f7-page ptr @ptr:refresh="reload" @page:beforein="onBeforeIn">
        <f7-navbar>
            <f7-nav-left class="destination-title save-title">
                <div>
                    <div>{{ tt('navSave') }}</div>
                    <div class="save-subtitle">{{ tt('Goals and savings boxes') }}</div>
                </div>
                <screen-help path="/finance/goals" />
            </f7-nav-left>
            <f7-nav-right>
                <f7-button role="button" fill round class="save-new" data-tour="new" icon-f7="plus" :text="tt('save.new')" @click="showNew = true"></f7-button>
            </f7-nav-right>
        </f7-navbar>

        <template #fixed>
            <main-tab-bar active="save" />
        </template>

        <div class="card save-total" v-if="boxes.length">
            <div class="card-content card-content-padding">
                <div class="text-color-gray">{{ tt('save.inJars') }}</div>
                <div class="save-value">{{ formatCents(getJarTotal(boxes, defaultCurrency)) }}</div>
                <div class="text-color-gray" v-if="boxes.some(box => box.pendingYield)">{{ tt('savingsEstimateBeforeTax') }}</div>
            </div>
        </div>

        <f7-list strong inset class="save-achievements">
            <f7-list-item link="/finance/achievements" :title="tt('Achievements')" :footer="tt('What you paid off and saved')">
                <template #media>
                    <f7-icon f7="rosette"></f7-icon>
                </template>
            </f7-list-item>
        </f7-list>

        <div class="card" v-if="!loading && !list.items.length && !list.done.length">
            <div class="card-content card-content-padding">
                <EmptyState class="finance-empty-state" illustration="piggy" :title="tt('save.empty')" :hint="tt('save.emptyHint')" />
            </div>
        </div>

        <div :class="['card', 'save-card', `save-card-${item.kind}`]" :key="item.key" v-for="item in shownItems">
            <div class="card-content card-content-padding">
                <div class="save-head">
                    <span class="ebk-tone-badge" :class="item.kind === 'goal' ? 'ebk-tone--primary' : `ebk-tone--${getAccountTone()}`">
                        <!-- a flag for a goal and the pig bank for a box, unless the person picked an icon -->
                        <f7-icon f7="flag_fill" v-if="item.kind === 'goal' && hasDefaultIcon(item.goal.icon)"></f7-icon>
                        <menu-icon name="piggyBank" v-else-if="item.kind === 'jar' && hasDefaultIcon(item.box.icon)" />
                        <ItemIcon icon-type="account" :icon-id="item.kind === 'goal' ? item.goal.icon : item.box.icon"
                                  :color="(item.kind === 'goal' ? item.goal.color : item.box.color) || DEFAULT_ACCOUNT_COLOR" v-else />
                    </span>
                    <div class="save-head-text">
                        <div class="save-name">{{ item.kind === 'goal' ? item.goal.name : item.box.name }}</div>
                        <div class="text-color-gray">{{ getKind(item) }}</div>
                    </div>
                    <FinanceAssistant character="piggy" :size="56" :mood="getMood(item)" />
                    <f7-button role="button" tonal round class="save-add" icon-f7="plus" :aria-label="tt('Add')"
                               @click="item.kind === 'goal' ? goalMoney?.open(item.goal) : addToJar(item.box)" v-if="item.kind === 'jar' || (item.box && ownsJar(item.goal))"></f7-button>
                </div>

                <template v-if="item.kind === 'goal'">
                    <div class="save-values">
                        <span class="save-value">{{ formatCents(item.goal.progress?.saved ?? 0, item.goal.currency) }}</span>
                        <span class="text-color-gray">{{ tt('save.of', { amount: formatCents(item.goal.targetAmount, item.goal.currency) }) }}</span>
                    </div>
                    <f7-progressbar class="save-bar ebk-tone-bar--primary" :progress="Math.min(item.goal.progress?.percent ?? 0, 100)" />
                    <div class="text-color-gray">
                        {{ formatPercentToLocalizedNumerals(item.goal.progress?.percent ?? 0, 0, '<1') }}<template v-if="item.goal.progress?.remaining"> · {{ tt('save.remaining', { amount: formatCents(item.goal.progress.remaining, item.goal.currency) }) }}</template>
                    </div>
                    <div class="finance-text-ok" v-if="item.goal.progress?.reached">{{ tt('Goal reached') }}</div>
                    <template v-else-if="item.goal.status === 'active'">
                        <div class="finance-text-over" v-if="item.goal.progress?.overdue">
                            {{ tt('format.misc.goalOverdue', { date: formatDate(item.goal.targetUnixTime) }) }}
                        </div>
                        <div v-else-if="item.goal.progress?.hasTargetDate">
                            {{ tt('format.misc.goalMonthlyNeeded', { amount: formatCents(item.goal.progress.monthlyNeeded, item.goal.currency), date: formatDate(item.goal.targetUnixTime) }) }}
                            <span :class="item.goal.progress.onTrack ? 'finance-text-ok' : 'finance-text-warning'">· {{ item.goal.progress.onTrack ? tt('On track') : tt('Behind') }}</span>
                        </div>
                        <div class="finance-text-warning" v-if="item.goal.progress?.source === 'jar' && item.goal.progress.missingAfterTax && item.goal.progress.saved >= item.goal.targetAmount">
                            {{ tt('save.missingAfterTax', { amount: formatCents(item.goal.progress.missingAfterTax, item.goal.currency) }) }}
                        </div>
                    </template>

                    <component :is="item.goal.placeKind === 'pending' ? 'div' : 'button'" type="button" class="save-place"
                               :class="{ 'save-place-pending': item.goal.placeKind === 'pending' }"
                               @click="openPlace(item.goal)">
                        <span>
                            <strong>{{ getPlaceText(item.goal) }}</strong>
                            <span class="save-place-shared" v-if="item.goal.sharedWith?.length">{{ tt('save.alsoOf', { names: item.goal.sharedWith.map(other => other.name).join(', ') }) }}</span>
                        </span>
                        <f7-icon f7="chevron_right" v-if="item.goal.placeKind !== 'pending'"></f7-icon>
                    </component>
                    <div class="finance-text-warning" v-if="item.goal.progress?.shortfall">
                        {{ tt('save.shortfall', { amount: formatCents(item.goal.progress.shortfall, item.goal.currency), place: getAccountName(item.goal.accountId) }) }}
                    </div>
                    <div class="text-color-gray finance-page-hint" v-if="isReserved(item.goal)">{{ tt('save.reserved') }}</div>
                    <save-jar-info :box="item.box" @edit="jarForm?.open(item.box)" v-if="item.box" />

                    <f7-button role="button" fill round large class="save-main" @click="goalMoney?.open(item.goal)">{{ getMainAction(item.goal) }}</f7-button>
                    <div class="save-actions">
                        <f7-button role="button" tonal round @click="takeOut(item.goal)" v-if="item.goal.progress?.saved">{{ tt('save.takeOut') }}</f7-button>
                        <f7-button role="button" tonal round @click="goalHistory?.open(item.goal)">{{ tt('save.history') }}</f7-button>
                        <f7-button role="button" tonal round @click="goalForm?.open(item.goal)">{{ tt(item.box ? 'save.editGoal' : 'Edit') }}</f7-button>
                        <template v-if="item.box">
                            <f7-button role="button" tonal round @click="jarCheck?.open(item.box)">{{ tt('Update value') }}</f7-button>
                            <f7-button role="button" tonal round @click="jarDetail?.open(item.box)">{{ tt('Deposits') }}</f7-button>
                            <f7-button role="button" tonal round @click="jarForm?.open(item.box)">{{ tt('save.editJar') }}</f7-button>
                        </template>
                    </div>
                </template>

                <template v-else>
                    <div class="save-values">
                        <span class="save-value">{{ formatCents(item.box.expected, item.box.currency) }}</span>
                    </div>
                    <template v-if="item.shares.length">
                        <div>{{ tt('save.split', { parts: item.shares.map(share => `${share.name} ${formatCents(share.amount, item.box.currency)}`).join(' · ') }) }}</div>
                        <div class="text-color-gray" v-if="item.box.expected >= sumShares(item.shares)">
                            {{ tt('save.withoutGoal', { amount: formatCents(item.box.expected - sumShares(item.shares), item.box.currency) }) }}
                        </div>
                        <div class="finance-text-warning" v-else>
                            {{ tt('save.shortfall', { amount: formatCents(sumShares(item.shares) - item.box.expected, item.box.currency), place: item.box.name }) }}
                        </div>
                    </template>
                    <save-jar-info :box="item.box" @edit="jarForm?.open(item.box)" />

                    <f7-button role="button" fill round large class="save-main" @click="addToJar(item.box)">{{ tt('Add') }}</f7-button>
                    <div class="save-actions">
                        <f7-button role="button" tonal round @click="takeFromJar(item.box)" v-if="item.box.balance > 0">{{ tt('save.withdraw') }}</f7-button>
                        <f7-button role="button" tonal round @click="jarCheck?.open(item.box)">{{ tt('Update value') }}</f7-button>
                        <f7-button role="button" tonal round @click="jarDetail?.open(item.box)">{{ tt('Deposits') }}</f7-button>
                        <f7-button role="button" tonal round @click="jarForm?.open(item.box)">{{ tt('Edit') }}</f7-button>
                    </div>
                </template>
            </div>
        </div>

        <f7-block v-if="list.done.length">
            <f7-button role="button" tonal round large :aria-expanded="showDone" @click="showDone = !showDone">{{ tt('save.done', { count: list.done.length }) }}</f7-button>
        </f7-block>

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
            <strong>{{ tt('format.misc.reserveCovers', { months: String(reserve.months).replace('.', ',') }) }}</strong>
            <f7-progressbar class="margin-vertical-half" :progress="reserve.progress" />
            <div class="text-color-gray">
                {{ tt('format.misc.reserveDetail', { total: formatCents(reserve.total), average: formatCents(reserve.averageExpense), target: RESERVE_TARGET_MONTHS }) }}
                <template v-if="reserve.estimated">{{ tt('savingsReserveEstimated') }}</template>
            </div>
        </f7-block>

        <f7-actions :opened="showNew" @actions:closed="showNew = false">
            <f7-actions-group>
                <f7-actions-button bold @click="goalForm?.open()">{{ tt('New goal') }}</f7-actions-button>
                <f7-actions-button bold @click="jarForm?.open()">{{ tt('New savings box') }}</f7-actions-button>
            </f7-actions-group>
            <f7-actions-group>
                <f7-actions-button color="red">{{ tt('Cancel') }}</f7-actions-button>
            </f7-actions-group>
        </f7-actions>

        <f7-sheet class="save-place-sheet" swipe-to-close backdrop close-by-backdrop-click :opened="!!placeGoal" @sheet:closed="placeGoal = null">
            <f7-page-content v-if="placeGoal">
                <f7-block-title medium>{{ getAccountName(placeGoal.accountId) }}</f7-block-title>
                <f7-list strong inset dividers>
                    <f7-list-item :title="tt(placeGoal.placeKind === 'jar' ? 'save.jarValue' : 'save.balance')" :after="formatCents(placeValue, placeGoal.currency)" />
                    <f7-list-item :key="share.goalId" :title="share.name" :after="formatCents(share.amount, placeGoal.currency)" v-for="share in placeShares" />
                    <f7-list-item :title="tt('save.noGoal')" :after="formatCents(Math.max(placeValue - sumShares(placeShares), 0), placeGoal.currency)" v-if="placeShares.length" />
                </f7-list>
                <f7-block><f7-button role="button" large fill sheet-close>{{ tt('Close') }}</f7-button></f7-block>
            </f7-page-content>
        </f7-sheet>

        <save-goal-form-popup ref="goalForm" :goals="goals" :boxes="boxes" @changed="onChanged" />
        <save-goal-money-popup ref="goalMoney" :goals="goals" :boxes="boxes" @changed="onChanged" />
        <save-goal-history-popup ref="goalHistory" @changed="onChanged" />
        <save-jar-form-popup ref="jarForm" :boxes="boxes" @changed="onChanged" />
        <save-jar-check-popup ref="jarCheck" @changed="onChanged" />
        <save-jar-detail-popup ref="jarDetail" />
    </f7-page>
</template>

<script setup lang="ts">
import MainTabBar from '@/components/mobile/MainTabBar.vue';
import MenuIcon from '@/components/mobile/MenuIcon.vue';
import EmptyState from '@/components/common/EmptyState.vue';
import ScreenHelp from '@/components/mobile/ScreenHelp.vue';
import FinanceAssistant from '@/components/common/FinanceAssistant.vue';
import SaveJarInfo from './SaveJarInfo.vue';
import SaveGoalFormPopup from './SaveGoalFormPopup.vue';
import SaveGoalMoneyPopup from './SaveGoalMoneyPopup.vue';
import SaveGoalHistoryPopup from './SaveGoalHistoryPopup.vue';
import SaveJarFormPopup from './SaveJarFormPopup.vue';
import SaveJarCheckPopup from './SaveJarCheckPopup.vue';
import SaveJarDetailPopup from './SaveJarDetailPopup.vue';
import { ref, useTemplateRef } from 'vue';
import { f7 } from 'framework7-vue';

import { useI18n } from '@/locales/helpers.ts';
import { useMobileSaveUi } from './financePageHelpers.ts';

import { useAccountsStore } from '@/stores/account.ts';

import { DEFAULT_ACCOUNT_COLOR } from '@/consts/color.ts';
import type { GoalResponse } from '@/models/finance_goal.ts';

import { RESERVE_TARGET_MONTHS } from '@/lib/finance_reserve.ts';
import { getJarTotal, getJarEntry, getJarWithdrawal, ownsJar } from '@/lib/finance/save.ts';
import { getAccountTone } from '@/lib/tone.ts';

import { useSaveList } from '@/views/base/finance/save/saveList.ts';

const { formatPercentToLocalizedNumerals } = useI18n();
const ui = useMobileSaveUi();
const { tt, defaultCurrency, formatCents, formatDate, getAccountName } = ui;

const accountsStore = useAccountsStore();

const showNew = ref<boolean>(false);
const goalForm = useTemplateRef<InstanceType<typeof SaveGoalFormPopup>>('goalForm');
const goalMoney = useTemplateRef<InstanceType<typeof SaveGoalMoneyPopup>>('goalMoney');
const goalHistory = useTemplateRef<InstanceType<typeof SaveGoalHistoryPopup>>('goalHistory');
const jarForm = useTemplateRef<InstanceType<typeof SaveJarFormPopup>>('jarForm');
const jarCheck = useTemplateRef<InstanceType<typeof SaveJarCheckPopup>>('jarCheck');
const jarDetail = useTemplateRef<InstanceType<typeof SaveJarDetailPopup>>('jarDetail');
const { loading, goals, boxes, showDone, placeGoal, list, shownItems, reserve, yieldRows, placeShares, placeValue, hasDefaultIcon, sumShares, getKind, getMood, getPlaceText, isReserved, getMainAction, openPlace, reload, onChanged } = useSaveList(ui);

type JarMoney = { accountId: string, currency: string, parentAccountId?: string };

function addToJar(box: JarMoney): void {
    openEntry(getJarEntry(box, accountsStore.allVisiblePlainAccounts));
}

function takeFromJar(box: JarMoney): void {
    openEntry(getJarWithdrawal(box, accountsStore.allVisiblePlainAccounts));
}

function openEntry(entry: ReturnType<typeof getJarEntry>): void {
    const query = new URLSearchParams(Object.entries(entry).map(([key, value]) => [key, String(value)])).toString();

    f7.views.main.router.navigate(`/transaction/add?${query}&noTransactionDraft=true`);
}

// Money leaves a goal's own box only by a real transfer: writing it down would change nothing.
function takeOut(goal: GoalResponse): void {
    const box = boxes.value.find(item => item.accountId === goal.accountId);

    if (ownsJar(goal) && box) {
        takeFromJar(box);
    } else {
        goalMoney.value?.open(goal, true);
    }
}

let entered = false;

// Coming back, for example from the transfer that took money out of a box, shows the new values.
function onBeforeIn(): void {
    if (entered) {
        reload();
    }

    entered = true;
}

reload();
</script>

<style>
.navbar .save-title {
    align-items: center;
}

.save-subtitle {
    font-size: 12px;
    font-weight: 500;
    line-height: 1.2;
    opacity: 0.7;
}

.save-new.button {
    min-height: 44px;
    padding-inline: 16px;
}

.save-total,
.save-card {
    line-height: 1.45;
}

.save-head {
    display: flex;
    align-items: center;
    gap: 12px;
}

.save-head-text {
    flex: 1;
    min-width: 0;
    overflow-wrap: anywhere;
}

.save-name {
    font-size: 17px;
    font-weight: 700;
}

.save-values {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    justify-content: space-between;
    gap: 8px;
    margin-top: 10px;
}

.save-value {
    font-size: 24px;
    font-weight: 700;
}

.save-bar.progressbar {
    height: 6px;
    border-radius: 3px;
    margin-block: 8px;
}

.save-place {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    box-sizing: border-box;
    width: 100%;
    min-height: 44px;
    margin-block: 10px 4px;
    padding: 8px 12px;
    border: 0;
    border-radius: 12px;
    font: inherit;
    text-align: start;
    color: var(--f7-theme-color);
    background: rgba(var(--f7-theme-color-rgb), 0.08);
}

.save-place-pending {
    color: var(--f7-text-color);
    background: none;
    border: 1px dashed rgba(128, 128, 128, 0.6);
}

.save-place-shared {
    display: block;
    font-size: 13px;
}

.save-main.button {
    margin-top: 12px;
}

.save-actions {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(92px, 1fr));
    gap: 8px;
    margin-top: 8px;
}

.save-actions .button {
    height: auto;
    min-height: 44px;
    line-height: 1.2;
    white-space: normal;
    text-transform: none;
}

.save-place-sheet {
    height: auto;
    max-height: 80vh;
}

.save-add.button {
    flex: 0 0 44px;
    width: 44px;
    height: 44px;
    padding: 0;
}
</style>
