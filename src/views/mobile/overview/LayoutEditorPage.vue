<template>
    <!-- arranging blocks is not a place for the entrance of lib/ui/mobile_motion.ts -->
    <f7-page data-ebk-entered>
        <f7-navbar class="layout-editor-navbar">
            <f7-nav-left>
                <f7-link :text="tt('Cancel')" @click="cancel"></f7-link>
            </f7-nav-left>
            <f7-nav-title :title="tt('Customize')"></f7-nav-title>
            <f7-nav-right>
                <screen-help path="/settings/overview_layout" />
                <f7-link :class="{ disabled: !isModified }" :text="tt('Save')" @click="save"></f7-link>
            </f7-nav-right>
        </f7-navbar>

        <div class="layout-editor-head">
            <span>{{ tt('On your dashboard') }}</span>
            <f7-link :text="tt('Restore default')" @click="resetLayout"></f7-link>
        </div>

        <f7-list strong inset dividers sortable sortable-enabled class="layout-editor-list sortable-opposite no-margin"
                 :sortable-move-elements="false" @sortable:sort="onSort" v-if="draftLayout.widgets.length">
            <f7-list-item :key="widget.id" v-for="widget in draftLayout.widgets"
                          :title="tt(getMobileWidgetName(widget.type))" :footer="tt(OVERVIEW_WIDGET_DESCRIPTION_KEYS[widget.type])"
                          @click="configureWidget(widget)">
                <template #media>
                    <span class="layout-editor-icon"><f7-icon :f7="getIcon(widget.type)"></f7-icon></span>
                </template>
                <template #after>
                    <f7-link class="layout-editor-button" icon-f7="xmark" :aria-label="`${tt('Remove')} ${tt(getMobileWidgetName(widget.type))}`"
                             @click.stop="removeWidget(widget.id)"></f7-link>
                </template>
            </f7-list-item>
        </f7-list>
        <f7-block class="text-color-gray" v-else>{{ tt('No widgets') }}</f7-block>

        <template v-if="availableDefinitions.length">
            <div class="layout-editor-head">
                <span>{{ tt('Blocks to add') }}</span>
            </div>
            <f7-list strong inset dividers class="layout-editor-list no-margin">
                <f7-list-item :key="definition.type" v-for="definition in availableDefinitions"
                              :title="tt(definition.name)" :footer="tt(OVERVIEW_WIDGET_DESCRIPTION_KEYS[definition.type])">
                    <template #media>
                        <span class="layout-editor-icon"><f7-icon :f7="getIcon(definition.type)"></f7-icon></span>
                    </template>
                    <template #after>
                        <f7-link class="layout-editor-button" icon-f7="plus_circle_fill"
                                 :aria-label="`${tt('Add')} ${tt(definition.name)}`" @click="addWidget(definition.type)"></f7-link>
                    </template>
                </f7-list-item>
            </f7-list>
        </template>

        <f7-block class="layout-editor-transfer">
            <f7-link :text="tt('Import Layout')" @click="openImportSheet"></f7-link>
            <f7-link :text="tt('Export Layout')" @click="showExportSheet = true"></f7-link>
        </f7-block>

        <f7-sheet swipe-to-close swipe-handler=".swipe-handler" style="height:auto"
                  :opened="showImportSheet" @sheet:closed="showImportSheet = false">
            <div class="swipe-handler"></div>
            <f7-page-content class="margin-top no-padding-top">
                <div class="display-flex padding justify-content-space-between align-items-center">
                    <div class="ebk-sheet-title"><b>{{ tt('Import Layout') }}</b></div>
                </div>
                <div class="padding-horizontal padding-bottom">
                    <f7-list strong inset dividers class="no-margin margin-bottom">
                        <f7-list-input
                            type="textarea"
                            class="import-chart-color-scheme-textarea code-textarea"
                            autocomplete="off"
                            :placeholder="layoutJsonPlaceholder"
                            :value="importText"
                            @input="importText = $event.target.value"
                        ></f7-list-input>
                    </f7-list>
                    <f7-button large fill
                               :class="{ 'disabled': !importText }"
                               :text="tt('Import')"
                               @click="importLayout">
                    </f7-button>
                    <div class="margin-top text-align-center">
                        <f7-link @click="showImportSheet = false" :text="tt('Cancel')"></f7-link>
                    </div>
                </div>
            </f7-page-content>
        </f7-sheet>

        <information-sheet class="code-information-sheet"
                           :title="tt('Export Layout')"
                           :information="exportText"
                           :row-count="15"
                           :enable-copy="true"
                           v-model:show="showExportSheet"
                           @info:copied="onLayoutCopied"/>

        <widget-settings-popup :model-value="selectedWidget"
                               v-model:show="showConfigureWidgetPopup"
                               @update:model-value="updateWidgetSettings" />
    </f7-page>
</template>

<script setup lang="ts">
import ScreenHelp from '@/components/mobile/ScreenHelp.vue';
import WidgetSettingsPopup from './WidgetSettingsPopup.vue';

import { ref, computed } from 'vue';
import type { Router } from 'framework7/types';

import { useI18n } from '@/locales/helpers.ts';

import { useSettingsStore } from '@/stores/setting.ts';

import { type PartialRecord, itemAndIndex } from '@/core/base.ts';
import {
    OverviewWidgetType,
    type MobileOverviewLayout,
    type MobileOverviewWidgetDefinition,
    type MobileOverviewWidgetLayout
} from '@/core/overview_layout.ts';
import { MOBILE_OVERVIEW_WIDGET_DEFINITIONS, DEFAULT_MOBILE_OVERVIEW_LAYOUT } from '@/consts/overview_layout.ts';

import {
    isDefaultMobileOverviewLayout,
    cloneMobileOverviewLayout,
    parseMobileOverviewLayout,
    serializeMobileOverviewLayout
} from '@/lib/overview_layout.ts';
import { OVERVIEW_WIDGET_DESCRIPTION_KEYS } from '@/lib/overview_widget_help.ts';
import { generateRandomUUID } from '@/lib/misc.ts';
import { useI18nUIComponents } from '@/lib/ui/mobile.ts';
import logger from '@/lib/logger.ts';

const props = defineProps<{
    f7router: Router.Router
}>();

const { tt } = useI18n();
const { showToast, showConfirm } = useI18nUIComponents();

const settingsStore = useSettingsStore();

const layoutJsonPlaceholder: string = `{
    "widgets": [
        {
            "id": "widget-id",
            "type": "widget-type",
            "settings": {}
        }
    ]
}`;

const showImportSheet = ref<boolean>(false);
const showExportSheet = ref<boolean>(false);
const showConfigureWidgetPopup = ref<boolean>(false);
const initialLayout = ref<MobileOverviewLayout>(getInitialLayout());
const draftLayout = ref<MobileOverviewLayout>(cloneMobileOverviewLayout(initialLayout.value));
const initialJson = ref<string>(serializeMobileOverviewLayout(initialLayout.value));
const selectedWidget = ref<MobileOverviewWidgetLayout | null>(null);
const importText = ref<string>('');

const isModified = computed<boolean>(() => serializeMobileOverviewLayout(draftLayout.value) !== initialJson.value);
const exportText = computed<string>(() => serializeMobileOverviewLayout(draftLayout.value, true));
// A block is on the dashboard or in the list to add, never both.
const availableDefinitions = computed<MobileOverviewWidgetDefinition[]>(() => (Object.values(MOBILE_OVERVIEW_WIDGET_DEFINITIONS) as MobileOverviewWidgetDefinition[])
    .filter(definition => !draftLayout.value.widgets.some(widget => widget.type === definition.type)));

const WIDGET_ICONS: PartialRecord<OverviewWidgetType, string> = {
    [OverviewWidgetType.SafeToSpend]: 'money_dollar_circle',
    [OverviewWidgetType.UpcomingPayments]: 'doc_text',
    [OverviewWidgetType.CategoryLimits]: 'gauge',
    [OverviewWidgetType.MonthSummary]: 'chart_bar',
    [OverviewWidgetType.AccountBalanceList]: 'creditcard',
    [OverviewWidgetType.RecentTransactions]: 'square_list',
    [OverviewWidgetType.TransactionCalendar]: 'calendar',
    [OverviewWidgetType.IncomeExpenseTrend]: 'arrow_up_arrow_down',
    [OverviewWidgetType.ExpenseCategoryRanking]: 'chart_bar_fill',
    [OverviewWidgetType.AssetSummary]: 'chart_pie',
    [OverviewWidgetType.AccountUnreconciledTransactions]: 'checkmark_circle'
};

function getIcon(type: OverviewWidgetType): string {
    return WIDGET_ICONS[type] ?? 'square_grid_2x2';
}

function getInitialLayout(): MobileOverviewLayout {
    let initialLayout: MobileOverviewLayout;

    try {
        initialLayout = parseMobileOverviewLayout(settingsStore.appSettings.mobileOverviewPageLayout);
    } catch (error) {
        logger.warn('failed to parse mobile overview page layout in editor', error);
        initialLayout = cloneMobileOverviewLayout(DEFAULT_MOBILE_OVERVIEW_LAYOUT);
    }

    return initialLayout;
}

function getMobileWidgetName(type: OverviewWidgetType): string {
    return MOBILE_OVERVIEW_WIDGET_DEFINITIONS[type]?.name ?? 'Unknown';
}

function addWidget(type: OverviewWidgetType): void {
    const definition = MOBILE_OVERVIEW_WIDGET_DEFINITIONS[type];

    if (definition) {
        draftLayout.value.widgets.push({ id: generateRandomUUID(), type: type, settings: { ...definition.defaultSettings } });
    }
}

function removeWidget(id: string): void {
    for (const [widget, index] of itemAndIndex(draftLayout.value.widgets)) {
        if (widget.id === id) {
            draftLayout.value.widgets.splice(index, 1);
            return;
        }
    }
}

function configureWidget(widget: MobileOverviewWidgetLayout): void {
    if (MOBILE_OVERVIEW_WIDGET_DEFINITIONS[widget.type]?.supportsSettings.length) {
        selectedWidget.value = widget;
        showConfigureWidgetPopup.value = true;
    }
}

function updateWidgetSettings(updatedWidget: MobileOverviewWidgetLayout): void {
    for (const currentWidget of draftLayout.value.widgets) {
        if (currentWidget.id === updatedWidget.id) {
            currentWidget.settings = updatedWidget.settings;
            break;
        }
    }
}

function resetLayout(): void {
    showConfirm('Reset the layout to its default value?', () => {
        draftLayout.value = cloneMobileOverviewLayout(DEFAULT_MOBILE_OVERVIEW_LAYOUT);
    });
}

function openImportSheet(): void {
    importText.value = '';
    showImportSheet.value = true;
}

function importLayout(): void {
    try {
        draftLayout.value = parseMobileOverviewLayout(importText.value);
        showImportSheet.value = false;
    } catch (error) {
        logger.error('failed to import mobile overview layout', error);
        showToast('Layout import failed. Please make sure the layout is valid and try again.');
    }
}

function save(): void {
    if (!isModified.value) {
        return;
    }

    settingsStore.setMobileOverviewPageLayout(isDefaultMobileOverviewLayout(draftLayout.value) ? '' : serializeMobileOverviewLayout(draftLayout.value));
    initialJson.value = serializeMobileOverviewLayout(draftLayout.value);
    props.f7router.back();
}

function cancel(): void {
    if (!isModified.value) {
        props.f7router.back();
        return;
    }

    showConfirm('Discard unsaved layout changes?', () => {
        props.f7router.back();
    });
}

function onSort(event: { from: number, to: number }): void {
    const widget = draftLayout.value.widgets.splice(event.from, 1)[0];

    if (!widget) {
        return;
    }

    draftLayout.value.widgets.splice(event.to, 0, widget);
}

function onLayoutCopied(): void {
    showToast('Data copied');
}
</script>

<style>
.layout-editor-head {
    display: flex;
    justify-content: space-between;
    gap: 8px;
    margin: 12px 32px 6px;
    font-size: 14px;
    font-weight: 600;
}

.layout-editor-head .link {
    min-height: 32px;
}

.layout-editor-icon {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 36px;
    height: 36px;
    border-radius: 12px;
    background: rgba(var(--f7-theme-color-rgb), 0.12);
    color: var(--f7-theme-color);
}

.layout-editor-icon i {
    font-size: 20px;
}

.layout-editor-list .item-title {
    white-space: normal;
}

.layout-editor-list .layout-editor-button {
    justify-content: center;
    min-width: 44px;
    min-height: 44px;
}

.layout-editor-transfer {
    display: flex;
    justify-content: center;
    gap: 24px;
}
</style>
