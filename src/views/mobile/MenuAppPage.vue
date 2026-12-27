<template>
    <!-- Menu > Application -->
    <f7-page>
        <f7-navbar>
            <f7-nav-left :back-link="tt('Back')"></f7-nav-left>
            <f7-nav-title :title="tt('Application')"></f7-nav-title>
            <f7-nav-right>
                <explain-tip :title="tt('Application')" :text="tt('explain.screen.menuApp')" />
            </f7-nav-right>
        </f7-navbar>

        <template #fixed>
            <main-tab-bar active="menu" />
        </template>

        <f7-list strong inset dividers class="menu-list margin-top">
            <f7-list-item
                link="#"
                :title="tt('Theme')"
                :footer="findNameByValue(allThemes, currentTheme) ?? ''"
                @click="showThemePopup = true"
            >
                <template #media><menu-badge icon="themeLightDark" /></template>
            </f7-list-item>

            <f7-list-item :title="tt('Text Size')" link="/settings/textsize">
                <template #media><menu-badge icon="formatSize" /></template>
            </f7-list-item>
            <f7-list-item link="#" :title="tt('Timezone')" :footer="currentTimezoneName" @click="showTimezonePopup = true">
                <template #media><menu-badge icon="earth" /></template>
            </f7-list-item>

            <f7-list-item :title="tt('Application Lock')" :footer="isEnableApplicationLock ? tt('Enabled') : tt('Disabled')" link="/app_lock">
                <template #media><menu-badge icon="lockOutline" /></template>
            </f7-list-item>
            <f7-list-item :title="tt('Exchange Rates Data')" :footer="exchangeRatesLastUpdateDate" link="/exchange_rates">
                <template #media><menu-badge icon="currencyUsd" /></template>
            </f7-list-item>
            <f7-list-item :title="tt('Preferences')" link="/settings/preferences">
                <template #media><menu-badge icon="tuneVariant" /></template>
            </f7-list-item>
            <f7-list-item :title="tt('Statistics Settings')" link="/statistic/settings">
                <template #media><menu-badge icon="chartPie" /></template>
            </f7-list-item>
            <f7-list-item :title="tt('Settings Sync')" link="/settings/sync">
                <template #media><menu-badge icon="sync" /></template>
            </f7-list-item>
            <f7-list-item :title="tt('Enable Swipe Back')">
                <template #media><menu-badge icon="gestureSwipeRight" /></template>
                <template #after>
                    <f7-toggle :checked="isEnableSwipeBack" @toggle:change="isEnableSwipeBack = $event"></f7-toggle>
                </template>
            </f7-list-item>
            <f7-list-item :title="tt('Enable Animation')">
                <template #media><menu-badge icon="animation" /></template>
                <template #after>
                    <f7-toggle :checked="isEnableAnimate" @toggle:change="isEnableAnimate = $event"></f7-toggle>
                </template>
            </f7-list-item>
            <f7-list-item :title="tt('Browser Cache Management')" link="/settings/browser_caches">
                <template #media><menu-badge icon="cached" /></template>
            </f7-list-item>
            <f7-list-item link="#" no-chevron :title="tt('Switch to Desktop Version')" @click="switchToDesktopVersion">
                <template #media><menu-badge icon="monitor" /></template>
            </f7-list-item>
            <f7-list-item :title="tt('About')" :footer="version" link="/about">
                <template #media><menu-badge icon="informationOutline" /></template>
            </f7-list-item>
        </f7-list>

        <!-- outside the list, so its rows do not take the look of the Menu -->
        <list-item-selection-popup value-type="item"
                                   key-field="value" value-field="value"
                                   title-field="name"
                                   :title="tt('Theme')"
                                   :enable-filter="true"
                                   :filter-placeholder="tt('Theme')"
                                   :filter-no-items-text="tt('No results')"
                                   :items="allThemes"
                                   v-model:show="showThemePopup"
                                   v-model="currentTheme">
        </list-item-selection-popup>
        <list-item-selection-popup value-type="item"
                                   key-field="name" value-field="name"
                                   title-field="displayNameWithUtcOffset"
                                   :title="tt('Timezone')"
                                   :enable-filter="true"
                                   :filter-placeholder="tt('Timezone')"
                                   :filter-no-items-text="tt('No results')"
                                   :items="allTimezones"
                                   v-model:show="showTimezonePopup"
                                   v-model="timeZone">
        </list-item-selection-popup>
    </f7-page>
</template>

<script setup lang="ts">
import MainTabBar from '@/components/mobile/MainTabBar.vue';
import ExplainTip from '@/components/mobile/ExplainTip.vue';
import MenuBadge from '@/components/mobile/MenuBadge.vue';

import { ref, computed } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import { useI18nUIComponents } from '@/lib/ui/mobile.ts';
import { useAppSettingPageBase } from '@/views/base/settings/AppSettingsPageBase.ts';

import { useSettingsStore } from '@/stores/setting.ts';
import { useExchangeRatesStore } from '@/stores/exchangeRates.ts';

import { findNameByValue } from '@/lib/common.ts';
import { parseDateTimeFromUnixTime } from '@/lib/datetime.ts';
import { getClientDisplayVersion, getDesktopVersionPath } from '@/lib/version.ts';

const { tt, formatDateTimeToLongDate } = useI18n();
const { showConfirm } = useI18nUIComponents();
const { allThemes, allTimezones, timeZone } = useAppSettingPageBase();

const settingsStore = useSettingsStore();
const exchangeRatesStore = useExchangeRatesStore();

const version = `${getClientDisplayVersion()}`;

const showThemePopup = ref<boolean>(false);
const showTimezonePopup = ref<boolean>(false);

const currentTheme = computed<string>({
    get: () => settingsStore.appSettings.theme,
    set: value => {
        if (value !== settingsStore.appSettings.theme) {
            // MobileApp applies it right away
            settingsStore.setTheme(value);
        }
    }
});

const currentTimezoneName = computed<string>(() => {
    for (const item of allTimezones.value) {
        if (item.name === timeZone.value) {
            return item.displayNameWithUtcOffset;
        }
    }

    return '';
});

const isEnableSwipeBack = computed<boolean>({
    get: () => settingsStore.appSettings.swipeBack,
    set: value => {
        if (value !== settingsStore.appSettings.swipeBack) {
            settingsStore.setEnableSwipeBack(value);
            location.reload();
        }
    }
});

const isEnableAnimate = computed<boolean>({
    get: () => settingsStore.appSettings.animate,
    set: value => {
        if (value !== settingsStore.appSettings.animate) {
            settingsStore.setEnableAnimate(value);
            location.reload();
        }
    }
});

const isEnableApplicationLock = computed<boolean>(() => settingsStore.appSettings.applicationLock);

const exchangeRatesLastUpdateDate = computed<string>(() => {
    if (!exchangeRatesStore.exchangeRatesLastUpdateTime) {
        return '';
    }

    const exchangeRatesLastUpdateTime = parseDateTimeFromUnixTime(exchangeRatesStore.exchangeRatesLastUpdateTime);
    return formatDateTimeToLongDate(exchangeRatesLastUpdateTime);
});

function switchToDesktopVersion(): void {
    showConfirm('Are you sure you want to switch to desktop version?', () => {
        window.location.replace(getDesktopVersionPath());
    });
}
</script>
