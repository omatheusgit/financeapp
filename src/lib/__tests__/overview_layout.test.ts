import { describe, expect, test } from 'vitest';

import { OverviewWidgetType, OverviewWidgetDataRequirement } from '@/core/overview_layout.ts';
import { DateRange } from '@/core/datetime.ts';

import {
    DESKTOP_OVERVIEW_WIDGET_DEFINITIONS,
    DEFAULT_DESKTOP_OVERVIEW_LAYOUT,
    MOBILE_OVERVIEW_WIDGET_DEFINITIONS,
    DEFAULT_MOBILE_OVERVIEW_LAYOUT
} from '@/consts/overview_layout.ts';

import {
    getOverviewDataRequirements,
    getOverviewTransactionOverviewMonths,
    getOverviewAssetTrendMonths,
    getOverviewCalendarHeatmapMonths,
    getOverviewTransactionCategoryStatisticDateTypes,
    resolveDesktopOverviewWidgetCollisions,
    findDesktopOverviewWidgetPosition,
    findDesktopOverviewWidgetDuplicatePosition,
    normalizeDesktopOverviewLayout,
    compactDesktopOverviewWidgets,
    packDesktopOverviewWidgets,
    isDefaultDesktopOverviewLayout,
    serializeDesktopOverviewLayout,
    parseDesktopOverviewLayout,
    isDefaultMobileOverviewLayout,
    normalizeMobileOverviewLayout,
    parseMobileOverviewLayout,
    serializeMobileOverviewLayout,
    withDailyInsightsWidgetDesktop,
    isDailyInsightsOptedOut,
    setDailyInsightsOptOut,
    withDailyInsightsWidgetMobile
} from '../overview_layout.ts';

describe('desktop overview layout', () => {
    test('merges data requirements', () => {
        const requirements = getOverviewDataRequirements(normalizeDesktopOverviewLayout({
            widgets: [{ id: 'trend', type: OverviewWidgetType.IncomeExpenseTrend, x: 0, y: 0, w: 6, h: 6 }]
        }), DESKTOP_OVERVIEW_WIDGET_DEFINITIONS);
        expect(!!requirements[OverviewWidgetDataRequirement.TransactionOverview]).toBe(true);
        expect(!!requirements[OverviewWidgetDataRequirement.TransactionOverviewLast12Months]).toBe(true);
        expect(!!requirements[OverviewWidgetDataRequirement.Accounts]).toBe(false);
    });

    test('gets the maximum transaction overview months required by widgets', () => {
        const sixMonthLayout = normalizeDesktopOverviewLayout({
            widgets: [{ id: 'trend', type: OverviewWidgetType.IncomeExpenseTrend, x: 0, y: 0, w: 6, h: 6, settings: { months: 6 } }]
        });
        expect(getOverviewTransactionOverviewMonths(sixMonthLayout)).toBe(6);

        const mixedLayout = normalizeDesktopOverviewLayout({
            widgets: [
                { id: 'six-month-trend', type: OverviewWidgetType.IncomeExpenseTrend, x: 0, y: 0, w: 6, h: 6, settings: { months: 6 } },
                { id: 'twelve-month-trend', type: OverviewWidgetType.IncomeExpenseTrend, x: 6, y: 0, w: 6, h: 6, settings: { months: 12 } }
            ]
        });
        expect(getOverviewTransactionOverviewMonths(mixedLayout)).toBe(12);
    });

    test('gets maximum widget data ranges', () => {
        const layout = normalizeDesktopOverviewLayout({
            widgets: [
                { id: 'progress', type: OverviewWidgetType.CurrentMonthExpenseProgress, x: 0, y: 0, w: 4, h: 4 },
                { id: 'recent', type: OverviewWidgetType.RecentTransactions, x: 4, y: 0, w: 4, h: 6, settings: { itemCount: 10 } },
                { id: 'worth', type: OverviewWidgetType.NetAssetsTrend, x: 0, y: 6, w: 6, h: 6, settings: { months: 12 } },
                { id: 'calendar', type: OverviewWidgetType.TransactionCalendarHeatmap, x: 0, y: 12, w: 8, h: 6, settings: { months: 6 } }
            ]
        });

        expect(getOverviewTransactionOverviewMonths(layout)).toBe(2);
        expect(getOverviewAssetTrendMonths(layout)).toBe(12);
        expect(getOverviewCalendarHeatmapMonths(layout)).toBe(6);
    });

    test('gets only the category statistic date types used by ranking widgets', () => {
        const layout = normalizeDesktopOverviewLayout({
            widgets: [
                { id: 'month-ranking', type: OverviewWidgetType.ExpenseCategoryRanking, x: 0, y: 0, w: 3, h: 4, settings: { dateRange: DateRange.ThisMonth.type } },
                { id: 'year-ranking', type: OverviewWidgetType.ExpenseCategoryRanking, x: 3, y: 0, w: 3, h: 4, settings: { dateRange: DateRange.ThisYear.type } },
                { id: 'month-ranking-2', type: OverviewWidgetType.ExpenseCategoryRanking, x: 6, y: 0, w: 3, h: 4, settings: { dateRange: DateRange.ThisMonth.type } }
            ]
        });

        expect(getOverviewTransactionCategoryStatisticDateTypes(layout)).toEqual([DateRange.ThisMonth.type, DateRange.ThisYear.type]);
    });

    test('packs widgets in order without overlaps or gaps at the top', () => {
        const make = (id: string, w: number, h: number) => ({ id, type: OverviewWidgetType.AssetSummary, x: 9, y: 9, w, h, settings: {} });
        const packed = packDesktopOverviewWidgets([make('a', 6, 3), make('b', 6, 3), make('c', 4, 2), make('d', 12, 2)]);
        expect(packed.map(widget => [widget.id, widget.x, widget.y])).toEqual([['a', 0, 0], ['b', 6, 0], ['c', 0, 3], ['d', 0, 5]]);
    });

    test('pushes colliding widget down and compacts it back up', () => {
        const widgets = [
            { id: 'active', type: OverviewWidgetType.CurrentMonthOverview, x: 0, y: 0, w: 4, h: 3, settings: {} },
            { id: 'other', type: OverviewWidgetType.AssetSummary, x: 3, y: 1, w: 4, h: 3, settings: {} }
        ];
        const resolved = resolveDesktopOverviewWidgetCollisions(widgets, 'active');
        expect(resolved.find(widget => widget.id === 'other')?.y).toBe(3);
        expect(compactDesktopOverviewWidgets(resolved).find(widget => widget.id === 'other')?.y).toBe(3);
    });

    test('moves another widget into available space above the active widget', () => {
        const widgets = [
            { id: 'active', type: OverviewWidgetType.CurrentMonthOverview, x: 0, y: 3, w: 4, h: 3, settings: {} },
            { id: 'other', type: OverviewWidgetType.AssetSummary, x: 0, y: 3, w: 4, h: 3, settings: {} }
        ];
        const resolved = resolveDesktopOverviewWidgetCollisions(widgets, 'active');

        expect(resolved.find(widget => widget.id === 'active')?.y).toBe(3);
        expect(resolved.find(widget => widget.id === 'other')?.y).toBe(6);

        const compacted = compactDesktopOverviewWidgets(resolved, 'active');
        expect(compacted.find(widget => widget.id === 'other')?.y).toBe(0);
        expect(compacted.find(widget => widget.id === 'active')?.y).toBe(3);
    });

    test('keeps another widget below when space above the active widget is too small', () => {
        const widgets = [
            { id: 'active', type: OverviewWidgetType.CurrentMonthOverview, x: 0, y: 2, w: 4, h: 3, settings: {} },
            { id: 'other', type: OverviewWidgetType.AssetSummary, x: 0, y: 2, w: 4, h: 3, settings: {} }
        ];
        const resolved = resolveDesktopOverviewWidgetCollisions(widgets, 'active');
        const compacted = compactDesktopOverviewWidgets(resolved, 'active');

        expect(compacted.find(widget => widget.id === 'active')?.y).toBe(2);
        expect(compacted.find(widget => widget.id === 'other')?.y).toBe(5);
    });

    test('resolves full-height collisions without looping', () => {
        const resolved = resolveDesktopOverviewWidgetCollisions([
            { id: 'one', type: OverviewWidgetType.AssetSummary, x: 0, y: 0, w: 12, h: 1000, settings: {} },
            { id: 'two', type: OverviewWidgetType.AssetSummary, x: 0, y: 0, w: 12, h: 1000, settings: {} }
        ]);
        expect(resolved[1]?.y).toBe(1000);
    });

    test('normalizes sizes and widget settings', () => {
        const layout = normalizeDesktopOverviewLayout({
            widgets: [
                { id: 'one', type: OverviewWidgetType.PeriodIncomeExpense, x: -2, y: -1, w: 1, h: 1, settings: { dateRange: 'invalid' } },
                { id: 'ranking', type: OverviewWidgetType.ExpenseCategoryRanking, x: 0, y: 0, w: 4, h: 6, settings: { dateRange: 'invalid', categoryLevel: 'invalid', itemCount: 100 } },
                { id: 'accounts', type: OverviewWidgetType.AccountBalanceList, x: 4, y: 0, w: 4, h: 6, settings: { accountIds: ['1', '2', 3, '2'], accountCategories: [1, 2, 3], itemCount: 10, sortBy: 'balance' } },
                { id: 'income-trend', type: OverviewWidgetType.IncomeExpenseTrend, x: 0, y: 0, w: 6, h: 6, settings: { months: 6, showXAxisLabels: false, showLegend: false } },
                { id: 'assets-trend', type: OverviewWidgetType.NetAssetsTrend, x: 6, y: 0, w: 6, h: 6, settings: { months: 12, showXAxisLabels: false, showLegend: false } },
                { id: 'default-trend', type: OverviewWidgetType.NetAssetsTrend, x: 0, y: 6, w: 6, h: 6, settings: { months: 12 } }
            ]
        });

        expect(layout.widgets).toHaveLength(6);
        expect(layout.widgets[0]).toMatchObject({ id: 'income-trend', type: OverviewWidgetType.IncomeExpenseTrend, x: 0, y: 0, w: 6, h: 6, settings: { months: 6, showXAxisLabels: false, showLegend: false } });
        expect(layout.widgets[1]).toMatchObject({ id: 'assets-trend', type: OverviewWidgetType.NetAssetsTrend, x: 6, y: 0, w: 6, h: 6, settings: { months: 12, showXAxisLabels: false, showLegend: false } });
        expect(layout.widgets[2]).toMatchObject({ id: 'one', type: OverviewWidgetType.PeriodIncomeExpense, x: 0, y: 6, w: 2, h: 3, settings: { dateRange: DateRange.Today.type } });
        expect(layout.widgets[3]).toMatchObject({ id: 'accounts', type: OverviewWidgetType.AccountBalanceList, x: 4, y: 6, w: 4, h: 6, settings: { accountIds: ['1', '2', '2'], itemCount: 10, sortBy: 'balance' } });
        expect(layout.widgets[3]?.settings).not.toHaveProperty('accountCategories');
        expect(layout.widgets[4]).toMatchObject({ id: 'ranking', type: OverviewWidgetType.ExpenseCategoryRanking, x: 0, y: 9, w: 4, h: 6, settings: { dateRange: DateRange.ThisMonth.type, categoryLevel: 'primary', itemCount: 3 } });
        expect(layout.widgets[5]).toMatchObject({ id: 'default-trend', type: OverviewWidgetType.NetAssetsTrend, x: 0, y: 15, w: 6, h: 6, settings: { months: 12, showXAxisLabels: true, showLegend: true } });
    });

    test('allows repeated widget types and removes duplicate ids', () => {
        const layout = normalizeDesktopOverviewLayout({
            widgets: [
                { id: 'one', type: OverviewWidgetType.PeriodIncomeExpense, x: 0, y: 0, w: 3, h: 3 },
                { id: 'two', type: OverviewWidgetType.PeriodIncomeExpense, x: 3, y: 0, w: 3, h: 3 },
                { id: 'two', type: OverviewWidgetType.AssetSummary, x: 6, y: 0, w: 6, h: 3 }
            ]
        });

        expect(layout.widgets).toHaveLength(2);
        expect(layout.widgets.every(widget => widget.type === OverviewWidgetType.PeriodIncomeExpense)).toBe(true);
    });

    test('finds first available position', () => {
        const position = findDesktopOverviewWidgetPosition([
            { id: 'one', type: OverviewWidgetType.AssetSummary, x: 0, y: 0, w: 12, h: 3, settings: {} }
        ], 4, 3);
        expect(position).toEqual({ x: 0, y: 3 });
    });

    test('places a duplicated widget on the right when possible, otherwise below', () => {
        const source = { id: 'source', type: OverviewWidgetType.AssetSummary, x: 0, y: 0, w: 4, h: 3, settings: {} };

        expect(findDesktopOverviewWidgetDuplicatePosition([source], source)).toEqual({ x: 4, y: 0 });

        const rightWidget = { id: 'right', type: OverviewWidgetType.AssetSummary, x: 4, y: 0, w: 4, h: 3, settings: {} };
        expect(findDesktopOverviewWidgetDuplicatePosition([source, rightWidget], source)).toEqual({ x: 0, y: 3 });

        const rightEdgeWidget = { ...source, x: 8 };
        expect(findDesktopOverviewWidgetDuplicatePosition([rightEdgeWidget], rightEdgeWidget)).toEqual({ x: 8, y: 3 });
    });

    test('round trips serialized layout', () => {
        const json = serializeDesktopOverviewLayout(DEFAULT_DESKTOP_OVERVIEW_LAYOUT, true);
        expect(serializeDesktopOverviewLayout(parseDesktopOverviewLayout(json))).toBe(serializeDesktopOverviewLayout(DEFAULT_DESKTOP_OVERVIEW_LAYOUT));
    });

    test('empty setting uses default layout', () => {
        const layout = parseDesktopOverviewLayout('');
        expect(isDefaultDesktopOverviewLayout(layout)).toBe(true);
        expect(layout).not.toBe(DEFAULT_DESKTOP_OVERVIEW_LAYOUT);
    });
});

describe('mobile overview layout', () => {
    test('keeps the single-column order and ignores duplicate widgets', () => {
        const layout = normalizeMobileOverviewLayout({
            widgets: [
                { id: 'period', type: OverviewWidgetType.PeriodIncomeExpense, settings: { invalid: true } },
                { id: 'asset-summary', type: OverviewWidgetType.AssetSummary },
                { id: 'accounts', type: OverviewWidgetType.AccountBalanceList },
                { id: 'month', type: OverviewWidgetType.CurrentMonthOverview },
                { id: 'period', type: OverviewWidgetType.CurrentMonthOverview }
            ]
        });

        expect(layout.widgets).toEqual([
            {
                id: 'period',
                type: OverviewWidgetType.PeriodIncomeExpense,
                settings: { dateRanges: [DateRange.Today.type, DateRange.ThisWeek.type, DateRange.ThisMonth.type, DateRange.ThisYear.type] }
            },
            {
                id: 'asset-summary',
                type: OverviewWidgetType.AssetSummary,
                settings: { height: 3, lightBackgroundColor: 'dcf0f4', darkBackgroundColor: '202024' }
            },
            {
                id: 'accounts',
                type: OverviewWidgetType.AccountBalanceList,
                settings: { accountIds: [], itemCount: 4, showTitle: false, sortBy: 'displayOrder', alwaysShowAmount: false, showAvailableCreditForCreditCard: false }
            },
            {
                id: 'month',
                type: OverviewWidgetType.CurrentMonthOverview,
                settings: { height: 3, lightBackgroundColor: 'dcf0f4', darkBackgroundColor: '202024' }
            }
        ]);
    });

    test('normalizes mobile widget settings', () => {
        const layout = normalizeMobileOverviewLayout({
            widgets: [
                { id: 'small-month', type: OverviewWidgetType.CurrentMonthOverview, settings: { height: 1, lightBackgroundColor: '112233', darkBackgroundColor: 'abcdef' } },
                { id: 'invalid-month', type: OverviewWidgetType.CurrentMonthOverview, settings: { height: 99, lightBackgroundColor: 'invalid', darkBackgroundColor: '#ffffff' } },
                { id: 'selected-periods', type: OverviewWidgetType.PeriodIncomeExpense, settings: { dateRanges: [DateRange.ThisYear.type, DateRange.Today.type] } },
                { id: 'empty-periods', type: OverviewWidgetType.PeriodIncomeExpense, settings: { dateRanges: [] } }
            ]
        });

        expect(layout.widgets[0]?.settings).toEqual({ height: 1, lightBackgroundColor: '112233', darkBackgroundColor: 'abcdef' });
        expect(layout.widgets[1]?.settings).toEqual({ height: 3, lightBackgroundColor: 'dcf0f4', darkBackgroundColor: '202024' });
        expect(layout.widgets[2]?.settings).toEqual({ dateRanges: [DateRange.ThisYear.type, DateRange.Today.type] });
        expect(layout.widgets[3]?.settings).toEqual({ dateRanges: [DateRange.Today.type, DateRange.ThisWeek.type, DateRange.ThisMonth.type, DateRange.ThisYear.type] });
    });

    test('round trips layout and collects registered data requirements', () => {
        const json = serializeMobileOverviewLayout(DEFAULT_MOBILE_OVERVIEW_LAYOUT, true);
        const layout = parseMobileOverviewLayout(json);

        expect(serializeMobileOverviewLayout(layout)).toBe(serializeMobileOverviewLayout(DEFAULT_MOBILE_OVERVIEW_LAYOUT));
        expect(getOverviewDataRequirements(layout, MOBILE_OVERVIEW_WIDGET_DEFINITIONS)).toEqual({
            [OverviewWidgetDataRequirement.Accounts]: true,
            [OverviewWidgetDataRequirement.TransactionOverview]: true,
            [OverviewWidgetDataRequirement.TransactionCategories]: true,
            [OverviewWidgetDataRequirement.CategoryLimitStatus]: true,
            [OverviewWidgetDataRequirement.SafeToSpend]: true,
            [OverviewWidgetDataRequirement.DailyInsights]: true
        });
    });

    test('empty setting uses a cloned default layout', () => {
        const layout = parseMobileOverviewLayout('');

        expect(isDefaultMobileOverviewLayout(layout)).toBe(true);
        expect(layout).not.toBe(DEFAULT_MOBILE_OVERVIEW_LAYOUT);
        expect(layout.widgets).not.toBe(DEFAULT_MOBILE_OVERVIEW_LAYOUT.widgets);
    });
});

describe('withDailyInsightsWidget', () => {
    const customDesktop = {
        widgets: [
            { id: 'a', type: OverviewWidgetType.SafeToSpend, x: 0, y: 0, w: 6, h: 3, settings: {} },
            { id: 'b', type: OverviewWidgetType.CategoryLimits, x: 6, y: 1, w: 6, h: 3, settings: {} }
        ]
    };

    test('desktop injects the widget on top and shifts the others down', () => {
        const result = withDailyInsightsWidgetDesktop(customDesktop as never, false);
        expect(result.widgets[0]).toMatchObject({ type: OverviewWidgetType.DailyInsights, x: 0, y: 0, w: 12, h: 2 });
        expect(result.widgets.slice(1).map(w => w.y)).toEqual([2, 3]);
        expect(customDesktop.widgets[0]!.y).toBe(0);
    });

    test('desktop leaves default, opted out and already containing layouts alone', () => {
        expect(withDailyInsightsWidgetDesktop(DEFAULT_DESKTOP_OVERVIEW_LAYOUT, false)).toBe(DEFAULT_DESKTOP_OVERVIEW_LAYOUT);
        expect(withDailyInsightsWidgetDesktop(customDesktop as never, true)).toBe(customDesktop);
        const injected = withDailyInsightsWidgetDesktop(customDesktop as never, false);
        expect(withDailyInsightsWidgetDesktop(injected, false)).toBe(injected);
    });

    const customMobile = {
        widgets: [{ id: 'a', type: OverviewWidgetType.SafeToSpend, settings: {} }]
    };

    test('mobile injects the widget at the start', () => {
        const result = withDailyInsightsWidgetMobile(customMobile as never, false);
        expect(result.widgets.map(w => w.type)).toEqual([OverviewWidgetType.DailyInsights, OverviewWidgetType.SafeToSpend]);
        expect(customMobile.widgets).toHaveLength(1);
    });

    test('mobile leaves default, opted out and already containing layouts alone', () => {
        expect(withDailyInsightsWidgetMobile(DEFAULT_MOBILE_OVERVIEW_LAYOUT, false)).toBe(DEFAULT_MOBILE_OVERVIEW_LAYOUT);
        expect(withDailyInsightsWidgetMobile(customMobile as never, true)).toBe(customMobile);
        const injected = withDailyInsightsWidgetMobile(customMobile as never, false);
        expect(withDailyInsightsWidgetMobile(injected, false)).toBe(injected);
    });
});

describe('daily insights opt-out flags', () => {
    test('desktop and mobile keep separate flags', () => {
        const without = { widgets: [] };
        setDailyInsightsOptOut(without, 'desktop');
        expect(isDailyInsightsOptedOut('desktop')).toBe(true);
        expect(isDailyInsightsOptedOut('mobile')).toBe(false);
        setDailyInsightsOptOut({ widgets: [{ type: OverviewWidgetType.DailyInsights }] } as never, 'desktop');
        expect(isDailyInsightsOptedOut('desktop')).toBe(false);
    });
});
