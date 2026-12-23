import { describe, expect, test } from 'vitest';

import { type DesktopOverviewWidgetLayout, type OverviewLayoutBase, OverviewWidgetType, OverviewWidgetDataRequirement } from '@/core/overview_layout.ts';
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
    normalizeDesktopOverviewLayout,
    arrangeDesktopOverviewWidgets,
    moveDesktopOverviewWidget,
    isDefaultDesktopOverviewLayout,
    serializeDesktopOverviewLayout,
    parseDesktopOverviewLayout,
    isDefaultMobileOverviewLayout,
    normalizeMobileOverviewLayout,
    parseMobileOverviewLayout,
    serializeMobileOverviewLayout,
    isDailyInsightsOptedOut,
    setDailyInsightsOptOut,
    withDailyInsightsWidgetMobile
} from '../overview_layout.ts';

describe('desktop overview layout', () => {
    test('merges data requirements', () => {
        const requirements = getOverviewDataRequirements(normalizeDesktopOverviewLayout({
            widgets: [{ id: 'trend', type: OverviewWidgetType.IncomeExpenseTrend }]
        }), DESKTOP_OVERVIEW_WIDGET_DEFINITIONS);
        expect(!!requirements[OverviewWidgetDataRequirement.TransactionOverview]).toBe(true);
        expect(!!requirements[OverviewWidgetDataRequirement.TransactionOverviewLast12Months]).toBe(true);
        expect(!!requirements[OverviewWidgetDataRequirement.Accounts]).toBe(false);
    });

    test('gets the maximum transaction overview months required by widgets', () => {
        const sixMonthLayout = normalizeDesktopOverviewLayout({
            widgets: [{ id: 'trend', type: OverviewWidgetType.IncomeExpenseTrend, settings: { months: 6 } }]
        });
        expect(getOverviewTransactionOverviewMonths(sixMonthLayout)).toBe(6);

        const mixedLayout = {
            widgets: [
                { id: 'six-month-trend', type: OverviewWidgetType.IncomeExpenseTrend, settings: { months: 6 } },
                { id: 'twelve-month-trend', type: OverviewWidgetType.IncomeExpenseTrend, settings: { months: 12 } }
            ]
        };
        expect(getOverviewTransactionOverviewMonths(mixedLayout)).toBe(12);
    });

    test('gets maximum widget data ranges', () => {
        // read as it is: the progress and heatmap blocks now only live on the phone
        const layout: OverviewLayoutBase = {
            widgets: [
                { id: 'progress', type: OverviewWidgetType.CurrentMonthExpenseProgress, settings: {} },
                { id: 'recent', type: OverviewWidgetType.RecentTransactions, settings: { itemCount: 10 } },
                { id: 'worth', type: OverviewWidgetType.NetAssetsTrend, settings: { months: 12 } },
                { id: 'calendar', type: OverviewWidgetType.TransactionCalendarHeatmap, settings: { months: 6 } }
            ]
        };

        expect(getOverviewTransactionOverviewMonths(layout)).toBe(2);
        expect(getOverviewAssetTrendMonths(layout)).toBe(12);
        expect(getOverviewCalendarHeatmapMonths(layout)).toBe(6);
    });

    test('gets only the category statistic date types used by ranking widgets', () => {
        const layout = {
            widgets: [
                { id: 'month-ranking', type: OverviewWidgetType.ExpenseCategoryRanking, settings: { dateRange: DateRange.ThisMonth.type } },
                { id: 'year-ranking', type: OverviewWidgetType.ExpenseCategoryRanking, settings: { dateRange: DateRange.ThisYear.type } },
                { id: 'month-ranking-2', type: OverviewWidgetType.ExpenseCategoryRanking, settings: { dateRange: DateRange.ThisMonth.type } }
            ]
        };

        expect(getOverviewTransactionCategoryStatisticDateTypes(layout)).toEqual([DateRange.ThisMonth.type, DateRange.ThisYear.type]);
    });

    test('closes every row whatever the combination of sizes', () => {
        for (let length = 1; length <= 6; length++) {
            for (let mask = 0; mask < (1 << length); mask++) {
                const widgets = Array.from({ length }, (_, index) => ({
                    id: `${index}`,
                    type: OverviewWidgetType.AssetSummary,
                    size: ((mask >> index) & 1) ? 'wide' as const : 'normal' as const,
                    settings: {}
                }));
                const rows = arrangeDesktopOverviewWidgets(widgets);

                expect(rows.flat().map(item => item.widget.id)).toEqual(widgets.map(widget => widget.id));

                for (const row of rows) {
                    expect(row.reduce((sum, item) => sum + item.span, 0)).toBe(12);
                }
            }
        }
    });

    test('uses narrower grids on narrow windows without holes', () => {
        const widgets = ['a', 'b', 'c'].map(id => ({ id, type: OverviewWidgetType.AssetSummary, size: 'wide' as const, settings: {} }));

        for (const slots of [1, 2]) {
            for (const row of arrangeDesktopOverviewWidgets(widgets, slots)) {
                expect(row.reduce((sum, item) => sum + item.span, 0)).toBe(12);
            }
        }
    });

    test('splits a lone fourth block into two rows of two', () => {
        const widgets = ['a', 'b', 'c', 'd'].map(id => ({ id, type: OverviewWidgetType.AssetSummary, size: 'normal' as const, settings: {} }));
        expect(arrangeDesktopOverviewWidgets(widgets).map(row => row.map(item => item.span))).toEqual([[6, 6], [6, 6]]);
    });

    test('keeps every block through add, move and remove', () => {
        const make = (id: string) => ({ id, type: OverviewWidgetType.AssetSummary, size: 'normal' as const, settings: {} });
        let widgets: DesktopOverviewWidgetLayout[] = [make('a'), make('b'), make('c')];

        widgets = [...widgets, make('d')];
        widgets = moveDesktopOverviewWidget(widgets, 'd', 0);
        expect(widgets.map(widget => widget.id)).toEqual(['d', 'a', 'b', 'c']);

        widgets = moveDesktopOverviewWidget(widgets, 'd', 99);
        expect(widgets.map(widget => widget.id)).toEqual(['a', 'b', 'c', 'd']);

        widgets = moveDesktopOverviewWidget(widgets, 'a', -5);
        expect(widgets.map(widget => widget.id)).toEqual(['a', 'b', 'c', 'd']);
        expect(moveDesktopOverviewWidget(widgets, 'missing', 1)).toEqual(widgets);

        widgets = widgets.filter(widget => widget.id !== 'b');
        expect(arrangeDesktopOverviewWidgets(widgets).flat().map(item => item.widget.id)).toEqual(['a', 'c', 'd']);
    });

    test('migrates a saved x/y layout to order and size', () => {
        const layout = normalizeDesktopOverviewLayout({
            widgets: [
                { id: 'ranking', type: OverviewWidgetType.ExpenseCategoryRanking, x: 4, y: 3, w: 4, h: 6 },
                { id: 'trend', type: OverviewWidgetType.IncomeExpenseTrend, x: 0, y: 3, w: 8, h: 6 },
                { id: 'safe', type: OverviewWidgetType.SafeToSpend, x: 0, y: 0, w: 12, h: 3 },
                { id: 'insights', type: OverviewWidgetType.DailyInsights, x: 0, y: 0, w: 12, h: 2 }
            ]
        });

        expect(layout.widgets.map(widget => [widget.id, widget.size])).toEqual([['safe', 'normal'], ['trend', 'wide'], ['ranking', 'normal']]);
        expect(layout.widgets[0]).not.toHaveProperty('x');
    });

    test('keeps one block of each type and unique ids', () => {
        const layout = normalizeDesktopOverviewLayout({
            widgets: [
                { id: 'one', type: OverviewWidgetType.PeriodIncomeExpense },
                { id: 'two', type: OverviewWidgetType.PeriodIncomeExpense },
                { id: 'one', type: OverviewWidgetType.AssetSummary },
                { id: 'three', type: OverviewWidgetType.AssetSummary, size: 'wide' }
            ]
        });

        expect(layout.widgets.map(widget => widget.id)).toEqual(['one', 'three']);
    });

    test('normalizes widget settings and sizes', () => {
        const layout = normalizeDesktopOverviewLayout({
            widgets: [
                { id: 'one', type: OverviewWidgetType.PeriodIncomeExpense, size: 'wide', settings: { dateRange: 'invalid' } },
                { id: 'ranking', type: OverviewWidgetType.ExpenseCategoryRanking, settings: { dateRange: 'invalid', categoryLevel: 'invalid', itemCount: 100 } },
                { id: 'accounts', type: OverviewWidgetType.AccountBalanceList, settings: { accountIds: ['1', '2', 3, '2'], accountCategories: [1, 2, 3], itemCount: 10, sortBy: 'balance' } }
            ]
        });

        expect(layout.widgets[0]).toMatchObject({ type: OverviewWidgetType.TransactionCalendar, size: 'wide' });
        expect(layout.widgets[1]?.settings).toMatchObject({ dateRange: DateRange.ThisMonth.type, categoryLevel: 'primary', itemCount: 3 });
        expect(layout.widgets[2]?.settings).toMatchObject({ accountIds: ['1', '2', '2'], itemCount: 10, sortBy: 'balance' });
        expect(layout.widgets[2]?.settings).not.toHaveProperty('accountCategories');
    });

    test('replaces the blocks that left with their successors, never twice', () => {
        const layout = normalizeDesktopOverviewLayout({
            widgets: [
                { id: 'today', type: OverviewWidgetType.PeriodIncomeExpense },
                { id: 'heatmap', type: OverviewWidgetType.TransactionCalendarHeatmap },
                { id: 'december', type: OverviewWidgetType.CurrentMonthOverview },
                { id: 'progress', type: OverviewWidgetType.CurrentMonthExpenseProgress },
                { id: 'net', type: OverviewWidgetType.PeriodNetIncomeAndSavingsRate },
                { id: 'assets', type: OverviewWidgetType.AssetSummary },
                { id: 'trend', type: OverviewWidgetType.NetAssetsTrend }
            ]
        });

        expect(layout.widgets.map(widget => [widget.id, widget.type])).toEqual([
            ['today', OverviewWidgetType.TransactionCalendar],
            ['december', OverviewWidgetType.MonthSummary],
            ['assets', OverviewWidgetType.NetAssetsTrend]
        ]);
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
