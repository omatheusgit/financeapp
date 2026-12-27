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
    income: '#2f4cc0',
    expense: '#a9b2d8',
    overspent: '#f2b134',
    single: '#2f4cc0',
    account: '#27306b',
    leftOver: '#22389a',
    grid: '#e4e2ea',
    text: '#1b1a2e',
    secondaryText: '#62607a',
    slices: ['#22389a', '#2f4cc0', '#5a72d0', '#9fadde'],
    otherSlice: '#cfd2e0'
};

const darkPalette: ChartPalette = {
    income: '#9db0ff',
    expense: '#6d77a8',
    overspent: '#f2b134',
    single: '#9db0ff',
    account: '#414a8c',
    leftOver: '#c7d2ff',
    grid: '#2a2a2f',
    text: '#f2f2f3',
    secondaryText: '#a3adb3',
    slices: ['#9db0ff', '#7f92e6', '#5c6fc0', '#434f8f'],
    otherSlice: '#414a8c'
};

export function getChartPalette(isDarkMode: boolean | undefined): ChartPalette {
    return isDarkMode ? darkPalette : lightPalette;
}

// ECharts does not inherit the page font, so every chart passes it in `textStyle.fontFamily`.
export function getChartFontFamily(): string {
    return getComputedStyle(document.documentElement).getPropertyValue('--ebk-font-family').trim() || 'sans-serif';
}
