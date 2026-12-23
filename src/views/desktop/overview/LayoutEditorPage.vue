<template>
    <main-page-layout no-navbar>
        <template #content>
            <new-login-banner in-flow @error="desktopPageStore.addErrorToast" />

            <div class="layout-editor-header">
                <h2 class="text-title-large">{{ tt('Customize') }}</h2>
                <v-spacer />
                <v-btn variant="text" rounded="pill" class="text-none" @click="resetLayout">{{ tt('Restore default') }}</v-btn>
                <v-btn variant="text" rounded="pill" class="text-none" @click="cancel">{{ tt('Cancel') }}</v-btn>
                <v-btn color="primary" variant="flat" rounded="pill" class="text-none" @click="save">{{ tt('Save') }}</v-btn>
                <v-btn variant="text" color="default" density="comfortable" :aria-label="tt('More')" :icon="true">
                    <v-icon :icon="mdiDotsVertical" />
                    <v-menu activator="parent">
                        <v-list>
                            <v-list-item :prepend-icon="mdiApplicationImport" :title="tt('Import Layout')" @click="importLayout" />
                            <v-list-item :prepend-icon="mdiApplicationExport" :title="tt('Export Layout')" @click="exportLayout" />
                            <v-divider class="my-2" />
                            <v-list-item :prepend-icon="mdiDeleteSweepOutline" :title="tt('Clear Layout')" @click="clearLayout" />
                        </v-list>
                    </v-menu>
                </v-btn>
            </div>

            <div class="text-body-2 text-medium-emphasis mb-4">{{ tt('homeEditorHint') }}</div>

            <div class="layout-editor">
                <div class="layout-editor-map">
                    <template :key="rowIndex" v-for="(row, rowIndex) in rows">
                        <v-card class="layout-editor-block" :class="{ 'layout-editor-block-dragging': draggingId === item.widget.id }"
                                :style="{ gridColumn: `span ${item.span}` }" :data-type="item.widget.type" draggable="true"
                                :key="item.widget.id" v-for="item in row"
                                @dragstart="startDrag($event, item.widget.id)" @dragenter.prevent="dragOver(item.widget.id)"
                                @dragover.prevent @drop.prevent @dragend="draggingId = ''">
                            <div class="layout-editor-block-title">
                                <button type="button" class="layout-editor-handle" :aria-label="tt('format.misc.moveWidget', { name: getName(item.widget.type) })"
                                        :data-handle="item.widget.id"
                                        @keydown.left.prevent="moveBy(item.widget.id, -1)" @keydown.up.prevent="moveBy(item.widget.id, -1)"
                                        @keydown.right.prevent="moveBy(item.widget.id, 1)" @keydown.down.prevent="moveBy(item.widget.id, 1)">
                                    <v-icon :icon="mdiDrag" />
                                </button>
                                <v-icon color="primary" size="20" :icon="getIcon(item.widget.type)" />
                                <span class="layout-editor-block-name text-title-small">{{ getTitle(item.widget) }}</span>
                                <v-btn variant="text" color="default" size="x-small" :icon="true"
                                       :aria-label="tt('format.misc.removeWidget', { name: getName(item.widget.type) })"
                                       @click="removeWidget(item.widget.id)">
                                    <v-icon :icon="mdiClose" />
                                </v-btn>
                            </div>
                            <div class="text-caption text-medium-emphasis">{{ getDescription(item.widget.type) }}</div>
                            <div class="layout-editor-block-options">
                                <v-btn-toggle mandatory density="compact" variant="outlined" divided color="primary"
                                              :model-value="item.widget.size" @update:model-value="setSize(item.widget.id, $event)"
                                              v-if="isDesktopOverviewWidgetResizable(item.widget.type)">
                                    <v-btn class="text-none" size="small" value="normal">{{ tt('Normal') }}</v-btn>
                                    <v-btn class="text-none" size="small" value="wide">{{ tt('Wide') }}</v-btn>
                                </v-btn-toggle>
                                <v-btn class="ms-auto" variant="text" color="default" size="small" :icon="true" :aria-label="tt('Settings')"
                                       v-if="DESKTOP_OVERVIEW_WIDGET_DEFINITIONS[item.widget.type]?.supportsSettings?.length"
                                       @click="configureWidget(item.widget)">
                                    <v-icon :icon="mdiCogOutline" />
                                </v-btn>
                            </div>
                        </v-card>
                    </template>
                    <div class="layout-editor-empty text-medium-emphasis" v-if="!draftLayout.widgets.length">{{ tt('No widgets') }}</div>
                </div>

                <v-card class="layout-editor-palette">
                    <v-card-title class="text-title-small">{{ tt('Widgets to add') }}</v-card-title>
                    <v-list lines="two" density="compact">
                        <v-list-item :key="definition.type" :data-type="definition.type" :title="tt(definition.name)"
                                     :subtitle="getDescription(definition.type)" @click="addWidget(definition.type)"
                                     v-for="definition in availableDefinitions">
                            <template #append>
                                <v-icon :icon="mdiPlus" />
                            </template>
                        </v-list-item>
                        <v-list-item :title="tt('All widgets are on the home page')" v-if="!availableDefinitions.length" />
                    </v-list>
                </v-card>
            </div>
        </template>
    </main-page-layout>

    <widget-settings-dialog ref="widgetSettingsDialog" />
    <json-import-dialog ref="layoutImportDialog" :title="tt('Import Layout')" :sample-json="layoutJsonPlaceholder" :on-import="onImportLayout" />
    <json-export-dialog ref="layoutExportDialog" :title="tt('Export Layout')" :file-name="tt('dataExport.defaultOverviewLayoutFileName')" />

    <confirm-dialog ref="confirmDialog" />
</template>

<script setup lang="ts">
import WidgetSettingsDialog from './dialogs/WidgetSettingsDialog.vue';
import NewLoginBanner from '@/components/common/NewLoginBanner.vue';
import JsonImportDialog from '@/components/desktop/JsonImportDialog.vue';
import JsonExportDialog from '@/components/desktop/JsonExportDialog.vue';
import ConfirmDialog from '@/components/desktop/ConfirmDialog.vue';

import { ref, computed, nextTick, useTemplateRef, onMounted, onBeforeUnmount } from 'vue';
import { useRouter, onBeforeRouteLeave } from 'vue-router';

import { useI18n } from '@/locales/helpers.ts';

import { useSettingsStore } from '@/stores/setting.ts';
import { useAccountsStore } from '@/stores/account.ts';
import { useTransactionCategoriesStore } from '@/stores/transactionCategory.ts';
import { useDesktopPageStore } from '@/stores/desktopPage.ts';

import {
    type DesktopOverviewLayout,
    type DesktopOverviewWidgetDefinition,
    type DesktopOverviewWidgetLayout,
    type DesktopOverviewWidgetSize,
    OverviewWidgetType
} from '@/core/overview_layout.ts';
import {
    DESKTOP_OVERVIEW_WIDGET_DEFINITIONS,
    DEFAULT_DESKTOP_OVERVIEW_LAYOUT
} from '@/consts/overview_layout.ts';

import {
    type DesktopOverviewRowItem,
    arrangeDesktopOverviewWidgets,
    moveDesktopOverviewWidget,
    isDesktopOverviewWidgetResizable,
    isDefaultDesktopOverviewLayout,
    normalizeDesktopOverviewLayout,
    cloneDesktopOverviewLayout,
    serializeDesktopOverviewLayout,
    parseDesktopOverviewLayout
} from '@/lib/overview_layout.ts';
import { OVERVIEW_WIDGET_DESCRIPTION_KEYS } from '@/lib/overview_widget_help.ts';
import { generateRandomUUID } from '@/lib/misc.ts';
import logger from '@/lib/logger.ts';

import {
    mdiApplicationExport,
    mdiApplicationImport,
    mdiBankOutline,
    mdiCalendarClockOutline,
    mdiCalendarMonthOutline,
    mdiChartBarStacked,
    mdiChartDonut,
    mdiChartLine,
    mdiCheckCircleOutline,
    mdiClose,
    mdiCogOutline,
    mdiCreditCardOutline,
    mdiDeleteSweepOutline,
    mdiDotsVertical,
    mdiDrag,
    mdiHistory,
    mdiPlus,
    mdiSpeedometer,
    mdiSwapVertical,
    mdiWalletOutline,
    mdiWidgetsOutline
} from '@mdi/js';

type ConfirmDialogType = InstanceType<typeof ConfirmDialog>;
type WidgetSettingsDialogType = InstanceType<typeof WidgetSettingsDialog>;
type JsonImportDialogType = InstanceType<typeof JsonImportDialog>;
type JsonExportDialogType = InstanceType<typeof JsonExportDialog>;

const WIDGET_ICONS: Partial<Record<OverviewWidgetType, string>> = {
    [OverviewWidgetType.SafeToSpend]: mdiWalletOutline,
    [OverviewWidgetType.CurrentMonthOverview]: mdiSwapVertical,
    [OverviewWidgetType.UpcomingPayments]: mdiCalendarClockOutline,
    [OverviewWidgetType.CategoryLimits]: mdiSpeedometer,
    [OverviewWidgetType.AccountBalanceList]: mdiCreditCardOutline,
    [OverviewWidgetType.RecentTransactions]: mdiHistory,
    [OverviewWidgetType.TransactionCalendar]: mdiCalendarMonthOutline,
    [OverviewWidgetType.TransactionCalendarHeatmap]: mdiCalendarMonthOutline,
    [OverviewWidgetType.IncomeExpenseTrend]: mdiChartBarStacked,
    [OverviewWidgetType.NetAssetsTrend]: mdiChartLine,
    [OverviewWidgetType.AssetSummary]: mdiBankOutline,
    [OverviewWidgetType.ExpenseCategoryRanking]: mdiChartDonut,
    [OverviewWidgetType.AccountUnreconciledTransactions]: mdiCheckCircleOutline
};

const router = useRouter();

const { tt } = useI18n();

const settingsStore = useSettingsStore();
const accountsStore = useAccountsStore();
const transactionCategoriesStore = useTransactionCategoriesStore();
const desktopPageStore = useDesktopPageStore();

const layoutJsonPlaceholder: string = `{
    "widgets": [
        {
            "id": "widget-id",
            "type": "widget-type",
            "size": "normal",
            "settings": {}
        }
    ]
}`;

const confirmDialog = useTemplateRef<ConfirmDialogType>('confirmDialog');
const widgetSettingsDialog = useTemplateRef<WidgetSettingsDialogType>('widgetSettingsDialog');
const layoutImportDialog = useTemplateRef<JsonImportDialogType>('layoutImportDialog');
const layoutExportDialog = useTemplateRef<JsonExportDialogType>('layoutExportDialog');

const leavingAfterAction = ref<boolean>(false);
const draggingId = ref<string>('');
const initialLayout = ref<DesktopOverviewLayout>(getInitialLayout());
const draftLayout = ref<DesktopOverviewLayout>(cloneDesktopOverviewLayout(initialLayout.value));
const initialJson = ref<string>(serializeDesktopOverviewLayout(initialLayout.value));

const isModified = computed<boolean>(() => serializeDesktopOverviewLayout(draftLayout.value) !== initialJson.value);
const rows = computed<DesktopOverviewRowItem[][]>(() => arrangeDesktopOverviewWidgets(draftLayout.value.widgets));

// One block of each type: what is on the page leaves the list.
const availableDefinitions = computed<DesktopOverviewWidgetDefinition[]>(() => {
    const used = new Set<OverviewWidgetType>(draftLayout.value.widgets.map(widget => widget.type));
    return Object.values(DESKTOP_OVERVIEW_WIDGET_DEFINITIONS).filter((definition): definition is DesktopOverviewWidgetDefinition => !!definition && !used.has(definition.type));
});

function getInitialLayout(): DesktopOverviewLayout {
    try {
        return parseDesktopOverviewLayout(settingsStore.appSettings.desktopOverviewPageLayout);
    } catch (error) {
        logger.warn('failed to parse desktop overview page layout in editor', error);
        return cloneDesktopOverviewLayout(DEFAULT_DESKTOP_OVERVIEW_LAYOUT);
    }
}

function getName(type: OverviewWidgetType): string {
    return tt(DESKTOP_OVERVIEW_WIDGET_DEFINITIONS[type]?.name ?? '');
}

function getTitle(widget: DesktopOverviewWidgetLayout): string {
    const title = widget.settings['title'];
    return (typeof title === 'string' && title.trim()) || getName(widget.type);
}

function getIcon(type: OverviewWidgetType): string {
    return WIDGET_ICONS[type] ?? mdiWidgetsOutline;
}

function getDescription(type: OverviewWidgetType): string {
    return tt(OVERVIEW_WIDGET_DESCRIPTION_KEYS[type]);
}

function setWidgets(widgets: DesktopOverviewWidgetLayout[]): void {
    draftLayout.value = { widgets };
}

function addWidget(type: OverviewWidgetType): void {
    const definition = DESKTOP_OVERVIEW_WIDGET_DEFINITIONS[type];

    if (!definition) {
        return;
    }

    setWidgets([...draftLayout.value.widgets, {
        id: generateRandomUUID(),
        type: type,
        size: definition.defaultSize ?? 'normal',
        settings: { ...definition.defaultSettings }
    }]);
}

function removeWidget(id: string): void {
    setWidgets(draftLayout.value.widgets.filter(widget => widget.id !== id));
}

function setSize(id: string, size: DesktopOverviewWidgetSize): void {
    setWidgets(draftLayout.value.widgets.map(widget => widget.id === id ? { ...widget, size } : widget));
}

function moveBy(id: string, offset: number): void {
    const index = draftLayout.value.widgets.findIndex(widget => widget.id === id);
    setWidgets(moveDesktopOverviewWidget(draftLayout.value.widgets, id, index + offset));
    // the block may have been drawn again in another row: keep the focus on its handle
    nextTick(() => document.querySelector<HTMLElement>(`[data-handle="${CSS.escape(id)}"]`)?.focus());
}

function startDrag(event: DragEvent, id: string): void {
    draggingId.value = id;
    event.dataTransfer?.setData('text/plain', id);
}

function dragOver(targetId: string): void {
    if (!draggingId.value || draggingId.value === targetId) {
        return;
    }

    const index = draftLayout.value.widgets.findIndex(widget => widget.id === targetId);
    setWidgets(moveDesktopOverviewWidget(draftLayout.value.widgets, draggingId.value, index));
}

function configureWidget(widget: DesktopOverviewWidgetLayout): void {
    widgetSettingsDialog.value?.open(widget).then(updatedWidget => {
        setWidgets(draftLayout.value.widgets.map(item => item.id === updatedWidget.id ? { ...item, settings: updatedWidget.settings } : item));
    });
}

function clearLayout(): void {
    if (!draftLayout.value.widgets.length) {
        return;
    }

    confirmDialog.value?.open('Clear all widgets from the layout?').then(() => {
        setWidgets([]);
    });
}

function resetLayout(): void {
    confirmDialog.value?.open('Reset the layout to its default value?').then(() => {
        draftLayout.value = cloneDesktopOverviewLayout(DEFAULT_DESKTOP_OVERVIEW_LAYOUT);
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
    settingsStore.setDesktopOverviewPageLayout(isDefaultDesktopOverviewLayout(normalized) ? '' : serializeDesktopOverviewLayout(normalized));

    leavingAfterAction.value = true;
    router.push('/');
}

function cancel(): void {
    const leave = () => {
        leavingAfterAction.value = true;
        router.push('/');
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
        return true;
    } catch (error) {
        logger.error('Failed to import overview layout', error);
        desktopPageStore.addErrorToast('Layout import failed. Please make sure the layout is valid and try again.');
        return false;
    }
}

function onBeforeUnload(event: BeforeUnloadEvent): void {
    if (isModified.value) {
        event.preventDefault();
    }
}

onMounted(() => {
    window.addEventListener('beforeunload', onBeforeUnload);
});

onBeforeUnmount(() => {
    window.removeEventListener('beforeunload', onBeforeUnload);
});

onBeforeRouteLeave(() => {
    if (!leavingAfterAction.value && isModified.value) {
        return window.confirm(tt('Discard unsaved layout changes?'));
    }

    return true;
});

// what the settings of a block choose from
Promise.all([
    accountsStore.loadAllAccounts({ force: false }),
    transactionCategoriesStore.loadAllCategories({ force: false })
]).catch(error => {
    if (!error.processed) {
        desktopPageStore.addErrorToast(error);
    }
});
</script>

<style scoped>
.layout-editor-header {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px;
    margin-block-end: 8px;
}

.layout-editor {
    display: flex;
    flex-wrap: wrap;
    align-items: flex-start;
    gap: 16px;
}

.layout-editor-map {
    display: grid;
    flex: 1 1 560px;
    grid-template-columns: repeat(12, minmax(0, 1fr));
    gap: 16px;
}

.layout-editor-block {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    min-width: 0;
    padding: 12px;
    cursor: move;
}

.layout-editor-block-dragging {
    outline: 2px solid rgb(var(--v-theme-primary));
    opacity: 0.6;
}

.layout-editor-block-title {
    display: flex;
    align-self: stretch;
    align-items: center;
    gap: 6px;
}

.layout-editor-block-name {
    flex: 1 1 auto;
    min-width: 0;
    overflow-wrap: anywhere;
    line-height: 1.25rem;
}

.layout-editor-block-options {
    display: flex;
    align-self: stretch;
    align-items: center;
    gap: 8px;
    min-height: 32px;
    margin-block-start: auto;
    padding-block-start: 8px;
}

.layout-editor-handle {
    display: flex;
    padding: 0;
    border: 0;
    background: transparent;
    color: inherit;
    border-radius: 6px;
    cursor: move;
}

.layout-editor-handle:focus-visible {
    outline: 2px solid rgb(var(--v-theme-primary));
    outline-offset: 2px;
}

.layout-editor-empty {
    grid-column: span 12;
    padding: 48px;
    text-align: center;
}

.layout-editor-palette {
    flex: 0 0 300px;
}
</style>
