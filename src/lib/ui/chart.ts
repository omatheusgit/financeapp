// Chart colors and font of the desktop visual direction (docs/design/direcao-visual.md, item 2).

export interface ChartPalette {
    readonly income: string;
    readonly expense: string;
    readonly overspent: string;
    readonly single: string;
    readonly account: string;
    readonly leftOver: string;
    readonly grid: string;
    readonly text: string;
    readonly secondaryText: string;
    readonly slices: readonly string[];
    readonly otherSlice: string;
}

const lightPalette: ChartPalette = {
    income: '#0b7a8f',
    expense: '#8aa5b5',
    overspent: '#f2b134',
    single: '#0b7a8f',
    account: '#3d5a6c',
    leftOver: '#085d6e',
    grid: '#e4ecef',
    text: '#16222a',
    secondaryText: '#5a6b75',
    slices: ['#085d6e', '#0b7a8f', '#3f9aab', '#7fbcc8'],
    otherSlice: '#c3ced5'
};

const darkPalette: ChartPalette = {
    income: '#4cc3d9',
    expense: '#6b8798',
    overspent: '#f2b134',
    single: '#4cc3d9',
    account: '#4a6578',
    leftOver: '#9fe0ec',
    grid: '#2a2a2f',
    text: '#f2f2f3',
    secondaryText: '#a3adb3',
    slices: ['#4cc3d9', '#37a3b8', '#2a8497', '#1f5f6e'],
    otherSlice: '#4a6578'
};

export function getChartPalette(isDarkMode: boolean | undefined): ChartPalette {
    return isDarkMode ? darkPalette : lightPalette;
}

// ECharts does not inherit the page font, so every chart passes it in `textStyle.fontFamily`.
export function getChartFontFamily(): string {
    return getComputedStyle(document.documentElement).getPropertyValue('--ebk-font-family').trim() || 'sans-serif';
}
