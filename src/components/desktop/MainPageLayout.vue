<template>
    <div class="layout-wrapper layout-nav-type-vertical"
         :class="{ 'layout-overlay-nav': lgAndDown }">
        <v-app-bar class="app-top-bar" color="surface" flat :height="64">
            <div class="app-top-bar-content d-flex w-100 h-100 align-center">
                <v-btn class="ms-n2 me-1" color="default" variant="text" density="comfortable"
                       :aria-label="mainMenuToggleTitle" :aria-expanded="mdAndUp ? !mainMenuRail : mainMenuOpened"
                       :icon="true" @click="toggleMainMenu">
                    <v-icon :icon="mdAndUp && !mainMenuRail ? mdiMenuOpen : mdiMenu" size="24" />
                    <v-tooltip activator="parent">{{ mainMenuToggleTitle }}</v-tooltip>
                </v-btn>
                <router-link to="/" class="app-logo d-flex align-center gap-x-3 me-3">
                    <div class="d-flex">
                        <img alt="logo" class="main-logo" :src="APPLICATION_LOGO_PATH" />
                    </div>
                    <h1 class="app-title d-none d-sm-inline-flex">{{ tt('global.app.title') }}</h1>
                </router-link>
                <v-btn class="ms-1" color="default" variant="text" density="comfortable"
                       :aria-label="tt('Page menu')" :icon="true"
                       @click="showVerticalOverlayMenu = true" v-if="!noNavbar && mdAndDown">
                    <v-icon :icon="mdiTune" size="22" />
                    <v-tooltip activator="parent">{{ tt('Page menu') }}</v-tooltip>
                </v-btn>
                <div class="app-top-toolbar d-inline-flex ms-2">
                    <slot name="top-toolbar" />
                </div>
                <v-spacer />
                <router-link class="d-inline-flex align-center" to="/transaction/list?pageType=0&dateType=7"
                             v-if="showAddTransactionButtonInDesktopNavbar">
                    <v-btn class="add-transaction-button ms-2" color="primary" density="comfortable" variant="flat"
                           :aria-label="tt('Add Transaction')" :icon="true"
                           @click="showAddDialogInTransactionListPage">
                        <v-icon :icon="mdiPlus" size="22" />
                        <v-tooltip activator="parent">{{ tt('Add Transaction') }}</v-tooltip>
                    </v-btn>
                </router-link>
                <v-btn class="ms-2" color="primary" variant="text" density="comfortable"
                       :aria-label="showAmountInHomePage ? tt('Hide Values') : tt('Show Values')"
                       :aria-pressed="!showAmountInHomePage" :icon="true"
                       @click="showAmountInHomePage = !showAmountInHomePage">
                    <v-icon :icon="showAmountInHomePage ? mdiEyeOutline : mdiEyeOffOutline" size="24" />
                    <v-tooltip activator="parent">{{ showAmountInHomePage ? tt('Hide Values') : tt('Show Values') }}</v-tooltip>
                </v-btn>
                <v-btn class="ms-2" color="primary" variant="text" density="comfortable"
                       :aria-label="tt('Use on Mobile Device')" :icon="true"
                       @click="showMobileQrCode = true">
                    <v-icon :icon="mdiCellphone" size="24" />
                    <v-tooltip activator="parent">{{ tt('Use on Mobile Device') }}</v-tooltip>
                </v-btn>
                <v-btn class="ms-2" color="primary" variant="text" density="comfortable"
                       :aria-label="tt('Theme')" :icon="true"
                       @click="(currentTheme === 'light' ? currentTheme = 'dark' : (currentTheme === 'dark' ? currentTheme = 'auto' : currentTheme = 'light'))">
                    <v-icon :icon="(currentTheme === 'light' ? mdiWeatherSunny : (currentTheme === 'dark' ? mdiWeatherNight : mdiThemeLightDark))" size="24" />
                </v-btn>
                <v-avatar class="cursor-pointer ms-3" variant="tonal" :aria-label="tt('Settings')"
                          :color="currentUserAvatar ? 'rgba(0,0,0,0)' : 'primary'">
                    <v-icon :color="currentUserAvatar ? 'primary' : undefined" :icon="mdiAccount"/>
                    <span class="user-avatar-image" :style="currentUserAvatarStyle" v-if="currentUserAvatar"></span>
                    <v-menu activator="parent" width="230" location="bottom end" offset="14px">
                        <v-list>
                            <v-list-item>
                                <template #prepend>
                                    <v-list-item-action>
                                        <v-avatar variant="tonal"
                                                  :color="currentUserAvatar ? 'rgba(0,0,0,0)' : 'primary'">
                                            <v-img :src="currentUserAvatar" v-if="currentUserAvatar">
                                                <template #placeholder>
                                                    <div class="d-flex align-center justify-center bg-light-primary">
                                                        <v-icon color="primary" :icon="mdiAccount"/>
                                                    </div>
                                                </template>
                                            </v-img>
                                            <v-icon :icon="mdiAccount" v-else-if="!currentUserAvatar"/>
                                        </v-avatar>
                                    </v-list-item-action>
                                </template>
                                <v-list-item-title class="ms-1">
                                    {{ currentNickName }}
                                </v-list-item-title>
                            </v-list-item>
                            <v-divider class="my-1"/>
                            <v-list-item :prepend-icon="mdiCogOutline"
                                         :title="tt('Settings')"
                                         to="/settings/preferences"></v-list-item>
                            <v-list-item :prepend-icon="mdiInformationOutline"
                                         :title="tt('About')"
                                         @click="showAboutDialog = true"></v-list-item>
                            <v-divider class="my-1"/>
                            <v-list-item :prepend-icon="mdiLockOutline"
                                         :title="tt('Lock Application')"
                                         v-if="isEnableApplicationLock"
                                         @click="lock"></v-list-item>
                            <v-list-item :disabled="logouting"
                                         :prepend-icon="mdiLogout"
                                         :title="tt('Log Out')"
                                         @click="logout"></v-list-item>
                        </v-list>
                    </v-menu>
                </v-avatar>
            </div>
        </v-app-bar>

        <v-navigation-drawer class="app-main-menu" :aria-label="tt('Main menu')"
                             :width="248" :rail-width="72"
                             :rail="mdAndUp && mainMenuRail"
                             :permanent="mdAndUp" :temporary="!mdAndUp" :mobile="!mdAndUp"
                             v-model="mainMenuOpened">
            <v-list class="app-main-menu-list" nav color="primary" density="comfortable">
                <template :key="group.key" v-for="(group, groupIndex) in mainMenuGroups">
                    <v-divider class="my-2 mx-2" v-if="groupIndex > 0 && isMainMenuRail" />
                    <v-list-subheader class="app-main-menu-subheader" v-if="group.title && !isMainMenuRail">
                        {{ tt(group.title) }}
                    </v-list-subheader>
                    <v-list-item class="app-main-menu-item" rounded="lg"
                                 :key="item.key" :to="item.to" :active="item.active"
                                 :aria-current="item.active ? 'page' : undefined"
                                 :title="tt(item.title)"
                                 @click="closeTemporaryMainMenu"
                                 v-for="item in group.items">
                        <template #prepend>
                            <v-icon :icon="item.active ? item.activeIcon : item.icon" size="22" />
                        </template>
                        <v-tooltip activator="parent" location="end" :disabled="!isMainMenuRail">{{ tt(item.title) }}</v-tooltip>
                    </v-list-item>
                </template>
            </v-list>
            <template #append>
                <v-list class="app-main-menu-list" nav color="primary" density="comfortable">
                    <v-list-item class="app-main-menu-item" rounded="lg" to="/settings/preferences"
                                 :active="isSettingsActive"
                                 :aria-current="isSettingsActive ? 'page' : undefined"
                                 :title="tt('Settings')"
                                 @click="closeTemporaryMainMenu">
                        <template #prepend>
                            <v-icon :icon="isSettingsActive ? mdiCog : mdiCogOutline" size="22" />
                        </template>
                        <v-tooltip activator="parent" location="end" :disabled="!isMainMenuRail">{{ tt('Settings') }}</v-tooltip>
                    </v-list-item>
                </v-list>
            </template>
        </v-navigation-drawer>

        <v-main class="app-main">
            <div class="layout-vertical-nav" :class="{'visible': showVerticalOverlayMenu, 'overlay-nav': lgAndDown}"
                 v-if="!noNavbar">
                <ul class="nav-items" :class="navItemsClass">
                    <slot name="nav-items" />
                </ul>
            </div>

            <div :class="{ 'layout-content-wrapper': !noNavbar }">
                <div class="layout-page-content">
                    <div class="page-content-container">
                        <slot name="content" />
                    </div>
                </div>
            </div>
        </v-main>

        <div class="layout-overlay" :class="{ 'visible': showVerticalOverlayMenu }" @click="showVerticalOverlayMenu = false"></div>

        <v-overlay class="justify-center align-center" :persistent="true" v-model="showLoading">
            <v-progress-circular indeterminate></v-progress-circular>
        </v-overlay>

        <switch-to-mobile-dialog v-model:show="showMobileQrCode" />
        <about-dialog v-model:show="showAboutDialog" />
    </div>
</template>

<script setup lang="ts">
import AboutDialog from '@/views/desktop/common/dialogs/AboutDialog.vue';

import { ref, computed, watch } from 'vue';

import { useDisplay, useTheme } from 'vuetify';
import { useRoute, useRouter } from 'vue-router';

import { useI18n } from '@/locales/helpers.ts';

import { useRootStore } from '@/stores/index.ts';
import { useSettingsStore } from '@/stores/setting.ts';
import { useUserStore } from '@/stores/user.ts';
import { useDesktopPageStore } from '@/stores/desktopPage.ts';

import { APPLICATION_LOGO_PATH } from '@/consts/asset.ts';
import { ThemeType } from '@/core/theme.ts';

import { getSystemTheme, setExpenseAndIncomeAmountColor } from '@/lib/ui/common.ts';

import {
    mdiMenu,
    mdiMenuOpen,
    mdiTune,
    mdiEyeOutline,
    mdiEyeOffOutline,
    mdiHomeVariant,
    mdiHomeVariantOutline,
    mdiSwapHorizontal,
    mdiSwapHorizontalBold,
    mdiCards,
    mdiCardsOutline,
    mdiWallet,
    mdiWalletOutline,
    mdiCalendarCheck,
    mdiCalendarCheckOutline,
    mdiPiggyBank,
    mdiSafeSquare,
    mdiSafeSquareOutline,
    mdiBagSuitcaseOutline,
    mdiBagSuitcase,
    mdiPiggyBankOutline,
    mdiReceiptText,
    mdiReceiptTextOutline,
    mdiSpeedometer,
    mdiAutorenew,
    mdiCashClock,
    mdiHandCoin,
    mdiScaleBalance,
    mdiChartTimelineVariant,
    mdiSpeedometerMedium,
    mdiChartPie,
    mdiChartPieOutline,
    mdiChartBox,
    mdiChartBoxOutline,
    mdiCompass,
    mdiCompassOutline,
    mdiPlus,
    mdiCellphone,
    mdiThemeLightDark,
    mdiWeatherSunny,
    mdiWeatherNight,
    mdiAccount,
    mdiCog,
    mdiCogOutline,
    mdiInformationOutline,
    mdiLockOutline,
    mdiLogout
} from '@mdi/js';

interface MainMenuItem {
    key: string;
    title: string;
    to: string;
    icon: string;
    activeIcon: string;
    active: boolean;
}

interface MainMenuGroup {
    key: string;
    title?: string;
    items: MainMenuItem[];
}

const MAIN_MENU_RAIL_STORAGE_KEY = 'financeapp_desktop_main_menu_rail';

const SETTINGS_PAGE_PATHS: string[] = [
    '/category/list',
    '/tag/list',
    '/template/list',
    '/schedule/list',
    '/custom_icon/list',
    '/presets/import/list',
    '/exchange_rate'
];

function loadMainMenuRail(): boolean {
    try {
        return window.localStorage.getItem(MAIN_MENU_RAIL_STORAGE_KEY) === 'true';
    } catch {
        return false;
    }
}

function saveMainMenuRail(value: boolean): void {
    try {
        window.localStorage.setItem(MAIN_MENU_RAIL_STORAGE_KEY, value ? 'true' : 'false');
    } catch {
        // ignore storage errors (private mode or quota), the choice just won't persist
    }
}

defineProps<{
    navItemsClass?: string;
    noNavbar?: boolean;
}>();

const { mdAndUp, mdAndDown, lgAndDown } = useDisplay();
const theme = useTheme();
const route = useRoute();
const router = useRouter();

const { tt, initLocale } = useI18n();

const rootStore = useRootStore();
const settingsStore = useSettingsStore();
const userStore = useUserStore();
const desktopPageStore = useDesktopPageStore();

const logouting = ref<boolean>(false);
const showVerticalOverlayMenu = ref<boolean>(false);
const mainMenuRail = ref<boolean>(loadMainMenuRail());
const mainMenuOpened = ref<boolean>(mdAndUp.value);
const showLoading = ref<boolean>(false);
const showMobileQrCode = ref<boolean>(false);
const showAboutDialog = ref<boolean>(false);

const currentNickName = computed<string>(() => userStore.currentUserNickname || tt('User'));
const currentUserAvatar = computed<string | null>(() => userStore.currentUserAvatar);
const currentUserAvatarStyle = computed<Record<string, string> | undefined>(() => currentUserAvatar.value ? {
    backgroundImage: `url("${currentUserAvatar.value}")`
} : undefined);

const showAmountInHomePage = computed<boolean>({
    get: () => settingsStore.appSettings.showAmountInHomePage,
    set: (value) => settingsStore.setShowAmountInHomePage(value)
});

const currentTheme = computed<string>({
    get: () => {
        return settingsStore.appSettings.theme;
    },
    set: (value: string) => {
        if (value !== settingsStore.appSettings.theme) {
            settingsStore.setTheme(value);

            if (value === ThemeType.Light || value === ThemeType.Dark) {
                theme.change(value);
            } else {
                theme.change(getSystemTheme());
            }
        }
    }
});

const showAddTransactionButtonInDesktopNavbar = computed<boolean>(() => settingsStore.appSettings.showAddTransactionButtonInDesktopNavbar);
const isEnableApplicationLock = computed<boolean>(() => settingsStore.appSettings.applicationLock);

const isMainMenuRail = computed<boolean>(() => mdAndUp.value && mainMenuRail.value);
const mainMenuToggleTitle = computed<string>(() => {
    if (!mdAndUp.value) {
        return tt('Open Menu');
    }

    return mainMenuRail.value ? tt('Expand menu') : tt('Collapse menu');
});

const isSettingsActive = computed<boolean>(() => route.path.startsWith('/settings/') || SETTINGS_PAGE_PATHS.includes(route.path));

const mainMenuGroups = computed<MainMenuGroup[]>(() => [
    {
        key: 'main',
        items: [
            buildMainMenuItem('home', 'Home', '/', mdiHomeVariantOutline, mdiHomeVariant, route.path === '/'),
            buildMainMenuItem('transactions', 'Transactions', '/transaction/list?pageType=0&dateType=7', mdiSwapHorizontal, mdiSwapHorizontalBold, route.path === '/transaction/list'),
            buildMainMenuItem('review', 'Review', '/finance/review', mdiCardsOutline, mdiCards, route.path === '/finance/review'),
            buildMainMenuItem('accounts', 'Accounts', '/account/list', mdiWalletOutline, mdiWallet, route.path === '/account/list')
        ]
    },
    {
        key: 'planning',
        title: 'Planning',
        items: [
            buildMainMenuItem('installments', 'Installments', '/finance/installments', mdiCalendarCheckOutline, mdiCalendarCheck, route.path === '/finance/installments'),
            buildMainMenuItem('bills', 'Bills and statements', '/finance/bills', mdiReceiptTextOutline, mdiReceiptText, route.path === '/finance/bills'),
            buildMainMenuItem('subscriptions', 'Subscriptions', '/finance/subscriptions', mdiAutorenew, mdiAutorenew, route.path === '/finance/subscriptions'),
            buildMainMenuItem('thirdparty', 'To receive back', '/finance/third-party', mdiHandCoin, mdiHandCoin, route.path === '/finance/third-party'),
            buildMainMenuItem('limits', 'Limits', '/finance/limits', mdiSpeedometerMedium, mdiSpeedometer, route.path === '/finance/limits'),
            buildMainMenuItem('trips', 'Trips', '/finance/trips', mdiBagSuitcaseOutline, mdiBagSuitcase, route.path === '/finance/trips'),
            buildMainMenuItem('goals', 'Goals', '/finance/goals', mdiPiggyBankOutline, mdiPiggyBank, route.path === '/finance/goals'),
            buildMainMenuItem('savings', 'Savings boxes', '/finance/savings', mdiSafeSquareOutline, mdiSafeSquare, route.path === '/finance/savings')
        ]
    },
    {
        key: 'analysis',
        title: 'Analysis',
        items: [
            buildMainMenuItem('projection', 'Projection', '/finance/projection', mdiChartTimelineVariant, mdiChartTimelineVariant, route.path === '/finance/projection'),
            buildMainMenuItem('networth', 'Net worth', '/finance/net-worth', mdiScaleBalance, mdiScaleBalance, route.path === '/finance/net-worth'),
            buildMainMenuItem('cashbasis', 'Cash and accrual', '/finance/cash-basis', mdiCashClock, mdiCashClock, route.path === '/finance/cash-basis'),
            buildMainMenuItem('reports', 'Reports', '/finance/reports', mdiChartBoxOutline, mdiChartBox, route.path === '/finance/reports'),
            buildMainMenuItem('statistics', 'Statistics', '/statistics/transaction', mdiChartPieOutline, mdiChartPie, route.path.startsWith('/statistics/')),
            buildMainMenuItem('explorer', 'Explorer', '/insights/explorer', mdiCompassOutline, mdiCompass, route.path.startsWith('/insights/'))
        ]
    }
]);

function buildMainMenuItem(key: string, title: string, to: string, icon: string, activeIcon: string, active: boolean): MainMenuItem {
    return { key, title, to, icon, activeIcon, active };
}

function toggleMainMenu(): void {
    if (mdAndUp.value) {
        mainMenuRail.value = !mainMenuRail.value;
    } else {
        mainMenuOpened.value = !mainMenuOpened.value;
    }
}

function closeTemporaryMainMenu(): void {
    if (!mdAndUp.value) {
        mainMenuOpened.value = false;
    }
}

watch(mainMenuRail, value => saveMainMenuRail(value));
watch(() => route.fullPath, () => closeTemporaryMainMenu());

function lock(): void {
    rootStore.lock();
    router.replace('/unlock');
}

function logout(): void {
    logouting.value = true;
    showLoading.value = true;

    rootStore.logout().then(() => {
        settingsStore.clearAppSettings();

        initLocale(userStore.currentUserLanguage, settingsStore.appSettings.timeZone).then(localeDefaultSettings => {
            settingsStore.updateLocalizedDefaultSettings(localeDefaultSettings);
        }).finally(() => {
            logouting.value = false;
            showLoading.value = false;

            setExpenseAndIncomeAmountColor(userStore.currentUserExpenseAmountColor, userStore.currentUserIncomeAmountColor);
            router.replace('/login');
        });
    }).catch(error => {
        logouting.value = false;
        showLoading.value = false;

        if (!error.processed) {
            desktopPageStore.addErrorToast(error);
        }
    });
}

function showAddDialogInTransactionListPage(): void {
    desktopPageStore.setShowAddTransactionDialogInTransactionList();
}
</script>

<style>
.top-navigation-button.v-btn {
    width: 40px;
    min-width: 40px;
    border-radius: 10px;
}

.top-navigation-button.v-btn:not(.v-btn--active) {
    color: rgba(var(--v-theme-on-surface), var(--v-medium-emphasis-opacity)) !important;
}

.add-transaction-button.v-btn {
    --v-btn-height: 32px;
    width: 38px;
    min-width: 38px;
    border-radius: 10px;
}

.app-top-bar.v-app-bar {
    border-block-end: 1px solid rgba(var(--ebk-border), 0.08);
    background:
        linear-gradient(90deg, rgba(var(--v-theme-primary), 0.025), transparent 42%),
        rgba(var(--ebk-surface), 0.9) !important;
    backdrop-filter: blur(16px) saturate(145%);
}

.app-top-bar-content {
    min-width: 0;
    padding-inline: var(--ebk-space-5);
}

.app-main-menu.v-navigation-drawer {
    border-inline-end: 1px solid rgba(var(--ebk-border), 0.09);
    background: rgba(var(--ebk-surface), 0.97);
}

.app-main-menu-list.v-list {
    padding: var(--ebk-space-2);
}

.app-main-menu-subheader.v-list-subheader {
    min-height: 2rem;
    padding-inline: var(--ebk-space-3) !important;
    margin-block-start: 0.5rem;
    color: rgba(var(--v-theme-on-surface), var(--v-medium-emphasis-opacity));
    font-size: 0.6875rem;
    font-weight: 600;
    letter-spacing: 0.08em;
}

.app-main-menu-item.v-list-item {
    min-height: 40px;
    height: 40px;
    margin-block-end: 0.125rem;
    border-radius: 999px !important;
}

.app-main-menu-item.v-list-item .v-list-item-title {
    font-size: 0.9375rem;
    font-weight: 500;
}

.app-main-menu-item.v-list-item--active {
    background: rgba(var(--v-theme-primary), 0.12);
    color: rgb(var(--v-theme-primary)) !important;
}

.app-main-menu-item.v-list-item--active .v-list-item__overlay {
    opacity: 0;
}

.app-main-menu-item.v-list-item--active .v-icon,
.app-main-menu-item.v-list-item--active .v-list-item-title {
    color: rgb(var(--v-theme-primary));
}

.app-main-menu-item.v-list-item--active .v-list-item-title {
    font-weight: 700;
}

.v-navigation-drawer--rail .app-main-menu-item.v-list-item {
    justify-content: center;
    padding-inline: 0 !important;
}

.v-navigation-drawer--rail .app-main-menu-item.v-list-item .v-list-item__content,
.v-navigation-drawer--rail .app-main-menu-item.v-list-item .v-list-item__spacer {
    display: none;
}

.v-navigation-drawer--rail .app-main-menu-item.v-list-item .v-list-item__prepend {
    margin: 0;
}

.app-main-menu-item.v-list-item:not(.v-list-item--active) {
    color: rgba(var(--v-theme-on-surface), 0.78);
}

.user-avatar-image {
    position: absolute;
    z-index: 1;
    background-position: center;
    background-repeat: no-repeat;
    background-size: cover;
    inset: 0;
    pointer-events: none;
}
</style>
