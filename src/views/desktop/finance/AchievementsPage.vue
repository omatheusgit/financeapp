<template>
    <main-page-layout no-navbar>
        <template #page-actions>
            <v-btn density="compact" color="default" variant="text" class="ms-2"
                   :aria-label="tt('Refresh')" :icon="true" :disabled="loading" :loading="loading" @click="reload">
                <template #loader>
                    <v-progress-circular indeterminate size="20"/>
                </template>
                <v-icon :icon="mdiRefresh" size="24" />
                <v-tooltip activator="parent">{{ tt('Refresh') }}</v-tooltip>
            </v-btn>
        </template>

        <template #content>
            <v-skeleton-loader class="ebk-skeleton" type="article, list-item-avatar@3" v-if="!data && loading" />

            <v-row class="achievements" :class="{ 'achievements--empty': empty }" v-else-if="data">
                <v-col cols="12" :md="empty ? 12 : 7" data-tour="page-hint">
                    <!-- the loose assistant steps aside: one is enough on the screen -->
                    <div class="achievements__empty" data-own-assistant v-if="empty">
                        <FinanceAssistant character="piggy" mood="empty" :size="120" />
                        <div class="text-title-large">{{ tt('achievements.emptyTitle') }}</div>
                        <div class="text-medium-emphasis" v-if="closest">{{ tt('achievements.closest', closest) }}</div>
                    </div>

                    <template v-else>
                        <v-card class="achievements__fresh mb-3" :key="purchase.planId" v-for="purchase in fresh">
                            <v-card-text class="d-flex flex-column align-start">
                                <span class="achievements__pill">{{ tt('achievements.new') }}</span>
                                <span class="achievements__name">{{ tt('achievements.paidOffName', { name: purchase.name }) }}</span>
                                <span class="text-body-small text-medium-emphasis" v-if="!purchase.otherCurrency">
                                    {{ tt('achievements.freed', { amount: formatCents(purchase.lastAmount) }) }}
                                </span>
                            </v-card-text>
                        </v-card>
                        <h2 class="achievements__heading">{{ tt('achievements.earned', { count: done.length }) }}</h2>
                        <div class="achievements__empty" v-if="!done.length">
                            <div class="text-medium-emphasis">{{ tt('achievements.emptyTitle') }}</div>
                        </div>
                        <div class="achievements__grid">
                            <v-card tag="button" type="button" class="achievements__card" :key="item.key"
                                    :style="{ '--ebk-step': Math.min(index, 4) }" v-for="(item, index) in done"
                                    @click="openDetail(item)">
                                <span class="ebk-tone-badge ebk-tone--primary achievements__badge">
                                    <v-icon :icon="ICONS[item.kind]" size="20" />
                                </span>
                                <span class="achievements__card-text">
                                    <span class="achievements__kind text-primary">{{ tt(`achievements.kind.${item.kind}`) }}</span>
                                    <span class="achievements__name">{{ getName(item) }}</span>
                                    <span class="text-body-small text-medium-emphasis">{{ formatMonth(item.month) }}</span>
                                </span>
                                <v-icon class="align-self-center text-medium-emphasis" :icon="mdiChevronRight" size="20" />
                            </v-card>
                        </div>
                    </template>
                </v-col>

                <v-col cols="12" :md="empty ? 12 : 5">
                    <template v-if="open.length">
                        <h2 class="achievements__heading">{{ tt('achievements.inProgress') }}</h2>
                        <v-card class="mb-4">
                            <v-card-text class="d-flex flex-column ga-4">
                                <div :key="item.key" v-for="item in open">
                                    <div class="d-flex justify-space-between align-baseline ga-2 mb-1">
                                        <span class="font-weight-bold">{{ getOpenName(item) }}</span>
                                        <span class="text-body-small text-medium-emphasis text-right">{{ getOpenText(item) }}</span>
                                    </div>
                                    <v-progress-linear height="6" rounded color="primary" class="ebk-bar"
                                                       :aria-label="getOpenName(item)" :model-value="getOpenPercent(item)" />
                                </div>
                            </v-card-text>
                        </v-card>
                    </template>

                    <template v-if="data.purchases.length">
                        <h2 class="achievements__heading">{{ tt('achievements.paidOff') }}</h2>
                        <v-card>
                            <v-card-text>
                                <div class="mb-3" v-if="data.freedPerMonth > 0">
                                    <div class="achievements__freed">{{ formatCents(data.freedPerMonth) }}</div>
                                    <div class="text-body-small text-medium-emphasis mt-1">{{ tt('achievements.freedHint') }}</div>
                                </div>
                                <div class="achievements__purchase" :key="purchase.planId" v-for="purchase in data.purchases">
                                    <div>
                                        <div class="font-weight-bold">{{ purchase.name }}</div>
                                        <div class="text-body-small text-medium-emphasis">
                                            {{ tt('achievements.paidOffOn', { month: inSentence(formatMonth(monthOf(purchase.finishedUnixTime))), count: purchase.count }) }}
                                        </div>
                                    </div>
                                    <div class="text-no-wrap font-weight-bold">
                                        {{ formatCents(purchase.lastAmount) }}<span class="text-body-small text-medium-emphasis">{{ tt('achievements.perMonth') }}</span>
                                    </div>
                                </div>
                                <div class="text-body-small text-medium-emphasis mt-2">
                                    {{ tt('achievements.paidOffTotal', { amount: formatCents(data.paidOffTotal) }) }}
                                </div>
                            </v-card-text>
                        </v-card>
                    </template>
                </v-col>
            </v-row>

            <v-dialog width="420" v-model="showDetail">
                <v-card class="pa-2" v-if="detail">
                    <v-card-text class="d-flex flex-column ga-2">
                        <span class="ebk-tone-badge ebk-tone--primary achievements__badge">
                            <v-icon :icon="ICONS[detail.kind]" size="24" />
                        </span>
                        <span class="achievements__kind text-primary">{{ tt(`achievements.kind.${detail.kind}`) }}</span>
                        <span class="text-headline-small achievements__title">{{ getName(detail) }}</span>
                        <span class="text-body-small text-medium-emphasis">{{ tt('achievements.earnedIn', { month: inSentence(formatMonth(detail.month)) }) }}</span>
                        <p class="text-body-large mt-2">{{ getExplanation(detail) }}</p>
                        <v-btn class="achievements__close mt-2" variant="flat" rounded="pill" size="large" block
                               @click="showDetail = false">{{ tt('Close') }}</v-btn>
                    </v-card-text>
                </v-card>
            </v-dialog>

            <snack-bar ref="snackbar" />
        </template>
    </main-page-layout>
</template>

<script setup lang="ts">
import SnackBar from '@/components/desktop/SnackBar.vue';
import FinanceAssistant from '@/components/common/FinanceAssistant.vue';

import { ref, computed, onMounted, useTemplateRef } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import { useSettingsStore } from '@/stores/setting.ts';
import { useUserStore } from '@/stores/user.ts';
import { useFinanceAchievementsStore } from '@/stores/financeAchievements.ts';

import { DISPLAY_HIDDEN_AMOUNT } from '@/consts/numeral.ts';
import type { AchievementPurchaseResponse, AchievementsResponse } from '@/models/finance_achievement.ts';

import { parseBigDecimal } from '@/lib/numeral.ts';
import { parseDateTimeFromUnixTime } from '@/lib/datetime.ts';
import {
    type AchievementKind,
    type DoneAchievement,
    type OpenAchievement,
    getDoneAchievements,
    getMonthUnixTime,
    getOpenAchievements,
    getOpenPercent,
    getRunStartMonth,
    hasNoAchievements
} from '@/lib/finance/achievements.ts';

import { mdiRefresh, mdiChevronRight, mdiFlagVariantOutline, mdiPiggyBankOutline, mdiTrendingUp, mdiSpeedometerMedium, mdiCalendarCheckOutline, mdiShieldCheckOutline } from '@mdi/js';

type SnackBarType = InstanceType<typeof SnackBar>;

const ICONS: Record<AchievementKind, string> = {
    goal: mdiFlagVariantOutline,
    saving: mdiPiggyBankOutline,
    inBlack: mdiTrendingUp,
    withinLimits: mdiSpeedometerMedium,
    billsOnTime: mdiCalendarCheckOutline,
    reserve: mdiShieldCheckOutline
};

const {
    tt,
    getCurrentLanguageTag,
    formatAmountToLocalizedNumeralsWithCurrency,
    formatNumberToLocalizedNumerals,
    formatDateTimeToGregorianLikeLongYearMonth,
    formatDateTimeToGregorianLikeLongMonth
} = useI18n();

const settingsStore = useSettingsStore();
const userStore = useUserStore();

const snackbar = useTemplateRef<SnackBarType>('snackbar');

const loading = ref<boolean>(true);
const achievementsStore = useFinanceAchievementsStore();

const data = ref<AchievementsResponse | null>(null);
const detail = ref<DoneAchievement | null>(null);
const showDetail = ref<boolean>(false);

const done = computed<DoneAchievement[]>(() => data.value ? getDoneAchievements(data.value, monthOf) : []);
const fresh = computed<AchievementPurchaseResponse[]>(() => data.value?.purchases.filter(item => achievementsStore.freshPurchaseIds.includes(item.planId)) ?? []);
const open = computed<OpenAchievement[]>(() => data.value ? getOpenAchievements(data.value) : []);
const empty = computed<boolean>(() => !!data.value && hasNoAchievements(data.value));

const closest = computed<{ name: string, progress: string } | null>(() => {
    const item = open.value[0];
    return item ? { name: getOpenName(item), progress: lowerFirst(getOpenText(item)) } : null;
});

function lowerFirst(text: string): string {
    return text.charAt(0).toLocaleLowerCase() + text.slice(1);
}

// Portuguese writes month names in lower case inside a sentence.
function inSentence(month: string): string {
    return getCurrentLanguageTag().startsWith('pt') ? month.toLocaleLowerCase() : month;
}

function upperFirst(text: string): string {
    return text.charAt(0).toLocaleUpperCase() + text.slice(1);
}

function monthOf(unixTime: number): string {
    return parseDateTimeFromUnixTime(unixTime).getGregorianCalendarYearDashMonth();
}

function formatMonth(month: string): string {
    return upperFirst(formatDateTimeToGregorianLikeLongYearMonth(parseDateTimeFromUnixTime(getMonthUnixTime(month))));
}

function formatMonthName(month: string): string {
    return inSentence(formatDateTimeToGregorianLikeLongMonth(parseDateTimeFromUnixTime(getMonthUnixTime(month))));
}

// Follows the eye of the top bar.
function formatCents(cents: number): string {
    const amount = settingsStore.appSettings.showAmountInHomePage ? parseBigDecimal(cents) : DISPLAY_HIDDEN_AMOUNT;
    return formatAmountToLocalizedNumeralsWithCurrency(amount, userStore.currentUserDefaultCurrency);
}

function getName(item: DoneAchievement): string {
    if (item.kind === 'goal') {
        return item.name;
    } else if (item.kind === 'reserve') {
        return item.mark === 1 ? tt('achievements.reserveOne') : tt('achievements.reserveMany', { count: item.mark });
    }

    return item.mark === 1 ? tt('achievements.oneMonth') : tt('achievements.record', { count: item.mark });
}

function getExplanation(item: DoneAchievement): string {
    if (item.kind === 'goal') {
        return tt('achievements.text.goal', { amount: formatCents(item.targetAmount) });
    } else if (item.kind === 'reserve') {
        return item.mark === 1 ? tt('achievements.text.reserveOne') : tt('achievements.text.reserve', { count: item.mark });
    } else if (item.mark === 1) {
        return upperFirst(tt(`achievements.text.${item.kind}One`, { month: formatMonthName(item.month) }));
    }

    // the month names need the year only when the run crosses one
    const from = getRunStartMonth(item.month, item.mark);
    const format = from.slice(0, 4) === item.month.slice(0, 4) ? formatMonthName : (month: string) => inSentence(formatMonth(month));

    return tt(`achievements.text.${item.kind}`, { from: format(from), to: format(item.month) });
}

function getOpenName(item: OpenAchievement): string {
    return item.kind === 'purchase' ? item.name : tt(`achievements.kind.${item.kind}`);
}

function getOpenText(item: OpenAchievement): string {
    if (item.kind === 'purchase') {
        const left = item.total - item.current;

        if (left < 1) {
            return tt('achievements.waitingStatement');
        }

        return left === 1 ? tt('achievements.oneLeft') : tt('achievements.installments', { current: item.current, total: item.total });
    } else if (item.kind === 'reserve') {
        return tt('achievements.reserveProgress', { current: formatNumberToLocalizedNumerals(item.current, 1), total: item.total });
    }

    return tt('achievements.current', { current: item.current, total: item.total });
}

function openDetail(item: DoneAchievement): void {
    detail.value = item;
    showDetail.value = true;
}

function reload(): void {
    loading.value = true;

    achievementsStore.loadAchievements().then(result => {
        data.value = result;
    }).catch(error => {
        if (!error.processed) {
            snackbar.value?.showError(error.response?.data?.errorMessage ? { error: error.response.data } : 'achievements.loadFailed');
        }
    }).finally(() => {
        loading.value = false;
    });
}

onMounted(reload);
</script>

<style>
.achievements__heading {
    margin-block-end: 8px;
    font-size: 1.0625rem;
}

.v-card.achievements__fresh {
    border: 2px solid rgb(var(--v-theme-primary));
}

.achievements__pill {
    padding: 1px 10px;
    border-radius: 999px;
    font-size: 0.6875rem;
    font-weight: 700;
}

.v-theme--light .achievements__pill {
    background: var(--ebk-lime);
    color: var(--ebk-on-lime);
}

.v-theme--dark .achievements__pill {
    background: var(--ebk-dark-action);
    color: var(--ebk-dark-on-action);
}

.achievements__grid {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 10px;
}

.v-card.achievements__card {
    display: flex;
    align-items: flex-start;
    gap: 10px;
    padding: 12px 12px 12px 16px;
    text-align: start;
    cursor: pointer;
}

.achievements__badge.ebk-tone-badge {
    width: 44px;
    height: 44px;
    border-radius: 50%;
}

.achievements__card-text {
    display: flex;
    flex: 1;
    flex-direction: column;
    min-width: 0;
}

.achievements__kind {
    font-size: 0.75rem;
    font-weight: 700;
}

.achievements__name,
.achievements__title {
    font-family: var(--ebk-heading-font);
    font-weight: 700;
    overflow-wrap: anywhere;
}

.achievements__empty {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 8px;
    padding: 32px 16px;
    text-align: center;
}

.achievements--empty {
    max-width: 640px;
    margin-inline: auto;
}

.achievements__freed {
    display: inline-block;
    font-family: var(--ebk-heading-font);
    font-size: 1.75rem;
    font-weight: 700;
}

.v-theme--light .achievements__freed {
    padding: 0 14px;
    border-radius: 999px;
    background: var(--ebk-lime);
    color: var(--ebk-on-lime);
}

.v-theme--dark .achievements__freed {
    color: var(--ebk-dark-amount);
}

.achievements__purchase {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    padding-block: 10px;
    border-block-start: 1px solid rgba(var(--ebk-border), 0.12);
}

.v-btn.achievements__close {
    background: var(--ebk-lime);
    color: var(--ebk-on-lime);
}
</style>
