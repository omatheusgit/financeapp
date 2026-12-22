import type { ColorValue, ColorStyleValue } from '@/core/color.ts';

const defaultColor: ColorValue = '000000';

export const DEFAULT_ICON_COLOR: ColorValue = defaultColor;
export const DEFAULT_ACCOUNT_COLOR: ColorValue = defaultColor;
export const DEFAULT_CATEGORY_COLOR: ColorValue = defaultColor;

// Accounts without a chosen color use the 3-tone harmonic palette (petrol, slate, amber)
export const AUTO_ACCOUNT_COLORS: ColorValue[] = ['0b7a8f', '3d5a6c', 'f2b134'];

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

// Cohesive chart palette built strictly from the 3 harmonic hues (petrol, slate, amber)
export const DEFAULT_CHART_COLORS: ColorValue[] = [
    '0b7a8f',
    '3d5a6c',
    'f2b134',
    '4cc3d9',
    '5c7c90',
    'd99a1e',
    '085d6e',
    '7b97a8',
    'f7c96b',
    '248fa3'
];
