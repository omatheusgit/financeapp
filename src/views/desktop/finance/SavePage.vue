<template>
    <main-page-layout no-navbar>
        <template #page-actions>
            <v-btn density="compact" color="default" variant="text" class="ms-2"
                   :aria-label="tt('Refresh')" :icon="true" :loading="loading" :disabled="loading" @click="reload()">
                <template #loader>
                    <v-progress-circular indeterminate size="20"/>
                </template>
                <v-icon :icon="mdiRefresh" size="24" />
                <v-tooltip activator="parent">{{ tt('Refresh') }}</v-tooltip>
            </v-btn>
            <v-btn color="primary" variant="flat" rounded="pill" :prepend-icon="mdiPlus" :disabled="loading" data-tour="new">
                {{ tt('save.new') }}
                <v-menu activator="parent" location="bottom end">
                    <v-list>
                        <v-list-item :title="tt('New goal')" :prepend-icon="mdiFlag" @click="goalForm?.open()" />
                        <v-list-item :title="tt('New savings box')" :prepend-icon="mdiPiggyBank" @click="jarForm?.open()" />
                    </v-list>
                </v-menu>
            </v-btn>
        </template>

        <template #content>
            <div class="text-medium-emphasis mb-3">{{ tt('Goals and savings boxes') }}</div>

            <v-card class="mb-4 save-total" v-if="boxes.length">
                <v-card-text class="d-flex align-baseline flex-wrap ga-3">
                    <span class="text-medium-emphasis">{{ tt('save.inJars') }}</span>
                    <span class="save-value">{{ ui.formatCents(getJarTotal(boxes, defaultCurrency)) }}</span>
                    <span class="text-caption text-medium-emphasis" v-if="boxes.some(box => box.pendingYield)">{{ tt('savingsEstimateBeforeTax') }}</span>
                </v-card-text>
            </v-card>

            <v-card class="mb-4" v-if="!loading && !list.items.length && !list.done.length && !list.archived.length">
                <v-card-text>
                    <EmptyState illustration="piggy" :title="tt('save.empty')" :hint="tt('save.emptyHint')" />
                </v-card-text>
            </v-card>

            <v-row>
                <v-col cols="12" md="6" lg="4" :key="item.key" v-for="item in shownItems">
                    <v-card :class="['h-100', 'd-flex', 'flex-column', 'save-card', `save-card-${item.kind}`]">
                        <v-card-item>
                            <template #prepend>
                                <span class="ebk-tone-badge ebk-tone-badge--sm" :class="item.kind === 'goal' ? 'ebk-tone--primary' : `ebk-tone--${getAccountTone()}`">
                                    <!-- a flag for a goal and the pig bank for a box, unless the person picked an icon -->
                                    <v-icon :icon="item.kind === 'goal' ? mdiFlag : mdiPiggyBank" v-if="hasDefaultIcon(item.kind === 'goal' ? item.goal.icon : item.box.icon)" />
                                    <ItemIcon size="32px" icon-type="account" :icon-id="item.kind === 'goal' ? item.goal.icon : item.box.icon" v-else />
                                </span>
                            </template>
                            <v-card-title class="text-wrap">{{ getName(item) }}</v-card-title>
                            <v-card-subtitle class="text-wrap">{{ getKind(item) }}</v-card-subtitle>
                            <template #append>
                                <FinanceAssistant character="piggy" :size="56" :mood="getMood(item)" />
                                <v-btn density="comfortable" variant="text" :icon="true" :aria-label="tt('format.misc.saveOptions', { name: getName(item) })"
                                       @click="options = item">
                                    <v-icon :icon="mdiChevronRight" size="22" />
                                </v-btn>
                            </template>
                        </v-card-item>

                        <v-card-text class="flex-grow-1">
                            <template v-if="item.kind === 'goal'">
                                <div class="d-flex align-baseline justify-space-between flex-wrap ga-2">
                                    <span class="save-value">{{ ui.formatCents(item.goal.progress?.saved ?? 0, item.goal.currency) }}</span>
                                    <span class="text-medium-emphasis">{{ tt('save.of', { amount: ui.formatCents(item.goal.targetAmount, item.goal.currency) }) }}</span>
                                </div>
                                <v-progress-linear height="6" rounded class="ebk-bar my-2" color="primary" :model-value="item.goal.progress?.percent ?? 0" />
                                <div class="text-medium-emphasis">
                                    {{ formatPercentToLocalizedNumerals(item.goal.progress?.percent ?? 0, 0, '<1') }}<template v-if="item.goal.progress?.remaining"> · {{ tt('save.remaining', { amount: ui.formatCents(item.goal.progress.remaining, item.goal.currency) }) }}</template>
                                </div>
                                <div class="d-flex align-center mt-2 text-primary" v-if="item.goal.progress?.reached">
                                    <v-icon size="18" class="me-1" :icon="mdiCheckCircleOutline" />{{ tt('Goal reached') }}
                                </div>
                                <template v-else-if="item.goal.status === 'active'">
                                    <div class="mt-2 text-error" v-if="item.goal.progress?.overdue">
                                        {{ tt('format.misc.goalOverdue', { date: ui.formatDate(item.goal.targetUnixTime) }) }}
                                    </div>
                                    <div class="mt-2" v-else-if="item.goal.progress?.hasTargetDate">
                                        {{ tt('format.misc.goalMonthlyNeeded', { amount: ui.formatCents(item.goal.progress.monthlyNeeded, item.goal.currency), date: ui.formatDate(item.goal.targetUnixTime) }) }}
                                        <v-chip size="x-small" class="ms-1" :color="item.goal.progress.onTrack ? 'primary' : 'warning'">
                                            {{ item.goal.progress.onTrack ? tt('On track') : tt('Behind') }}
                                        </v-chip>
                                    </div>
                                    <div class="text-warning" v-if="item.goal.progress?.source === 'jar' && item.goal.progress.missingAfterTax && item.goal.progress.saved >= item.goal.targetAmount">
                                        {{ tt('save.missingAfterTax', { amount: ui.formatCents(item.goal.progress.missingAfterTax, item.goal.currency) }) }}
                                    </div>
                                </template>

                                <v-btn block class="save-place mt-3 justify-space-between" variant="tonal" color="primary" height="auto"
                                       :append-icon="mdiChevronRight" @click="openPlace(item.goal)" v-if="item.goal.placeKind !== 'pending'">
                                    <span class="text-start py-2">
                                        <strong>{{ getPlaceText(item.goal) }}</strong>
                                        <span class="d-block text-caption" v-if="item.goal.sharedWith?.length">{{ tt('save.alsoOf', { names: item.goal.sharedWith.map(other => other.name).join(', ') }) }}</span>
                                    </span>
                                </v-btn>
                                <div class="save-place-pending mt-3 pa-3" v-else><strong>{{ getPlaceText(item.goal) }}</strong></div>
                                <div class="text-warning mt-2" v-if="item.goal.progress?.shortfall">
                                    {{ tt('save.shortfall', { amount: ui.formatCents(item.goal.progress.shortfall, item.goal.currency), place: ui.getAccountName(item.goal.accountId) }) }}
                                </div>
                                <div class="text-caption text-medium-emphasis mt-2" v-if="isReserved(item.goal)">{{ tt('save.reserved') }}</div>
                                <jar-info :box="item.box" @edit="jarForm?.open(item.box)" v-if="item.box" />
                            </template>

                            <template v-else>
                                <div class="d-flex align-baseline justify-space-between flex-wrap ga-2">
                                    <span class="save-value">{{ ui.formatCents(item.box.expected, item.box.currency) }}</span>
                                    <span class="text-caption text-medium-emphasis" v-if="item.box.pendingYield">{{ item.box.taxKind === 'exempt' ? tt('savingsEstimate') : tt('savingsEstimateBeforeTax') }}</span>
                                </div>
                                <template v-if="item.shares.length">
                                    <div class="mt-2">{{ tt('save.split', { parts: item.shares.map(share => `${share.name} ${ui.formatCents(share.amount, item.box.currency)}`).join(' · ') }) }}</div>
                                    <div class="text-medium-emphasis" v-if="item.box.expected >= sumShares(item.shares)">
                                        {{ tt('save.withoutGoal', { amount: ui.formatCents(item.box.expected - sumShares(item.shares), item.box.currency) }) }}
                                    </div>
                                    <div class="text-warning" v-else>
                                        {{ tt('save.shortfall', { amount: ui.formatCents(sumShares(item.shares) - item.box.expected, item.box.currency), place: item.box.name }) }}
                                    </div>
                                </template>
                                <jar-info :box="item.box" @edit="jarForm?.open(item.box)" />
                            </template>
                        </v-card-text>

                        <v-card-actions class="px-4 pb-4">
                            <template v-if="item.kind === 'goal'">
                                <v-btn class="flex-grow-1" color="primary" variant="flat" rounded="pill" :prepend-icon="mdiPlus"
                                       :disabled="item.goal.status === 'archived'" @click="putIn(item.goal)">{{ getMainAction(item.goal) }}</v-btn>
                            </template>
                            <template v-else>
                                <v-btn class="flex-grow-1" color="primary" variant="flat" rounded="pill" :prepend-icon="mdiPlus"
                                       @click="addToJar(item.box)">{{ tt('Add') }}</v-btn>
                                <v-btn color="primary" variant="tonal" rounded="pill" :disabled="item.box.balance <= 0"
                                       @click="takeFromJar(item.box)">{{ tt('save.withdraw') }}</v-btn>
                                <v-btn color="primary" variant="tonal" rounded="pill" @click="jarCheck?.open(item.box)">{{ tt('Update value') }}</v-btn>
                            </template>
                        </v-card-actions>
                    </v-card>
                </v-col>
            </v-row>

            <div class="d-flex flex-wrap ga-2 mt-4" v-if="list.done.length || list.archived.length">
                <v-btn variant="tonal" rounded="pill" :aria-expanded="showDone" @click="showDone = !showDone" v-if="list.done.length">
                    {{ tt('save.done', { count: list.done.length }) }}
                </v-btn>
                <v-btn variant="tonal" rounded="pill" :aria-expanded="showArchived" @click="showArchived = !showArchived" v-if="list.archived.length">
                    {{ tt('save.archived', { count: list.archived.length }) }}
                </v-btn>
            </div>

            <v-row class="mt-2" v-if="reserve || yieldByClass.months.length">
                <v-col cols="12" :md="yieldByClass.months.length ? 5 : 12" v-if="reserve">
                    <v-card class="h-100 savings-summary-card">
                        <v-card-item :title="tt('Emergency reserve')" />
                        <v-card-text>
                            <template v-if="!reserve.needsCost">
                                <div class="save-value mb-2">{{ tt('format.misc.reserveCovers', { months: String(reserve.months).replace('.', ',') }) }}</div>
                                <v-progress-linear height="6" rounded color="primary" class="ebk-bar mb-2" :model-value="reserve.progress" />
                                <div class="mb-2 reserve-stage">{{ tt(`reserve.stage.${reserve.stage}`, { green: reserve.greenMonths, full: reserve.fullMonths }) }}<template v-if="!reserve.confirmed"> {{ tt('reserve.unconfirmed') }}</template></div>
                            </template>
                            <div class="text-medium-emphasis">
                                {{ tt('format.misc.reserveDetail', { total: ui.formatCents(reserve.total) }) }}
                                <template v-if="reserve.estimated">{{ tt('savingsReserveEstimated') }}</template>
                            </div>
                            <v-btn class="reserve-cost mt-3" variant="tonal" color="primary" rounded="pill" @click="reserveSettings?.open(reserve)">
                                {{ reserve.needsCost ? tt('reserve.informCost') : tt('reserve.cost', { amount: ui.formatCents(reserve.monthlyCost) }) }}
                            </v-btn>
                        </v-card-text>
                    </v-card>
                </v-col>
                <v-col cols="12" :md="reserve ? 7 : 12" v-if="yieldByClass.months.length">
                    <v-card class="h-100 savings-summary-card">
                        <v-card-item :title="tt('Yield by month')" :subtitle="tt('savingsYieldChartHint')" />
                        <v-card-text>
                            <v-chart autoresize class="savings-yield-chart" :option="yieldChartOptions"
                                     :update-options="{ notMerge: true }" v-if="yieldByClass.months.length > 1" />
                            <template v-else>
                                <div class="save-value">{{ ui.formatCents(yieldRows[0]?.total ?? 0) }}</div>
                                <div class="text-medium-emphasis">{{ yieldRows[0]?.month }}</div>
                                <div class="text-caption text-medium-emphasis mt-2">{{ tt('savingsYieldChartLater') }}</div>
                            </template>
                        </v-card-text>
                    </v-card>
                </v-col>
            </v-row>

            <div class="text-caption text-medium-emphasis mt-4" v-if="boxes.length">{{ tt('savingsPageHint') }}</div>
            <div class="text-caption text-medium-emphasis mt-1" v-if="goals.length">{{ tt('goalsPageHint') }}</div>

            <!-- the other actions of a card -->
            <v-dialog width="460" :model-value="!!options" @update:model-value="options = null">
                <v-card class="pa-2" v-if="options">
                    <template #title>{{ getName(options) }}</template>
                    <template #subtitle>{{ getKind(options) }}</template>
                    <v-card-text class="d-flex flex-column ga-2" @click="options = null">
                        <template v-if="options.kind === 'goal'">
                            <v-btn color="primary" variant="flat" rounded="pill" :disabled="options.goal.status === 'archived'"
                                   @click="putIn(options.goal)">{{ getMainAction(options.goal) }}</v-btn>
                            <v-btn variant="tonal" color="primary" rounded="pill" @click="takeOut(options.goal)" v-if="options.goal.progress?.saved">{{ tt('save.takeOut') }}</v-btn>
                            <v-btn variant="tonal" color="primary" rounded="pill" @click="goalHistory?.open(options.goal)">{{ tt('save.history') }}</v-btn>
                            <v-btn variant="tonal" color="primary" rounded="pill" @click="goalForm?.open(options.goal)">{{ tt(options.box ? 'save.editGoal' : 'Edit') }}</v-btn>
                        </template>
                        <template v-else>
                            <v-btn color="primary" variant="flat" rounded="pill" @click="addToJar(options.box)">{{ tt('Add') }}</v-btn>
                            <v-btn variant="tonal" color="primary" rounded="pill" @click="takeFromJar(options.box)" v-if="options.box.balance > 0">{{ tt('save.withdraw') }}</v-btn>
                        </template>
                        <template v-if="options.box">
                            <v-btn variant="tonal" color="primary" rounded="pill" @click="jarCheck?.open(options.box)">{{ tt('Update value') }}</v-btn>
                            <v-btn variant="tonal" color="primary" rounded="pill" @click="jarDetail?.open(options.box)">{{ tt('Deposits') }}</v-btn>
                            <v-btn variant="tonal" color="primary" rounded="pill" @click="jarForm?.open(options.box)">{{ tt(options.kind === 'goal' ? 'save.editJar' : 'Edit') }}</v-btn>
                        </template>
                    </v-card-text>
                    <v-card-actions class="justify-end">
                        <v-btn variant="text" @click="options = null">{{ tt('Close') }}</v-btn>
                    </v-card-actions>
                </v-card>
            </v-dialog>

            <!-- where the money of a goal stays -->
            <v-dialog width="460" :model-value="!!placeGoal" @update:model-value="placeGoal = null">
                <v-card class="pa-2" v-if="placeGoal">
                    <template #title>{{ ui.getAccountName(placeGoal.accountId) }}</template>
                    <v-card-text>
                        <div class="d-flex justify-space-between">
                            <span class="text-medium-emphasis">{{ tt(placeGoal.placeKind === 'jar' ? 'save.jarValue' : 'save.balance') }}</span>
                            <span>{{ ui.formatCents(placeValue, placeGoal.currency) }}</span>
                        </div>
                        <div class="d-flex justify-space-between" :key="share.goalId" v-for="share in placeShares">
                            <span class="text-medium-emphasis">{{ share.name }}</span>
                            <span>{{ ui.formatCents(share.amount, placeGoal.currency) }}</span>
                        </div>
                        <div class="d-flex justify-space-between" v-if="placeShares.length">
                            <span class="text-medium-emphasis">{{ tt('save.noGoal') }}</span>
                            <span>{{ ui.formatCents(Math.max(placeValue - sumShares(placeShares), 0), placeGoal.currency) }}</span>
                        </div>
                    </v-card-text>
                    <v-card-actions class="justify-end">
                        <v-btn variant="text" @click="placeGoal = null">{{ tt('Close') }}</v-btn>
                    </v-card-actions>
                </v-card>
            </v-dialog>

            <goal-form-dialog ref="goalForm" :goals="goals" :boxes="boxes" @changed="onChanged" />
            <goal-money-dialog ref="goalMoney" :goals="goals" :boxes="boxes" @changed="onChanged" />
            <goal-history-dialog ref="goalHistory" @changed="onChanged" />
            <jar-form-dialog ref="jarForm" :boxes="boxes" @changed="onChanged" />
            <jar-check-dialog ref="jarCheck" @changed="onChanged" />
            <jar-detail-dialog ref="jarDetail" />
            <reserve-settings-dialog ref="reserveSettings" @changed="reload()" />
            <edit-dialog ref="editDialog" :type="TransactionEditPageType.Transaction" />
        </template>
    </main-page-layout>
</template>

<script setup lang="ts">
import EmptyState from '@/components/common/EmptyState.vue';
import FinanceAssistant from '@/components/common/FinanceAssistant.vue';
import EditDialog from '@/views/desktop/transactions/list/dialogs/EditDialog.vue';
import GoalFormDialog from './save/GoalFormDialog.vue';
import GoalMoneyDialog from './save/GoalMoneyDialog.vue';
import GoalHistoryDialog from './save/GoalHistoryDialog.vue';
import JarFormDialog from './save/JarFormDialog.vue';
import JarCheckDialog from './save/JarCheckDialog.vue';
import JarDetailDialog from './save/JarDetailDialog.vue';
import JarInfo from './save/JarInfo.vue';
import ReserveSettingsDialog from './save/ReserveSettingsDialog.vue';
import { ref, computed, onMounted, useTemplateRef } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import { useSaveList } from '@/views/base/finance/save/saveList.ts';
import { useDesktopSaveUi } from './save/ui.ts';

import { useAccountsStore } from '@/stores/account.ts';
import { useDesktopPageStore } from '@/stores/desktopPage.ts';

import { TransactionEditPageType } from '@/views/base/transactions/TransactionEditPageBase.ts';
import { DEFAULT_CHART_COLORS } from '@/consts/color.ts';
import type { GoalResponse } from '@/models/finance_goal.ts';

import { buildYieldByClass } from '@/lib/finance/savings.ts';
import { type SaveItem, getJarTotal, getJarEntry, getJarWithdrawal, getAssetClassOptions, ownsJar } from '@/lib/finance/save.ts';
import { TransactionType } from '@/core/transaction.ts';
import { getChartFontFamily } from '@/lib/ui/chart.ts';
import { getAccountTone } from '@/lib/tone.ts';

import { mdiPlus, mdiRefresh, mdiFlag, mdiPiggyBank, mdiChevronRight, mdiCheckCircleOutline } from '@mdi/js';

const { formatPercentToLocalizedNumerals } = useI18n();
const ui = useDesktopSaveUi();
const { tt } = ui;

const accountsStore = useAccountsStore();
const desktopPageStore = useDesktopPageStore();

const { loading, goals, boxes, closedMonths, showDone, showArchived, placeGoal, list, shownItems, reserve, yieldRows, placeShares, placeValue, hasDefaultIcon, sumShares, getKind, getMood, getPlaceText, isReserved, getMainAction, openPlace, reload, onChanged } = useSaveList(ui);

const goalForm = useTemplateRef<InstanceType<typeof GoalFormDialog>>('goalForm');
const goalMoney = useTemplateRef<InstanceType<typeof GoalMoneyDialog>>('goalMoney');
const goalHistory = useTemplateRef<InstanceType<typeof GoalHistoryDialog>>('goalHistory');
const jarForm = useTemplateRef<InstanceType<typeof JarFormDialog>>('jarForm');
const jarCheck = useTemplateRef<InstanceType<typeof JarCheckDialog>>('jarCheck');
const jarDetail = useTemplateRef<InstanceType<typeof JarDetailDialog>>('jarDetail');
const reserveSettings = useTemplateRef<InstanceType<typeof ReserveSettingsDialog>>('reserveSettings');
const editDialog = useTemplateRef<InstanceType<typeof EditDialog>>('editDialog');
const options = ref<SaveItem | null>(null);

const defaultCurrency = computed<string>(() => ui.defaultCurrency.value);
const yieldByClass = computed(() => {
    const now = new Date();
    const currentMonth = `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}`;

    return buildYieldByClass(closedMonths.value, boxes.value, currentMonth);
});

const yieldChartOptions = computed<object>(() => {
    const { months, series } = yieldByClass.value;

    return {
        textStyle: { fontFamily: getChartFontFamily() },
        color: DEFAULT_CHART_COLORS.map(color => `#${color}`),
        animation: false,
        grid: { left: 16, right: 16, top: 32, bottom: 8, containLabel: true },
        legend: { top: 0 },
        tooltip: {
            trigger: 'axis',
            axisPointer: { type: 'shadow' },
            valueFormatter: (value: number) => ui.formatCents(value)
        },
        xAxis: { type: 'category', data: months.map(month => `${month.slice(5)}/${month.slice(0, 4)}`) },
        // Values are whole centavos: without minInterval small amounts repeat labels.
        yAxis: { type: 'value', minInterval: 1, axisLabel: { formatter: (value: number) => ui.formatCents(value) } },
        series: getAssetClassOptions(tt).map(option => ({
            name: option.title,
            type: 'bar',
            stack: 'yield',
            barMaxWidth: 48,
            data: series[option.value]
        }))
    };
});

function getName(item: SaveItem): string {
    return item.kind === 'goal' ? item.goal.name : item.box.name;
}

function openEntry(entry: { type: number, accountId: string, destinationAccountId?: string }): void {
    editDialog.value?.open({ ...entry, noTransactionDraft: true }).then(result => {
        if (result && result.message) {
            desktopPageStore.addToast(result.message);
        }

        onChanged();
    }).catch(error => {
        if (error) {
            desktopPageStore.addErrorToast(error);
        }
    });
}

function addToJar(box: { accountId: string, currency: string, parentAccountId?: string }): void {
    openEntry(getJarEntry(box, accountsStore.allVisiblePlainAccounts));
}

function takeFromJar(box: { accountId: string, currency: string, parentAccountId?: string }): void {
    openEntry(getJarWithdrawal(box, accountsStore.allVisiblePlainAccounts));
}

// With no other account to move money from, a goal's own box records an income, like a box alone.
function putIn(goal: GoalResponse): void {
    const box = boxes.value.find(item => item.accountId === goal.accountId);

    if (ownsJar(goal) && box && getJarEntry(box, accountsStore.allVisiblePlainAccounts).type === TransactionType.Income) {
        addToJar(box);
    } else {
        goalMoney.value?.open(goal);
    }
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

onMounted(() => {
    reload();
});
</script>

<style>
.reserve-cost .v-btn__content {
    white-space: normal;
}

.save-value {
    font-size: 1.5rem;
    font-weight: 700;
    line-height: 1.3;
}

.savings-yield-chart {
    width: 100%;
    height: 220px;
}

.save-card .save-place .v-btn__content {
    flex: 1;
    justify-content: start;
    white-space: normal;
    text-align: start;
}

.save-place-pending {
    border: 1px dashed rgba(var(--ebk-border), 0.4);
    border-radius: 12px;
}
</style>
