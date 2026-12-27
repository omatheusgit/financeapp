import { describe, expect, test } from 'vitest';

import { SCREEN_HELP, WIDGET_HELP, getScreenHelp } from '../screen_help.ts';
import { MENU_SECTIONS } from '../menu_sections.ts';

import { DESKTOP_OVERVIEW_WIDGET_DEFINITIONS } from '@/consts/overview_layout.ts';
import { OverviewWidgetType } from '@/core/overview_layout.ts';

import en from '@/locales/en.json';
import ptBR from '@/locales/pt_BR.json';
import router from '../../router/desktop.ts?raw';

// screens with no menu behind them
const WITHOUT_HELP = ['/login', '/unlock', '/signup', '/verify_email', '/forgetpassword', '/resetpassword', '/oauth2_callback'];

function has(locale: object, key: string): boolean {
    const flat = locale as Record<string, unknown>;
    return typeof flat[key] === 'string';
}

describe('screen help', () => {
    test('every screen of the computer has its "i"', () => {
        const routes = [...router.matchAll(/path: '([^']+)'/g)].map(match => match[1]!);
        expect(routes.filter(path => !WITHOUT_HELP.includes(path) && !SCREEN_HELP[path])).toEqual([]);
        expect(MENU_SECTIONS.flatMap(section => section.tabs)
            .filter(tab => !getScreenHelp(tab.path, tab.pageType))).toEqual([]);
    });

    test('every home block has its "i"', () => {
        const types = Object.keys(DESKTOP_OVERVIEW_WIDGET_DEFINITIONS) as OverviewWidgetType[];
        expect(types.filter(type => type !== OverviewWidgetType.AddTransactionButton && !WIDGET_HELP[type])).toEqual([]);
    });

    test('every text exists in Portuguese and English', () => {
        const keys = [...Object.values(SCREEN_HELP).map(help => help.text), ...Object.values(WIDGET_HELP)];
        expect(keys.filter(key => !has(ptBR, key!) || !has(en, key!))).toEqual([]);
    });
});
