import type { ColorValue, ColorStyleValue } from '@/core/color.ts';

const defaultColor: ColorValue = '000000';

export const DEFAULT_ICON_COLOR: ColorValue = defaultColor;
export const DEFAULT_ACCOUNT_COLOR: ColorValue = defaultColor;
export const DEFAULT_CATEGORY_COLOR: ColorValue = defaultColor;

// Accounts without a chosen color use the two-tone palette (petrol and slate; amber is below 3:1 on white)
export const AUTO_ACCOUNT_COLORS: ColorValue[] = ['0b7a8f', '3d5a6c'];

export const DEFAULT_COLOR_STYLE_VARIABLE: ColorStyleValue = 'var(--ebk-icon-default-color)';

const allAvailableColors: ColorValue[] = [
    '0b7a8f', // petrol (primary 50%)
    '3d5a6c', // slate (secondary 30%)
    'f2b134', // amber (accent 20%)
    '085d6e', // deep petrol
    '4cc3d9', // light petrol
    '4a6578', // medium slate
    '648296', // soft slate
    'd99a1e', // deep amber
    '16222a', // ink
    '8e8e93', // neutral gray
    'c62a2f', // semantic red
    '047857', // semantic green
];

export const ALL_ACCOUNT_COLORS: ColorValue[] = allAvailableColors;
export const ALL_CATEGORY_COLORS: ColorValue[] = allAvailableColors;

export const DEFAULT_MOBILE_OVERVIEW_WIDGET_LIGHT_BACKGROUND_COLOR: ColorValue = 'dcf0f4';
export const DEFAULT_MOBILE_OVERVIEW_WIDGET_DARK_BACKGROUND_COLOR: ColorValue = '202024';
export const DEFAULT_MOBILE_ADD_TRANSACTION_BUTTON_BACKGROUND_COLOR: ColorValue = '0b7a8f';

// Petrol and slate only: amber is kept for warnings (docs/design/direcao-visual.md, item 2).
export const DEFAULT_CHART_COLORS: ColorValue[] = [
    '0b7a8f',
    '8aa5b5',
    '085d6e',
    '3f9aab',
    '3d5a6c',
    '7fbcc8',
    '5c7c90',
    'c3ced5',
    '248fa3',
    '7b97a8'
];
