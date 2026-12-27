import type { ColorValue, ColorStyleValue } from '@/core/color.ts';

const defaultColor: ColorValue = '000000';

export const DEFAULT_ICON_COLOR: ColorValue = defaultColor;
export const DEFAULT_ACCOUNT_COLOR: ColorValue = defaultColor;
export const DEFAULT_CATEGORY_COLOR: ColorValue = defaultColor;

// Accounts without a chosen color use blue or navy; amber is below 3:1 on white.
export const AUTO_ACCOUNT_COLORS: ColorValue[] = ['2f4cc0', '27306b'];

export const DEFAULT_COLOR_STYLE_VARIABLE: ColorStyleValue = 'var(--ebk-icon-default-color)';

const allAvailableColors: ColorValue[] = [
    '2f4cc0', // petrol (primary 50%)
    '27306b', // slate (secondary 30%)
    'f2b134', // amber (accent 20%)
    '22389a', // deep petrol
    '9db0ff', // light petrol
    '414a8c', // medium slate
    '648296', // soft slate
    'd99a1e', // deep amber
    '1b1a2e', // ink
    '8e8e93', // neutral gray
    'c62a2f', // semantic red
    '047857', // semantic green
];

export const ALL_ACCOUNT_COLORS: ColorValue[] = allAvailableColors;
export const ALL_CATEGORY_COLORS: ColorValue[] = allAvailableColors;

export const DEFAULT_MOBILE_OVERVIEW_WIDGET_LIGHT_BACKGROUND_COLOR: ColorValue = 'dcf0f4';
export const DEFAULT_MOBILE_OVERVIEW_WIDGET_DARK_BACKGROUND_COLOR: ColorValue = '242424';
export const DEFAULT_MOBILE_ADD_TRANSACTION_BUTTON_BACKGROUND_COLOR: ColorValue = '2f4cc0';

// Petrol and slate only: amber is kept for warnings (docs/design/direcao-visual.md, item 2).
export const DEFAULT_CHART_COLORS: ColorValue[] = [
    '2f4cc0',
    'a9b2d8',
    '22389a',
    '5a72d0',
    '27306b',
    '9fadde',
    '5c7c90',
    'cfd2e0',
    '248fa3',
    '7b97a8'
];
