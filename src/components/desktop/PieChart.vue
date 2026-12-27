<template>
    <v-chart autoresize class="pie-chart-container" :class="{ 'transition-in': skeleton }"
             :option="chartOptions" :update-options="{ notMerge: true }"
             @click="clickItem" @legendselectchanged="onLegendSelectChanged" />
</template>

<script setup lang="ts">
import { ref, computed } from 'vue';
import { useTheme } from 'vuetify';

import { useI18n } from '@/locales/helpers.ts';

import { useSettingsStore } from '@/stores/setting.ts';

import type { ECElementEvent } from 'echarts/core';
import type { CallbackDataParams } from 'echarts/types/dist/shared';

import { type CommonPieChartDataItem, type CommonPieChartProps, usePieChartBase } from '@/components/base/PieChartBase.ts'

import { itemAndIndex } from '@/core/base.ts';
import type { BigDecimal } from '@/core/numeral.ts';
import type { ColorStyleValue } from '@/core/color.ts';
import { ThemeType } from '@/core/theme.ts';

import { getChartFontFamily, getChartPalette } from '@/lib/ui/chart.ts';
import { getObjectOwnFieldCount } from '@/lib/common.ts';
import { BIG_DECIMAL_ZERO, parseBigDecimal } from '@/lib/numeral.ts';

type PieChartStyleType = 'pie' | 'donut' | 'nightingaleRose';

interface DesktopPieChartDataItem extends CommonPieChartDataItem {
    itemStyle: {
        color: ColorStyleValue;
    };
    selected: boolean;
}

interface DesktopPieChartProps extends CommonPieChartProps {
    styleType?: PieChartStyleType;
}

const props = defineProps<DesktopPieChartProps>();

const emit = defineEmits<{
    (e: 'click', value: Record<string, unknown>): void;
}>();

const theme = useTheme();
const { tt, formatChartValueToLocalizedNumerals, formatPercentToLocalizedNumerals } = useI18n();
const settingsStore = useSettingsStore();

const { selectedIndex, validItems, allItemsMap } = usePieChartBase(props);

const selectedLegends = ref<Record<string, boolean>>({});

const isDarkMode = computed<boolean>(() => theme.global.name.value === ThemeType.Dark);

const seriesRadius = computed<[number | string, string]>(() => {
    if (props.styleType === 'donut') {
        return ['40%', '75%'];
    }

    return [0, '75%'];
});

// The four largest slices and "Others", in the direction's colors unless the user chose their own.
const slices = computed<CommonPieChartDataItem[]>(() => {
    const palette = getChartPalette(isDarkMode.value);
    const customColors = !!settingsStore.appSettings.chartColors;
    const bySize = [ ...validItems.value ].sort((a, b) => b.value - a.value);
    const grouped = bySize.length > palette.slices.length + 1;
    const largest = grouped ? bySize.slice(0, palette.slices.length) : bySize;
    const ret: CommonPieChartDataItem[] = validItems.value.filter(item => largest.includes(item)).map(item => ({
        ...item,
        color: customColors ? item.color : ((palette.slices[bySize.indexOf(item)] ?? palette.otherSlice) as ColorStyleValue)
    }));

    if (grouped) {
        const rest = bySize.slice(palette.slices.length);
        const value = rest.reduce((sum, item) => sum + item.value, 0);
        const percent = rest.reduce((sum, item) => sum + item.percent, 0);
        const originalValue = rest.reduce((sum, item) => sum.add(parseBigDecimal(item.originalValue)), BIG_DECIMAL_ZERO);
        const name = tt('Others');

        ret.push({
            id: name,
            name: name,
            displayName: name,
            value: value,
            originalValue: originalValue.toString(),
            displayValue: formatChartValueToLocalizedNumerals(originalValue, props.valueType, props.defaultCurrency),
            percent: percent,
            paintPercent: rest.reduce((sum, item) => sum + item.paintPercent, 0),
            displayPercent: formatPercentToLocalizedNumerals(percent, 2, '<0.01'),
            color: palette.otherSlice as ColorStyleValue
        } as CommonPieChartDataItem);
    }

    return ret;
});

const seriesData = computed<DesktopPieChartDataItem[]>(() => {
    const ret: DesktopPieChartDataItem[] = [];

    for (const item of slices.value) {
        ret.push({
            ...item,
            itemStyle: {
                color: item.color,
            },
            selected: true
        });
    }

    return ret;
});

const hasUnselectedItem = computed<boolean>(() => {
    for (const item of slices.value) {
        if (getObjectOwnFieldCount(selectedLegends.value) && !selectedLegends.value[item.id]) {
            return true;
        }
    }

    return false;
});

const firstItemAndHalfCurrentItemTotalPercent = computed<number>(() => {
    let totalValue: BigDecimal = BIG_DECIMAL_ZERO;
    let firstValue: string | null = null;
    let firstToCurrentTotalValue: BigDecimal = BIG_DECIMAL_ZERO;

    for (const [item, index] of itemAndIndex(slices.value)) {
        if (getObjectOwnFieldCount(selectedLegends.value) && !selectedLegends.value[item.id]) {
            continue;
        }

        if (firstValue === null) {
            firstValue = item.originalValue;
        }

        let positiveValue: BigDecimal = parseBigDecimal(item.value);

        if (positiveValue.isNegative()) {
            positiveValue = BIG_DECIMAL_ZERO;
        }

        if (firstValue !== null) {
            if (index < selectedIndex.value) {
                firstToCurrentTotalValue = firstToCurrentTotalValue.add(positiveValue);
            } else if (index === selectedIndex.value) {
                firstToCurrentTotalValue = firstToCurrentTotalValue.add(positiveValue.divide(2));
            }
        }

        totalValue = totalValue.add(positiveValue);
    }

    if (firstToCurrentTotalValue && totalValue.isPositive()) {
        return firstToCurrentTotalValue.divide(totalValue).toDoubleNumber();
    } else {
        return 0;
    }
});

const chartOptions = computed<object>(() => {
    return {
        textStyle: {
            fontFamily: getChartFontFamily()
        },
        tooltip: {
            trigger: 'item',
            backgroundColor: isDarkMode.value ? '#333' : '#fff',
            borderColor: isDarkMode.value ? '#333' : '#fff',
            textStyle: {
                color: isDarkMode.value ? '#eee' : '#333'
            },
            formatter: (params: CallbackDataParams) => {
                const dataItem = params.data as DesktopPieChartDataItem;
                let percent = dataItem.displayPercent;

                if (hasUnselectedItem.value) {
                    percent = params.percent + '%';
                }

                let tooltip = `<div><span class="chart-pointer" style="background-color: ${params.color}"></span>`;

                if (dataItem.displayName) {
                    tooltip += `<div class="d-inline-flex">${dataItem.displayName}</div><br/>`;
                }

                const showValue = props.showValue;
                const showPercent = props.showPercent && dataItem.value > 0;

                if (showValue && showPercent) {
                    tooltip += `<div class="d-inline-flex"><span>${dataItem.displayValue}</span><span class="ms-1">(${percent})</span></div>`;
                } else if (showValue && !showPercent) {
                    tooltip += `<div class="d-inline-flex">${dataItem.displayValue}</div>`;
                } else if (!showValue && showPercent) {
                    tooltip += `<div class="d-inline-flex">${percent}</div>`;
                }

                tooltip += '</div>';

                return tooltip;
            }
        },
        legend: {
            orient: 'horizontal',
            type: 'scroll',
            top: 0,
            data: slices.value.map(item => item.name),
            selected: selectedLegends.value,
            textStyle: {
                color: isDarkMode.value ? '#eee' : '#333'
            },
            formatter: (id: string) => allItemsMap.value[id]?.name ?? id
        },
        series: [
            {
                type: 'pie',
                data: seriesData.value,
                top: 50,
                startAngle: -90 + firstItemAndHalfCurrentItemTotalPercent.value * 360,
                radius: seriesRadius.value,
                roseType: props.styleType === 'nightingaleRose' ? 'radius' : undefined,
                itemStyle: {
                    borderWidth: 2,
                    borderColor: theme.current.value.colors.surface
                },
                emphasis: {
                    itemStyle: {
                        shadowBlur: 10,
                        shadowOffsetX: 0,
                        shadowColor: 'rgba(0, 0, 0, 0.5)',
                    }
                },
                label: {
                    color: isDarkMode.value ? '#eee' : '#333',
                    formatter: (params: CallbackDataParams) => {
                        const dataItem = params.data as DesktopPieChartDataItem;
                        return dataItem ? dataItem.displayName : '';
                    }
                },
                animation: !props.skeleton && !window.matchMedia('(prefers-reduced-motion: reduce)').matches
            }
        ],
        media: [
            {
                query: {
                    minWidth: 600,
                },
                option: {
                    legend: {
                        orient: 'vertical',
                        left: 'left'
                    },
                    series: [
                        {
                            type: 'pie',
                            top: 0
                        }
                    ]
                },
            }
        ]
    };
});

function clickItem(e: ECElementEvent): void {
    if (!props.enableClickItem || e.componentType !== 'series' || e.seriesType !=='pie') {
        return;
    }

    if (e.event && e.event.target && e.event.target.currentStates && e.event.target.currentStates[0] && e.event.target.currentStates[0] === 'emphasis') {
        selectedIndex.value = e.dataIndex;
        return;
    }

    if (!e.data) {
        return;
    }

    const data = e.data as object;

    if ('sourceItem' in data) {
        emit('click', data.sourceItem as Record<string, unknown>);
    }
}

function onLegendSelectChanged(e: { selected: Record<string, boolean> }): void {
    selectedLegends.value = e.selected;
    const selectedItem = slices.value[selectedIndex.value];

    if (!selectedItem || !selectedLegends.value[selectedItem.id]) {
        let newSelectedIndex = 0;

        for (const [item, index] of itemAndIndex(slices.value)) {
            if (selectedLegends.value[item.id]) {
                newSelectedIndex = index;
                break;
            }
        }

        selectedIndex.value = newSelectedIndex;
    }
}
</script>

<style scoped>
.pie-chart-container {
    width: 100%;
    height: 460px;
}

@media (min-width: 600px) {
    .pie-chart-container {
        height: 660px;
    }
}

.pie-chart-container.transition-in {
    animation: pie-chart-skeleton-fade-in 2s 1;
}

@keyframes pie-chart-skeleton-fade-in {
    0% {
        opacity: 0;
    }
    20% {
        opacity: 0;
    }
    100% {
        opacity: 1;
    }
}
</style>
