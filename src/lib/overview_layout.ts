import { ref, type Ref } from 'vue';

import { type PartialRecord, entries } from '@/core/base.ts';
import {
    type OverviewWidgetSettingValue,
    type OverviewWidgetSettingItem,
    type OverviewWidgetDefinitionBase,
    type OverviewWidgetSettingContext,
    type OverviewRecentTransactionsQuery,
    type OverviewLayoutBase,
    type OverviewWidgetLayoutBase,
    type DesktopOverviewLayout,
    type DesktopOverviewWidgetLayout,
    type MobileOverviewLayout,
    type MobileOverviewWidgetLayout,
    OverviewWidgetType,
    OverviewWidgetDataRequirement
} from '@/core/overview_layout.ts';

import {
    DESKTOP_OVERVIEW_LAYOUT_COLUMNS,
    DESKTOP_OVERVIEW_SLOTS_PER_ROW,
    DESKTOP_OVERVIEW_WIDGET_DEFINITIONS,
    DEFAULT_DESKTOP_OVERVIEW_LAYOUT,
    MOBILE_OVERVIEW_LAYOUT_MAX_WIDGETS,
    MOBILE_OVERVIEW_WIDGET_DEFINITIONS,
    DEFAULT_MOBILE_OVERVIEW_LAYOUT,
    RECENT_TRANSACTIONS_WIDGET_DEFAULT_ITEM_COUNT
} from '@/consts/overview_layout.ts';

import { AmountFilterType } from '@/core/numeral.ts';
import { TransactionTagFilter } from '@/models/transaction.ts';

import {
    isDefined,
    isObject,
    isArray,
    isString,
    isNumber,
    isInteger,
    isBoolean,
    isHextualColor,
    normalizeInteger,
    objectFieldToArrayItem
} from '@/lib/common.ts';

import {
    isTransactionFromAITextRecognitionEnabled,
    isTransactionFromAIImageRecognitionEnabled
} from '@/lib/server_settings.ts';

function normalizeOverviewWidgetSettings(definition: OverviewWidgetDefinitionBase, settings: unknown): Record<string, OverviewWidgetSettingValue> {
    const normalized = { ...definition.defaultSettings };
    const source: Record<string, unknown> = isObject(settings) ? settings as Record<string, unknown> : {};

    for (const setting of definition.supportsSettings) {
        const sourceValue = source[setting.settingName];
        const normalizedValue = normalizeOverviewWidgetSetting(setting, sourceValue);

        if (isDefined(normalizedValue) &&
            ((isString(normalizedValue) && normalizedValue.trim() !== '' && normalizedValue.trim() !== normalized[setting.settingName])
                || isNumber(normalizedValue)
                || isBoolean(normalizedValue)
                || isArray(normalizedValue)
            )) {
            normalized[setting.settingName] = normalizedValue;
        }
    }

    return normalized;
}

function normalizeOverviewWidgetSetting(setting: OverviewWidgetSettingItem, value: unknown): OverviewWidgetSettingValue | undefined {
    if (setting.settingType === 'itemCountSelect') {
        return isInteger(value) && setting.itemCountValues.includes(value) ? value : undefined;
    } else if (setting.settingType === 'monthSelect') {
        return isInteger(value) && setting.monthValues.includes(value) ? value : undefined;
    } else if (setting.settingType === 'accountSelect') {
        return isArray(value) ? value.filter(id => isString(id)) : undefined;
    } else if (setting.settingType === 'categorySelect') {
        return isArray(value) ? value.filter(id => isString(id)) : undefined;
    } else if (setting.settingType === 'tagSelect') {
        return isString(value) && TransactionTagFilter.parse(value) ? value : undefined;
    } else if (setting.settingType === 'customSelect') {
        if (!setting.multiple) {
            return (isString(value) || isNumber(value)) && setting.selectValues.some(item => item.value === value) ? value : undefined;
        } else if (setting.multiple) {
            if (!isArray(value)) {
                return undefined;
            }

            const allowedValues: Record<string, boolean> = {};

            for (const item of setting.selectValues) {
                allowedValues[item.value] = true;
            }

            const selectedValues: (string | number)[] = [];
            const selectedValuesMap: Record<string, boolean> = {};

            for (const item of value) {
                if (isDefined(setting.allValue) && item === setting.allValue) {
                    return [setting.allValue];
                }

                if ((isString(item) || isNumber(item)) && allowedValues[item] && !selectedValuesMap[item]) {
                    selectedValues.push(item);
                    selectedValuesMap[item] = true;
                }
            }

            return selectedValues.length >= (setting.minSelections ?? 1) ? selectedValues : undefined;
        } else {
            return undefined;
        }
    } else if (setting.settingType === 'switch') {
        return isBoolean(value) ? value : undefined;
    } else if (setting.settingType === 'color') {
        return isHextualColor(value) ? value.toLowerCase() : undefined;
    } else if (setting.settingType === 'amount') {
        return isInteger(value) ? value : undefined;
    } else if (setting.settingType === 'amountFilter') {
        return isString(value) && AmountFilterType.parseTextualFilter(value) ? value : undefined;
    } else if (setting.settingType === 'textbox') {
        return isString(value) ? value : undefined;
    } else {
        return undefined;
    }
}

function getMaximumWidgetMonths(layout: OverviewLayoutBase, type: OverviewWidgetType): number {
    let months: number = 6;

    for (const widget of layout.widgets) {
        if (widget.type === type) {
            const monthsValue = widget.settings['months'];

            if (isInteger(monthsValue)) {
                months = Math.max(months, monthsValue);
            }
        }
    }

    return months;
}

export function cloneWidget<T extends OverviewWidgetLayoutBase>(widget: T): T {
    const settings: Record<string, OverviewWidgetSettingValue> = {};

    for (const [key, value] of entries(widget.settings)) {
        settings[key] = isArray(value) ? [...value] : value;
    }

    return { ...widget, settings };
}

export function getOverviewDataRequirements(layout: OverviewLayoutBase, definitions: PartialRecord<OverviewWidgetType, OverviewWidgetDefinitionBase>): PartialRecord<OverviewWidgetDataRequirement, boolean> {
    const requirements: PartialRecord<OverviewWidgetDataRequirement, boolean> = {};

    for (const widget of layout.widgets) {
        const definition = definitions[widget.type];

        if (!definition) {
            continue;
        }

        for (const requirement of definition.dataRequirements) {
            requirements[requirement] = true;
        }
    }

    if (requirements[OverviewWidgetDataRequirement.TransactionOverviewLast12Months]) {
        requirements[OverviewWidgetDataRequirement.TransactionOverview] = true;
    }

    if (requirements[OverviewWidgetDataRequirement.TransactionOverviewLast2Months]) {
        requirements[OverviewWidgetDataRequirement.TransactionOverview] = true;
    }

    return requirements;
}

export function getOverviewWidgetSettingContext(): OverviewWidgetSettingContext {
    return {
        aiTextRecognitionEnabled: isTransactionFromAITextRecognitionEnabled(),
        aiImageRecognitionEnabled: isTransactionFromAIImageRecognitionEnabled()
    };
}

export function getOverviewTransactionOverviewMonths(layout: OverviewLayoutBase): number {
    let months: number = 1;

    for (const widget of layout.widgets) {
        if (widget.type === OverviewWidgetType.IncomeExpenseTrend) {
            const monthsValue = widget.settings['months'];

            if (isInteger(monthsValue)) {
                months = Math.max(months, monthsValue);
            }
        } else if (widget.type === OverviewWidgetType.CurrentMonthExpenseProgress) {
            months = Math.max(months, 2);
        }
    }

    return months;
}

export function getOverviewUnreconciledTransactionAccountIds(layout: OverviewLayoutBase): string[] {
    const accountIds: Record<string, boolean> = {};

    for (const widget of layout.widgets) {
        if (widget.type !== OverviewWidgetType.AccountUnreconciledTransactions) {
            continue;
        }

        const widgetAccountIds = widget.settings['accountIds'];

        if (!isArray(widgetAccountIds) || !widgetAccountIds.length) {
            return [];
        }

        for (const accountId of widgetAccountIds as string[]) {
            accountIds[accountId] = true;
        }
    }

    return objectFieldToArrayItem(accountIds);
}

export function getOverviewRecentTransactionsQuery(settings: Record<string, OverviewWidgetSettingValue>): OverviewRecentTransactionsQuery {
    return {
        count: isInteger(settings['itemCount']) ? settings['itemCount'] : RECENT_TRANSACTIONS_WIDGET_DEFAULT_ITEM_COUNT,
        accountIds: isArray(settings['accountIds']) ? settings['accountIds'] as string[] : [],
        categoryIds: isArray(settings['categoryIds']) ? settings['categoryIds'] as string[] : [],
        tagFilter: isString(settings['tagFilter']) ? settings['tagFilter'] : '',
        amountFilter: isString(settings['amountFilter']) ? settings['amountFilter'] : '',
        keyword: isString(settings['keyword']) ? settings['keyword'] : ''
    };
}

export function getOverviewRecentTransactionsQueries(layout: OverviewLayoutBase): Record<string, OverviewRecentTransactionsQuery> {
    const queries: Record<string, OverviewRecentTransactionsQuery> = {};

    for (const widget of layout.widgets) {
        if (widget.type === OverviewWidgetType.RecentTransactions) {
            queries[widget.id] = getOverviewRecentTransactionsQuery(widget.settings);
        }
    }

    return queries;
}

export function getOverviewAssetTrendMonths(layout: OverviewLayoutBase): number {
    return getMaximumWidgetMonths(layout, OverviewWidgetType.NetAssetsTrend);
}

export function getOverviewCalendarHeatmapMonths(layout: OverviewLayoutBase): number {
    return getMaximumWidgetMonths(layout, OverviewWidgetType.TransactionCalendarHeatmap);
}

export function getOverviewTransactionCategoryStatisticDateTypes(layout: OverviewLayoutBase): number[] {
    const dateTypes: number[] = [];
    const existingDateTypes: Record<number, boolean> = {};

    for (const widget of layout.widgets) {
        if (widget.type !== OverviewWidgetType.ExpenseCategoryRanking) {
            continue;
        }

        const dateType = widget.settings['dateRange'];

        if (isNumber(dateType) && !existingDateTypes[dateType]) {
            dateTypes.push(dateType);
            existingDateTypes[dateType] = true;
        }
    }

    return dateTypes;
}

export interface DesktopOverviewRowItem {
    readonly widget: DesktopOverviewWidgetLayout;
    readonly span: number; // of DESKTOP_OVERVIEW_LAYOUT_COLUMNS
}

export function isDesktopOverviewWidgetResizable(type: OverviewWidgetType): boolean {
    return !!DESKTOP_OVERVIEW_WIDGET_DEFINITIONS[type]?.wideAllowed;
}

/**
 * Splits the blocks, in order, into rows of slotsPerRow places (a wide block takes two). The widths
 * of a row always add up to the 12 columns, so no combination leaves a hole.
 */
export function arrangeDesktopOverviewWidgets(widgets: readonly DesktopOverviewWidgetLayout[], slotsPerRow: number = DESKTOP_OVERVIEW_SLOTS_PER_ROW): DesktopOverviewRowItem[][] {
    const slots = (widget: DesktopOverviewWidgetLayout): number => Math.min(slotsPerRow, widget.size === 'wide' ? 2 : 1);
    const rows: DesktopOverviewWidgetLayout[][] = [];
    let used: number = 0;

    for (const widget of widgets) {
        if (!rows.length || used + slots(widget) > slotsPerRow) {
            rows.push([]);
            used = 0;
        }

        rows[rows.length - 1]!.push(widget);
        used += slots(widget);
    }

    const last = rows[rows.length - 1];
    const previous = rows[rows.length - 2];

    // A lone normal block after three normal ones: two rows of two look better than 3 + a full width one.
    if (slotsPerRow === 3 && last?.length === 1 && slots(last[0]!) === 1 && previous?.length === 3) {
        last.unshift(previous.pop()!);
    }

    return rows.map(row => {
        const total: number = row.reduce((sum, widget) => sum + slots(widget), 0);
        return row.map(widget => ({ widget, span: DESKTOP_OVERVIEW_LAYOUT_COLUMNS * slots(widget) / total }));
    });
}

/** Moves a block to a position of the list; an unknown id changes nothing. */
export function moveDesktopOverviewWidget(widgets: readonly DesktopOverviewWidgetLayout[], id: string, index: number): DesktopOverviewWidgetLayout[] {
    const current = widgets.find(widget => widget.id === id);

    if (!current) {
        return [...widgets];
    }

    const others = widgets.filter(widget => widget.id !== id);
    others.splice(Math.max(0, Math.min(others.length, index)), 0, current);
    return others;
}

export function isDefaultDesktopOverviewLayout(layout: DesktopOverviewLayout): boolean {
    return serializeDesktopOverviewLayout(layout) === serializeDesktopOverviewLayout(DEFAULT_DESKTOP_OVERVIEW_LAYOUT);
}

// Layouts saved before the row grid have a position and a size in cells.
function getLegacyPosition(widget: Record<string, unknown>): number {
    return normalizeInteger(widget['y'], 0, 0, 100000) * 100 + normalizeInteger(widget['x'], 0, 0, 99);
}

/**
 * Reads a saved layout, the old cell based format included: blocks keep their reading order, one of
 * 8 or more columns becomes wide, and only the first block of each type stays.
 */
// Blocks that left the desktop dashboard and the ones that took their place.
const REPLACED_DESKTOP_WIDGETS: PartialRecord<OverviewWidgetType, OverviewWidgetType> = {
    [OverviewWidgetType.PeriodIncomeExpense]: OverviewWidgetType.TransactionCalendar,
    [OverviewWidgetType.TransactionCalendarHeatmap]: OverviewWidgetType.TransactionCalendar,
    [OverviewWidgetType.CurrentMonthOverview]: OverviewWidgetType.MonthSummary,
    [OverviewWidgetType.CurrentMonthExpenseProgress]: OverviewWidgetType.MonthSummary,
    [OverviewWidgetType.PeriodNetIncomeAndSavingsRate]: OverviewWidgetType.MonthSummary,
    [OverviewWidgetType.AssetSummary]: OverviewWidgetType.NetAssetsTrend
};

export function normalizeDesktopOverviewLayout(input: unknown): DesktopOverviewLayout {
    if (!isObject(input)) {
        throw new Error('input is not an object');
    }

    const source = input as Record<string, unknown>;
    const sourceWidgets = source['widgets'];

    if (!isArray(sourceWidgets)) {
        throw new Error('widgets is not an array');
    }

    const items = (sourceWidgets.filter(item => isObject(item)) as unknown as Record<string, unknown>[])
        .map((widget, index) => ({ widget, index }));

    if (items.some(item => isDefined(item.widget['y']))) {
        items.sort((a, b) => getLegacyPosition(a.widget) - getLegacyPosition(b.widget) || a.index - b.index);
    }

    const finalWidgets: DesktopOverviewWidgetLayout[] = [];
    const existsIds: Record<string, boolean> = {};
    const existsTypes: PartialRecord<OverviewWidgetType, boolean> = {};

    for (const { widget: sourceWidget } of items) {
        const sourceType = sourceWidget['type'] as OverviewWidgetType;
        const type = REPLACED_DESKTOP_WIDGETS[sourceType] ?? sourceType;
        const definition = DESKTOP_OVERVIEW_WIDGET_DEFINITIONS[type];
        const widgetId = sourceWidget['id'];

        if (!definition || !widgetId || !isString(widgetId) || widgetId.length > 100 || existsIds[widgetId] || existsTypes[type]) {
            continue;
        }

        const size = sourceWidget['size'];
        const wide: boolean = size === 'wide' || (!isDefined(size) && isInteger(sourceWidget['w']) && (sourceWidget['w'] as number) >= 8);

        existsIds[widgetId] = true;
        existsTypes[type] = true;
        finalWidgets.push({
            id: widgetId,
            type: type,
            size: wide && definition.wideAllowed ? 'wide' : 'normal',
            settings: normalizeOverviewWidgetSettings(definition, sourceWidget['settings'])
        });
    }

    return { widgets: finalWidgets };
}

export function cloneDesktopOverviewLayout(original: DesktopOverviewLayout): DesktopOverviewLayout {
    return {
        widgets: original.widgets.map(cloneWidget)
    };
}

export function parseDesktopOverviewLayout(value: string): DesktopOverviewLayout {
    if (!value) {
        return cloneDesktopOverviewLayout(DEFAULT_DESKTOP_OVERVIEW_LAYOUT);
    }

    return normalizeDesktopOverviewLayout(JSON.parse(value));
}

export function serializeDesktopOverviewLayout(layout: DesktopOverviewLayout, pretty?: boolean): string {
    const normalized = normalizeDesktopOverviewLayout(layout);
    return JSON.stringify(normalized, null, pretty ? 4 : undefined);
}

export function isDefaultMobileOverviewLayout(layout: MobileOverviewLayout): boolean {
    return serializeMobileOverviewLayout(layout) === serializeMobileOverviewLayout(DEFAULT_MOBILE_OVERVIEW_LAYOUT);
}

// Blocks that left the phone dashboard and the ones that took their place.
const REPLACED_MOBILE_WIDGETS: PartialRecord<OverviewWidgetType, OverviewWidgetType> = {
    [OverviewWidgetType.PeriodIncomeExpense]: OverviewWidgetType.TransactionCalendar,
    [OverviewWidgetType.TransactionCalendarHeatmap]: OverviewWidgetType.TransactionCalendar,
    [OverviewWidgetType.CurrentMonthOverview]: OverviewWidgetType.MonthSummary,
    [OverviewWidgetType.CurrentMonthExpenseProgress]: OverviewWidgetType.MonthSummary,
    [OverviewWidgetType.PeriodNetIncomeAndSavingsRate]: OverviewWidgetType.MonthSummary,
    [OverviewWidgetType.NetAssetsTrend]: OverviewWidgetType.AssetSummary
};

export function normalizeMobileOverviewLayout(input: unknown): MobileOverviewLayout {
    if (!isObject(input)) {
        throw new Error('input is not an object');
    }

    const source = input as Record<string, unknown>;
    const sourceWidgets = source['widgets'];

    if (!isArray(sourceWidgets)) {
        throw new Error('widgets is not an array');
    }

    const finalWidgets: MobileOverviewWidgetLayout[] = [];
    const existsIds: Record<string, boolean> = {};
    const existsTypes: PartialRecord<OverviewWidgetType, boolean> = {};

    for (const item of sourceWidgets) {
        if (!isObject(item)) {
            continue;
        }

        if (finalWidgets.length >= MOBILE_OVERVIEW_LAYOUT_MAX_WIDGETS) {
            break;
        }

        const sourceWidget = item as Record<string, unknown>;
        const sourceType = sourceWidget['type'] as OverviewWidgetType;
        const type = REPLACED_MOBILE_WIDGETS[sourceType] ?? sourceType;
        const definition = MOBILE_OVERVIEW_WIDGET_DEFINITIONS[type];
        const widgetId = sourceWidget['id'];

        if (!definition || !widgetId || !isString(widgetId) || widgetId.length > 100 || existsIds[widgetId] || existsTypes[type]) {
            continue;
        }

        const finalWidget: MobileOverviewWidgetLayout = {
            id: widgetId,
            type: type,
            settings: normalizeOverviewWidgetSettings(definition, sourceWidget['settings'])
        }

        existsIds[widgetId] = true;
        existsTypes[type] = true;
        finalWidgets.push(finalWidget);
    }

    return {
        widgets: finalWidgets
    };
}

export function cloneMobileOverviewLayout(original: MobileOverviewLayout): MobileOverviewLayout {
    return {
        widgets: original.widgets.map(cloneWidget)
    };
}

export function parseMobileOverviewLayout(value: string): MobileOverviewLayout {
    if (!value) {
        return cloneMobileOverviewLayout(DEFAULT_MOBILE_OVERVIEW_LAYOUT);
    }

    return normalizeMobileOverviewLayout(JSON.parse(value));
}

export function serializeMobileOverviewLayout(layout: MobileOverviewLayout, pretty?: boolean): string {
    const normalized = normalizeMobileOverviewLayout(layout);
    return JSON.stringify(normalized, null, pretty ? 2 : undefined);
}

export type DailyInsightsPlatform = 'desktop' | 'mobile';

// One flag per platform: the desktop and mobile layouts are saved separately.
export const DAILY_INSIGHTS_OPT_OUT_STORAGE_KEYS: Record<DailyInsightsPlatform, string> = {
    desktop: 'financeapp.insights.optOut.desktop',
    mobile: 'financeapp.insights.optOut.mobile'
};

function readDailyInsightsOptOut(platform: DailyInsightsPlatform): boolean {
    try {
        return typeof localStorage !== 'undefined' && !!localStorage.getItem(DAILY_INSIGHTS_OPT_OUT_STORAGE_KEYS[platform]);
    } catch {
        return false;
    }
}

// Reactive copies of the flags, so a home page that stays mounted recomputes its layout after the editor saves.
const dailyInsightsOptedOut: Record<DailyInsightsPlatform, Ref<boolean>> = {
    desktop: ref<boolean>(readDailyInsightsOptOut('desktop')),
    mobile: ref<boolean>(readDailyInsightsOptOut('mobile'))
};

export function isDailyInsightsOptedOut(platform: DailyInsightsPlatform): boolean {
    return dailyInsightsOptedOut[platform].value;
}

// remember whether the user saved a layout without the daily insights widget on purpose
export function setDailyInsightsOptOut(layout: OverviewLayoutBase, platform: DailyInsightsPlatform): void {
    const optOut = !layout.widgets.some(widget => widget.type === OverviewWidgetType.DailyInsights);
    dailyInsightsOptedOut[platform].value = optOut;

    try {
        if (typeof localStorage === 'undefined') {
            return;
        }

        if (optOut) {
            localStorage.setItem(DAILY_INSIGHTS_OPT_OUT_STORAGE_KEYS[platform], '1');
        } else {
            localStorage.removeItem(DAILY_INSIGHTS_OPT_OUT_STORAGE_KEYS[platform]);
        }
    } catch {
        // ignore storage errors
    }
}
