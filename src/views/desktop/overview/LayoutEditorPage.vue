<template>
    <main-page-layout no-navbar>
        <template #top-toolbar>
            <v-btn class="top-navigation-button" density="comfortable" variant="text" color="primary"
                   :aria-label="tt('Save')" :disabled="loadingOverview" :icon="true" @click="save">
                <v-icon :icon="mdiContentSaveOutline" size="24" />
                <v-tooltip activator="parent">{{ tt('Save') }}</v-tooltip>
            </v-btn>

            <v-btn class="top-navigation-button ms-1" density="comfortable" variant="text"
                   :aria-label="tt('Cancel')" :disabled="loadingOverview" :icon="true" @click="cancel">
                <v-icon :icon="mdiClose" size="24" />
                <v-tooltip activator="parent">{{ tt('Cancel') }}</v-tooltip>
            </v-btn>

            <v-btn class="top-navigation-button ms-1" density="comfortable" variant="text"
                   :aria-label="tt('More')" :disabled="loadingOverview" :icon="true">
                <v-icon :icon="mdiDotsVertical" size="24" />
                <v-tooltip activator="parent">{{ tt('More') }}</v-tooltip>
                <v-menu activator="parent">
                    <v-list>
                        <v-list-item :prepend-icon="mdiPlus" :title="tt('Add Widget')" @click="addWidget" />
                        <v-list-item :prepend-icon="mdiDeleteSweepOutline" :title="tt('Clear Layout')" @click="clearLayout" />
                        <v-divider class="my-2" />
                        <v-list-item :prepend-icon="mdiApplicationImport" :title="tt('Import Layout')" @click="importLayout" />
                        <v-list-item :prepend-icon="mdiApplicationExport" :title="tt('Export Layout')" @click="exportLayout" />
                        <v-divider class="my-2" />
                        <v-list-item :prepend-icon="mdiRestore" :title="tt('Restore default')" @click="resetLayout" />
                    </v-list>
                </v-menu>
            </v-btn>
        </template>

        <template #content>
            <div class="layout-editor-intro d-flex flex-wrap align-center ga-3 mb-4">
                <div class="text-body-2 text-medium-emphasis layout-editor-hint flex-grow-1" style="flex-basis: 320px">{{ tt('homeEditorHint') }}</div>
                <div class="d-flex ga-2 flex-shrink-0">
                    <v-btn color="primary" variant="tonal" :prepend-icon="mdiPlus" :disabled="loadingOverview" @click="addWidget">{{ tt('Add Widget') }}</v-btn>
                    <v-btn variant="text" :prepend-icon="mdiRestore" :disabled="loadingOverview" @click="resetLayout">{{ tt('Restore default') }}</v-btn>
                </div>
            </div>
            <v-alert class="mb-4" type="info" variant="tonal" density="compact" v-if="willScroll">{{ tt('homeWillScrollHint') }}</v-alert>
            <overview-dashboard editing :layout="draftLayout" :loading="loadingOverview"
                                @update:layout="draftLayout = $event" @add="addWidget" @refresh="reload(true)"
                                @configure="configureWidget" @duplicate="duplicateWidget" @remove="removeWidget" />
        </template>
    </main-page-layout>

    <add-widget-dialog ref="addWidgetDialog" />
    <widget-settings-dialog ref="widgetSettingsDialog" />
    <json-import-dialog ref="layoutImportDialog" :title="tt('Import Layout')" :sample-json="layoutJsonPlaceholder" :on-import="onImportLayout" />
    <json-export-dialog ref="layoutExportDialog" :title="tt('Export Layout')" :file-name="tt('dataExport.defaultOverviewLayoutFileName')" />

    <confirm-dialog ref="confirmDialog" />
</template>

<script setup lang="ts">
import OverviewDashboard from './OverviewDashboard.vue';
import AddWidgetDialog from './dialogs/AddWidgetDialog.vue';
import WidgetSettingsDialog from './dialogs/WidgetSettingsDialog.vue';
import JsonImportDialog from '@/components/desktop/JsonImportDialog.vue';
import JsonExportDialog from '@/components/desktop/JsonExportDialog.vue';
import ConfirmDialog from '@/components/desktop/ConfirmDialog.vue';

import { ref, computed, useTemplateRef, onMounted, onBeforeUnmount } from 'vue';
import { useRouter, onBeforeRouteLeave } from 'vue-router';

import { useI18n } from '@/locales/helpers.ts';

import { useSettingsStore } from '@/stores/setting.ts';
import { useAccountsStore } from '@/stores/account.ts';
import { useTransactionCategoriesStore } from '@/stores/transactionCategory.ts';
import { useOverviewStore } from '@/stores/overview.ts';
import { useFinanceLimitStatusStore } from '@/stores/financeLimitStatus.ts';
import { useFinanceSafeToSpendStore } from '@/stores/financeSafeToSpend.ts';
import { useFinanceCompanyStore } from '@/stores/financeCompany.ts';
import { useFinanceInsightsStore } from '@/stores/financeInsights.ts';
import { useDesktopPageStore } from '@/stores/desktopPage.ts';

import { type PartialRecord, itemAndIndex } from '@/core/base.ts';
import {
    type OverviewWidgetType,
    type DesktopOverviewLayout,
    type DesktopOverviewWidgetLayout,
    OverviewWidgetDataRequirement
} from '@/core/overview_layout.ts';
import {
    DESKTOP_OVERVIEW_WIDGET_DEFINITIONS,
    DEFAULT_DESKTOP_OVERVIEW_LAYOUT
} from '@/consts/overview_layout.ts';

import {
    cloneWidget,
    getOverviewDataRequirements,
    getOverviewTransactionOverviewMonths,
    getOverviewUnreconciledTransactionAccountIds,
    getOverviewRecentTransactionsQueries,
    getOverviewAssetTrendMonths,
    getOverviewCalendarHeatmapMonths,
    getOverviewTransactionCategoryStatisticDateTypes,
    packDesktopOverviewWidgets,
    findDesktopOverviewWidgetPosition,
    isDefaultDesktopOverviewLayout,
    isDailyInsightsOptedOut,
    setDailyInsightsOptOut,
    withDailyInsightsWidgetDesktop,
    normalizeDesktopOverviewLayout,
    cloneDesktopOverviewLayout,
    serializeDesktopOverviewLayout,
    parseDesktopOverviewLayout
} from '@/lib/overview_layout.ts';
import { willDesktopOverviewScroll } from '@/lib/overview_widget_help.ts';
import { generateRandomUUID } from '@/lib/misc.ts';
import logger from '@/lib/logger.ts';

import {
    mdiApplicationExport,
    mdiApplicationImport,
    mdiClose,
    mdiContentSaveOutline,
    mdiDeleteSweepOutline,
    mdiDotsVertical,
    mdiPlus,
    mdiRestore
} from '@mdi/js';

type ConfirmDialogType = InstanceType<typeof ConfirmDialog>;
type AddWidgetDialogType = InstanceType<typeof AddWidgetDialog>;
type WidgetSettingsDialogType = InstanceType<typeof WidgetSettingsDialog>;
type JsonImportDialogType = InstanceType<typeof JsonImportDialog>;
type JsonExportDialogType = InstanceType<typeof JsonExportDialog>;

const router = useRouter();

const { tt } = useI18n();

const settingsStore = useSettingsStore();
const accountsStore = useAccountsStore();
const transactionCategoriesStore = useTransactionCategoriesStore();
const overviewStore = useOverviewStore();
const financeLimitStatusStore = useFinanceLimitStatusStore();
const financeSafeToSpendStore = useFinanceSafeToSpendStore();
const financeCompanyStore = useFinanceCompanyStore();
const financeInsightsStore = useFinanceInsightsStore();
const desktopPageStore = useDesktopPageStore();

const layoutJsonPlaceholder: string = `{
    "widgets": [
        {
            "id": "widget-id",
            "type": "widget-type",
            "x": 0,
            "y": 0,
            "w": 0,
            "h": 0,
            "settings": {}
        }
    ]
}`;

const confirmDialog = useTemplateRef<ConfirmDialogType>('confirmDialog');
const addWidgetDialog = useTemplateRef<AddWidgetDialogType>('addWidgetDialog');
const widgetSettingsDialog = useTemplateRef<WidgetSettingsDialogType>('widgetSettingsDialog');
const layoutImportDialog = useTemplateRef<JsonImportDialogType>('layoutImportDialog');
const layoutExportDialog = useTemplateRef<JsonExportDialogType>('layoutExportDialog');

const loadingOverview = ref<boolean>(true);
const leavingAfterAction = ref<boolean>(false);
const initialLayout = ref<DesktopOverviewLayout>(getInitialLayout());
const draftLayout = ref<DesktopOverviewLayout>(cloneDesktopOverviewLayout(initialLayout.value));
const initialJson = ref<string>(serializeDesktopOverviewLayout(initialLayout.value));

const viewportHeight = ref<number>(window.innerHeight);
const willScroll = computed<boolean>(() => willDesktopOverviewScroll(draftLayout.value, viewportHeight.value));

const isModified = computed<boolean>(() => serializeDesktopOverviewLayout(draftLayout.value) !== initialJson.value);

function getInitialLayout(): DesktopOverviewLayout {
    let initialLayout: DesktopOverviewLayout;

    try {
        initialLayout = withDailyInsightsWidgetDesktop(parseDesktopOverviewLayout(settingsStore.appSettings.desktopOverviewPageLayout), isDailyInsightsOptedOut('desktop'));
    } catch (error) {
        logger.warn('failed to parse desktop overview page layout in editor', error);
        initialLayout = cloneDesktopOverviewLayout(DEFAULT_DESKTOP_OVERVIEW_LAYOUT);
    }

    return initialLayout;
}

function reload(force: boolean): void {
    loadingOverview.value = true;

    const requirements: PartialRecord<OverviewWidgetDataRequirement, boolean> = getOverviewDataRequirements(draftLayout.value, DESKTOP_OVERVIEW_WIDGET_DEFINITIONS);
    const promises: Promise<unknown>[] = [
        accountsStore.loadAllAccounts({ force: false }),
        transactionCategoriesStore.loadAllCategories({ force: false })
    ];

    if (requirements[OverviewWidgetDataRequirement.TransactionOverview]) {
        promises.push(overviewStore.loadTransactionOverview({
            force: force,
            months: getOverviewTransactionOverviewMonths(draftLayout.value)
        }));
    }

    if (requirements[OverviewWidgetDataRequirement.AccountUnreconciledTransactionCounts]) {
        promises.push(overviewStore.loadTransactionUnreconciledCounts({
            force: force,
            accountIds: getOverviewUnreconciledTransactionAccountIds(draftLayout.value)
        }));
    }

    if (requirements[OverviewWidgetDataRequirement.TransactionCategoryStatistics]) {
        for (const dateType of getOverviewTransactionCategoryStatisticDateTypes(draftLayout.value)) {
            promises.push(overviewStore.loadTransactionCategoryStatistics({
                force: force,
                dateType: dateType
            }));
        }
    }

    if (requirements[OverviewWidgetDataRequirement.AssetTrends]) {
        promises.push(overviewStore.loadTransactionAssetTrends({
            force: force,
            months: getOverviewAssetTrendMonths(draftLayout.value)
        }));
    }

    if (requirements[OverviewWidgetDataRequirement.RecentTransactions]) {
        promises.push(overviewStore.loadRecentTransactions({
            force: force,
            queries: getOverviewRecentTransactionsQueries(draftLayout.value)
        }));
    }

    if (requirements[OverviewWidgetDataRequirement.CurrentMonthTransactions]) {
        promises.push(overviewStore.loadCurrentMonthTransactions({
            force: force
        }));
    }

    if (requirements[OverviewWidgetDataRequirement.CategoryLimitStatus]) {
        promises.push(financeLimitStatusStore.loadCurrentMonthStatus());
    }

    if (requirements[OverviewWidgetDataRequirement.SafeToSpend]) {
        promises.push(financeSafeToSpendStore.loadSafeToSpend());
        promises.push(financeCompanyStore.loadCompanyAccounts());
    }

    if (requirements[OverviewWidgetDataRequirement.DailyInsights]) {
        promises.push(financeInsightsStore.loadDailyInsights());
    }

    if (requirements[OverviewWidgetDataRequirement.DailyTransactionAmounts]) {
        promises.push(overviewStore.loadTransactionDailyAmounts({
            force: force,
            months: getOverviewCalendarHeatmapMonths(draftLayout.value)
        }));
    }

    Promise.all(promises).then(() => {
        loadingOverview.value = false;

        if (force) {
            desktopPageStore.addToast('Data has been updated');
        }
    }).catch(error => {
        loadingOverview.value = false;

        if (!error.processed && !error.isUpToDate) {
            desktopPageStore.addErrorToast(error);
        }
    });
}

function addWidget(): void {
    addWidgetDialog.value?.open().then((type: OverviewWidgetType) => {
        const definition = DESKTOP_OVERVIEW_WIDGET_DEFINITIONS[type];

        if (!definition) {
            return;
        }

        const position = findDesktopOverviewWidgetPosition(draftLayout.value.widgets, definition.defaultWidth, definition.defaultHeight);
        const newWidget: DesktopOverviewWidgetLayout = {
            id: generateRandomUUID(),
            type: type,
            ...position,
            w: definition.defaultWidth,
            h: definition.defaultHeight,
            settings: { ...definition.defaultSettings }
        };

        draftLayout.value.widgets.push(newWidget);
        reload(false);
    });
}

function duplicateWidget(widget: DesktopOverviewWidgetLayout): void {
    const duplicatedWidget: DesktopOverviewWidgetLayout = {
        ...cloneWidget(widget),
        id: generateRandomUUID()
    };

    // The copy goes right after the original, in reading order.
    const ordered = sortedByPosition(draftLayout.value.widgets);
    ordered.splice(ordered.findIndex(item => item.id === widget.id) + 1, 0, duplicatedWidget);
    draftLayout.value.widgets = packDesktopOverviewWidgets(ordered);
    reload(false);
}

function sortedByPosition(widgets: DesktopOverviewWidgetLayout[]): DesktopOverviewWidgetLayout[] {
    return [...widgets].sort((a, b) => a.y - b.y || a.x - b.x || a.id.localeCompare(b.id));
}

function removeWidget(id: string): void {
    for (const [widget, index] of itemAndIndex(draftLayout.value.widgets)) {
        if (widget.id === id) {
            draftLayout.value.widgets.splice(index, 1);
            draftLayout.value.widgets = packDesktopOverviewWidgets(sortedByPosition(draftLayout.value.widgets));
            return;
        }
    }
}

function configureWidget(widget: DesktopOverviewWidgetLayout): void {
    widgetSettingsDialog.value?.open(widget).then(updatedWidget => {
        for (const widget of draftLayout.value.widgets) {
            if (widget.id === updatedWidget.id) {
                widget.settings = updatedWidget.settings;
                break;
            }
        }
        reload(false);
    });
}

function clearLayout(): void {
    if (!draftLayout.value.widgets.length) {
        return;
    }

    confirmDialog.value?.open('Clear all widgets from the layout?').then(() => {
        draftLayout.value.widgets.length = 0;
    });
}

function resetLayout(): void {
    confirmDialog.value?.open('Reset the layout to its default value?').then(() => {
        draftLayout.value = cloneDesktopOverviewLayout(DEFAULT_DESKTOP_OVERVIEW_LAYOUT);
        reload(false);
    });
}

function importLayout(): void {
    layoutImportDialog.value?.open();
}

function exportLayout(): void {
    layoutExportDialog.value?.open({
        json: serializeDesktopOverviewLayout(draftLayout.value, true)
    });
}

function save(): void {
    const normalized = normalizeDesktopOverviewLayout(draftLayout.value);
    setDailyInsightsOptOut(normalized, 'desktop');
    settingsStore.setDesktopOverviewPageLayout(isDefaultDesktopOverviewLayout(normalized) ? '' : serializeDesktopOverviewLayout(normalized));

    leavingAfterAction.value = true;
    router.push('/');
}

function cancel(): void {
    const leave = () => {
        leavingAfterAction.value = true;
        router.push('/settings/preferences');
    };

    if (!isModified.value) {
        leave();
        return;
    }

    confirmDialog.value?.open('Discard unsaved layout changes?').then(leave);
}

function onImportLayout(data: string): boolean {
    try {
        draftLayout.value = parseDesktopOverviewLayout(data);
        reload(false);
        return true;
    } catch (error) {
        logger.error('Failed to import overview layout', error);
        desktopPageStore.addErrorToast('Layout import failed. Please make sure the layout is valid and try again.');
        return false;
    }
}

function onResize(): void {
    viewportHeight.value = window.innerHeight;
}

function onBeforeUnload(event: BeforeUnloadEvent): void {
    if (isModified.value) {
        event.preventDefault();
    }
}

onMounted(() => {
    window.addEventListener('beforeunload', onBeforeUnload);
    window.addEventListener('resize', onResize);
});

onBeforeUnmount(() => {
    window.removeEventListener('beforeunload', onBeforeUnload);
    window.removeEventListener('resize', onResize);
});

onBeforeRouteLeave(() => {
    if (!leavingAfterAction.value && isModified.value) {
        return window.confirm(tt('Discard unsaved layout changes?'));
    }

    return true;
});

reload(false);
</script>
