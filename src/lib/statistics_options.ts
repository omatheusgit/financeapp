// Chart options inherited from ezBookkeeping that "Gráficos" no longer offers. The types still
// exist, so a saved setting or an old link keeps working. Kept directly under src/lib so
// vite.config.ts puts it in the shared 'common' chunk.

import { CategoricalChartType, ChartDataType, ChartDateAggregationType, TrendChartType } from '@/core/statistics.ts';
import { DateRange } from '@/core/datetime.ts';

// near duplicates that count transfers, and the balance views that "Patrimônio" already has
const HIDDEN_CHART_DATA_TYPES: ChartDataType[] = [
    ChartDataType.OutflowsByAccount,
    ChartDataType.InflowsByAccount,
    ChartDataType.TotalOutflows,
    ChartDataType.TotalInflows,
    ChartDataType.NetCashFlow,
    ChartDataType.AccountTotalAssets,
    ChartDataType.AccountTotalLiabilities,
    ChartDataType.TotalAssetsByCurrency,
    ChartDataType.TotalLiabilitiesByCurrency
];

export function getOfferedChartDataTypes(analysisType?: number, withDesktopOnlyChart?: boolean): ChartDataType[] {
    return ChartDataType.values(analysisType, withDesktopOnlyChart).filter(item => !HIDDEN_CHART_DATA_TYPES.includes(item));
}

export function getOfferedCategoricalChartTypes(withDesktopOnlyChart: boolean): CategoricalChartType[] {
    return CategoricalChartType.values(withDesktopOnlyChart).filter(item => item !== CategoricalChartType.Radar);
}

export function getOfferedTrendChartTypes(): TrendChartType[] {
    return TrendChartType.values().filter(item => item !== TrendChartType.Bubble);
}

export function isOfferedDateAggregationType(type: number): boolean {
    return type !== ChartDateAggregationType.FiscalYear.type;
}

export function isOfferedDateRange(type: number): boolean {
    return type !== DateRange.ThisFiscalYear.type && type !== DateRange.LastFiscalYear.type;
}
