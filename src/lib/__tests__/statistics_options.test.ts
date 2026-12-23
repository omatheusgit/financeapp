import { describe, expect, test } from 'vitest';

import { ChartDataType, StatisticsAnalysisType } from '@/core/statistics.ts';
import { getOfferedCategoricalChartTypes, getOfferedChartDataTypes, getOfferedTrendChartTypes } from '@/lib/statistics_options.ts';

describe('options offered in the charts page', () => {
    test('leaves out near duplicates and balance views', () => {
        expect(getOfferedChartDataTypes(StatisticsAnalysisType.CategoricalAnalysis, true).map(item => item.name)).toEqual([
            'Overview',
            'Expense By Account',
            'Expense By Primary Category',
            'Expense By Secondary Category',
            'Income By Account',
            'Income By Primary Category',
            'Income By Secondary Category'
        ]);
        expect(getOfferedChartDataTypes(StatisticsAnalysisType.TrendAnalysis)).not.toContain(ChartDataType.NetCashFlow);
    });

    test('leaves out radar and bubble charts', () => {
        expect(getOfferedCategoricalChartTypes(true).map(item => item.name)).toEqual([ 'Pie Chart', 'Bar Chart' ]);
        expect(getOfferedTrendChartTypes().map(item => item.name)).toEqual([ 'Area Chart', 'Column Chart' ]);
    });
});
