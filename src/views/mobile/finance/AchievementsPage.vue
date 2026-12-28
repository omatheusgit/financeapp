<template>
    <f7-page ptr class="achievements-page" @ptr:refresh="reload">
        <f7-navbar>
            <f7-nav-left :back-link="tt('Back')"></f7-nav-left>
            <f7-nav-title :title="tt('Achievements')"></f7-nav-title>
            <f7-nav-right>
                <screen-help path="/finance/achievements" />
            </f7-nav-right>
        </f7-navbar>

        <template #fixed>
            <main-tab-bar active="menu" />
        </template>

        <f7-list strong inset dividers class="margin-vertical-half skeleton-text" aria-hidden="true" v-if="!data && loading">
            <f7-list-item title="Achievement name" footer="Kind and month" :key="index" v-for="index in 3">
                <template #media><span class="ebk-tone-badge achievements__badge"></span></template>
            </f7-list-item>
        </f7-list>

        <template v-else-if="data">
            <!-- the loose assistant steps aside: one is enough on the screen -->
            <f7-block strong inset class="achievements__empty" data-tour="page-hint" data-own-assistant v-if="empty">
                <FinanceAssistant character="piggy" mood="empty" :size="120" />
                <div class="achievements__empty-title">{{ tt('achievements.emptyTitle') }}</div>
                <div class="text-color-gray" v-if="closest">{{ tt('achievements.closest', closest) }}</div>
            </f7-block>

            <template v-else>
                <f7-block strong inset class="achievements__fresh" :key="purchase.planId" v-for="purchase in fresh">
                    <span class="achievements__pill">{{ tt('achievements.new') }}</span>
                    <span class="achievements__fresh-name">{{ tt('achievements.paidOffName', { name: purchase.name }) }}</span>
                    <span class="achievements__small text-color-gray" v-if="!purchase.otherCurrency">
                        {{ tt('achievements.freed', { amount: formatCents(purchase.lastAmount) }) }}
                    </span>
                </f7-block>

                <f7-block-title class="achievements__heading" data-tour="page-hint">{{ tt('achievements.earned', { count: done.length }) }}</f7-block-title>
                <f7-block class="margin-vertical-half text-color-gray" v-if="!done.length">{{ tt('achievements.emptyTitle') }}</f7-block>
                <f7-list strong inset dividers class="achievements__list achievements__earned" v-else>
                    <f7-list-item link="#" :title="getDoneName(item, translate)" :key="item.key" v-for="item in done" @click="openDetail(item)">
                        <template #media>
                            <span class="ebk-tone-badge ebk-tone--primary achievements__badge">
                                <menu-icon :name="ICONS[item.kind]" />
                            </span>
                        </template>
                        <template #footer>
                            <div class="achievements__kind text-color-primary">{{ tt(`achievements.kind.${item.kind}`) }}</div>
                            <div class="text-color-gray">{{ formatMonth(item.month) }}</div>
                        </template>
                    </f7-list-item>
                </f7-list>
            </template>

            <template v-if="open.length">
                <f7-block-title class="achievements__heading">{{ tt('achievements.inProgress') }}</f7-block-title>
                <f7-list strong inset dividers class="achievements__list achievements__open">
                    <f7-list-item class="finance-progress-item" :title="getOpenName(item, translate)" :key="item.key" v-for="item in open">
                        <template #footer>
                            <div>{{ getOpenText(item, translate, formatMonths) }}</div>
                            <f7-progressbar class="margin-top-half ebk-tone-bar--primary" :aria-label="getOpenName(item, translate)"
                                            :progress="getOpenPercent(item)" />
                        </template>
                    </f7-list-item>
                </f7-list>
            </template>

            <template v-if="data.purchases.length">
                <f7-block-title class="achievements__heading">{{ tt('achievements.paidOff') }}</f7-block-title>
                <f7-list strong inset dividers class="achievements__list achievements__paid">
                    <f7-list-item v-if="data.freedPerMonth > 0">
                        <template #inner>
                            <div>
                                <div class="achievements__freed">{{ formatCents(data.freedPerMonth) }}</div>
                                <div class="achievements__small text-color-gray">{{ tt('achievements.freedHint') }}</div>
                            </div>
                        </template>
                    </f7-list-item>
                    <f7-list-item :title="purchase.name" :key="purchase.planId" v-for="purchase in data.purchases">
                        <template #footer>
                            <div class="achievements__amount">
                                {{ formatCents(purchase.lastAmount) }}<small class="text-color-gray">{{ tt('achievements.perMonth') }}</small>
                            </div>
                            <div class="text-color-gray">
                                {{ tt('achievements.paidOffOn', { month: inSentence(formatMonth(monthOf(purchase.finishedUnixTime)), languageTag), count: purchase.count }) }}
                            </div>
                        </template>
                    </f7-list-item>
                </f7-list>
                <f7-block class="margin-vertical-half text-color-gray finance-page-hint">
                    {{ tt('achievements.paidOffTotal', { amount: formatCents(data.paidOffTotal) }) }}
                </f7-block>
            </template>
        </template>

        <f7-sheet class="achievements-sheet" swipe-to-close backdrop close-by-backdrop-click close-on-escape
                  :opened="showDetail" @sheet:closed="showDetail = false">
            <f7-page-content>
                <f7-block class="achievements__detail" v-if="detail">
                    <span class="ebk-tone-badge ebk-tone--primary achievements__badge">
                        <menu-icon :name="ICONS[detail.kind]" />
                    </span>
                    <span class="achievements__kind text-color-primary">{{ tt(`achievements.kind.${detail.kind}`) }}</span>
                    <span class="achievements__detail-title">{{ getDoneName(detail, translate) }}</span>
                    <span class="achievements__small text-color-gray">{{ tt('achievements.earnedIn', { month: inSentence(formatMonth(detail.month), languageTag) }) }}</span>
                    <p>{{ getDoneExplanation(detail, textContext) }}</p>
                    <f7-button large fill sheet-close>{{ tt('Close') }}</f7-button>
                </f7-block>
            </f7-page-content>
        </f7-sheet>
    </f7-page>
</template>

<script setup lang="ts">
import ScreenHelp from '@/components/mobile/ScreenHelp.vue';
import MainTabBar from '@/components/mobile/MainTabBar.vue';
import MenuIcon from '@/components/mobile/MenuIcon.vue';
import FinanceAssistant from '@/components/common/FinanceAssistant.vue';

import { ref, computed } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import { useMobileFinancePage } from './financePageHelpers.ts';

import { useSettingsStore } from '@/stores/setting.ts';
import { useFinanceAchievementsStore } from '@/stores/financeAchievements.ts';

import { DISPLAY_HIDDEN_AMOUNT } from '@/consts/numeral.ts';
import type { MenuIconName } from '@/consts/menu_icon.ts';
import type { AchievementPurchaseResponse, AchievementsResponse } from '@/models/finance_achievement.ts';

import { getPurchaseKey } from '@/lib/announce_rules.ts';
import { parseBigDecimal } from '@/lib/numeral.ts';
import { parseDateTimeFromUnixTime } from '@/lib/datetime.ts';
import {
    type AchievementKind,
    type AchievementTextContext,
    type DoneAchievement,
    type OpenAchievement,
    getDoneAchievements,
    getDoneExplanation,
    getDoneName,
    getMonthUnixTime,
    getOpenAchievements,
    getOpenName,
    getOpenPercent,
    getOpenText,
    hasNoAchievements,
    inSentence,
    lowerFirst,
    upperFirst
} from '@/lib/finance/achievements.ts';

const ICONS: Record<AchievementKind, MenuIconName> = {
    goal: 'flagVariantOutline',
    saving: 'piggyBankOutline',
    inBlack: 'trendingUp',
    withinLimits: 'speedometerMedium',
    billsOnTime: 'calendarCheckOutline',
    reserve: 'shieldCheckOutline'
};

const {
    getCurrentLanguageTag,
    formatAmountToLocalizedNumeralsWithCurrency,
    formatNumberToLocalizedNumerals,
    formatDateTimeToGregorianLikeLongYearMonth,
    formatDateTimeToGregorianLikeLongMonth
} = useI18n();
const { tt, defaultCurrency, handleError } = useMobileFinancePage();

const settingsStore = useSettingsStore();
const achievementsStore = useFinanceAchievementsStore();

const loading = ref<boolean>(true);
const data = ref<AchievementsResponse | null>(null);
const detail = ref<DoneAchievement | null>(null);
const showDetail = ref<boolean>(false);

const done = computed<DoneAchievement[]>(() => data.value ? getDoneAchievements(data.value, monthOf) : []);
const fresh = computed<AchievementPurchaseResponse[]>(() => data.value?.purchases.filter(item => achievementsStore.freshPurchaseIds.includes(item.planId)) ?? []);
const open = computed<OpenAchievement[]>(() => data.value ? getOpenAchievements(data.value) : []);
const empty = computed<boolean>(() => !!data.value && hasNoAchievements(data.value));

const closest = computed<{ name: string, progress: string } | null>(() => {
    const item = open.value[0];
    return item ? { name: getOpenName(item, translate), progress: lowerFirst(getOpenText(item, translate, formatMonths)) } : null;
});

const languageTag = computed<string>(() => getCurrentLanguageTag());

const textContext = computed<AchievementTextContext>(() => ({
    tt: translate,
    languageTag: languageTag.value,
    formatCents,
    formatYearMonth: formatMonth,
    formatMonthName
}));

function translate(key: string, values?: Record<string, unknown>): string {
    return tt(key, values ?? {});
}

function monthOf(unixTime: number): string {
    return parseDateTimeFromUnixTime(unixTime).getGregorianCalendarYearDashMonth();
}

function formatMonth(month: string): string {
    return upperFirst(formatDateTimeToGregorianLikeLongYearMonth(parseDateTimeFromUnixTime(getMonthUnixTime(month))));
}

function formatMonthName(month: string): string {
    return formatDateTimeToGregorianLikeLongMonth(parseDateTimeFromUnixTime(getMonthUnixTime(month)));
}

function formatMonths(months: number): string {
    return formatNumberToLocalizedNumerals(months, 1);
}

// Follows the eye of the home screen.
function formatCents(cents: number): string {
    const amount = settingsStore.appSettings.showAmountInHomePage ? parseBigDecimal(cents) : DISPLAY_HIDDEN_AMOUNT;
    return formatAmountToLocalizedNumeralsWithCurrency(amount, defaultCurrency.value);
}

function openDetail(item: DoneAchievement): void {
    detail.value = item;
    showDetail.value = true;
}

// The purchases highlighted here were told to the person, so they are not new the next time. On the
// computer the loose assistant does this; on the phone it says nothing about achievements.
function markShownAsSeen(result: AchievementsResponse): void {
    const keys = result.purchases.map(getPurchaseKey).filter(key => result.unseen.includes(key));

    if (keys.length) {
        achievementsStore.claim(keys);
    }
}

function reload(done?: () => void): void {
    loading.value = true;

    achievementsStore.loadAchievements().then(result => {
        data.value = result;

        if (result) {
            markShownAsSeen(result);
        }
    }).catch(error => {
        handleError(error, 'achievements.loadFailed');
    }).finally(() => {
        loading.value = false;
        done?.();
    });
}

reload();
</script>

<style>
.achievements-page .achievements__empty {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 8px;
    padding-block: 24px;
    text-align: center;
}

.achievements__empty-title,
.achievements__fresh-name,
.achievements__detail-title {
    font-family: var(--ebk-heading-font);
    font-weight: 700;
    overflow-wrap: anywhere;
}

.achievements__empty-title,
.achievements__detail-title {
    font-size: 20px;
    text-wrap: balance;
}

.achievements-page .achievements__fresh {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: 4px;
    border: 2px solid var(--f7-theme-color);
    border-radius: 24px;
}

/* the dark theme draws its own thin border on inset blocks */
:root.dark .achievements-page .page-content .block-strong.achievements__fresh {
    border: 2px solid var(--f7-theme-color);
}

.achievements__pill {
    padding: 1px 10px;
    border-radius: 999px;
    background: var(--ebk-lime);
    color: var(--ebk-on-lime);
    font-size: 11px;
    font-weight: 700;
}

.dark .achievements__pill {
    background: var(--ebk-dark-action);
    color: var(--ebk-dark-on-action);
}

.achievements__small {
    font-size: 13px;
    line-height: 1.4;
}

.achievements-page .achievements__list {
    margin-block: 8px;
}

.achievements-page .achievements__heading {
    margin-block: 16px 0;
}

.achievements__list .item-title {
    white-space: normal;
    font-weight: 600;
}

.achievements__list .item-footer {
    line-height: 1.4;
}

.achievements__badge.ebk-tone-badge {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 40px;
    height: 40px;
    border-radius: 50%;
}

.achievements__badge .menu-icon {
    width: 22px;
    height: 22px;
}

.achievements__kind {
    font-size: 12px;
    font-weight: 700;
}

.achievements__freed {
    display: inline-block;
    margin-block-end: 4px;
    padding: 0 14px;
    border-radius: 999px;
    background: var(--ebk-lime);
    color: var(--ebk-on-lime);
    font-family: var(--ebk-heading-font);
    font-size: 26px;
    font-weight: 700;
}

.dark .achievements__freed {
    padding: 0;
    background: none;
    color: var(--ebk-dark-amount);
}

.achievements__amount {
    color: var(--f7-text-color);
    font-size: 15px;
    font-weight: 700;
}

.achievements-sheet {
    height: auto;
    max-height: 80vh;
}

.achievements__detail {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: 6px;
}

.achievements__detail .button {
    align-self: stretch;
}
</style>
