import { describe, expect, test } from 'vitest';

import { MOBILE_SCREEN_HELP, SCREEN_HELP, WIDGET_HELP, getScreenHelp } from '../screen_help.ts';
import { MENU_SECTIONS } from '../menu_sections.ts';

import { DESKTOP_OVERVIEW_WIDGET_DEFINITIONS, MOBILE_OVERVIEW_WIDGET_DEFINITIONS } from '@/consts/overview_layout.ts';
import { OverviewWidgetType } from '@/core/overview_layout.ts';

import en from '@/locales/en.json';
import ptBR from '@/locales/pt_BR.json';
import router from '../../router/desktop.ts?raw';
import mobileRouter from '../../router/mobile.ts?raw';

const mobilePages = import.meta.glob<string>('../../views/mobile/**/*Page.vue', { query: '?raw', import: 'default', eager: true });

// "Guardar" and "Menu" are being rebuilt; their "i" comes with the new screens (#483)
const PHONE_LATER = ['/finance', '/finance/goals', '/finance/savings', '/settings'];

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

    test('every screen of the phone has its "i"', () => {
        const routes = [...mobileRouter.matchAll(/path: '(\/[^']*)'/g)].map(match => match[1]!);
        expect(routes.filter(path => !WITHOUT_HELP.includes(path) && !PHONE_LATER.includes(path) && !MOBILE_SCREEN_HELP[path])).toEqual([]);

        const imports = new Map([...mobileRouter.matchAll(/^import (\w+) from '@\/(views\/mobile\/[^']+)';/gm)].map(match => [match[1]!, match[2]!]));
        const screens = [...mobileRouter.matchAll(/path: '(\/[^']*)',\s*async: asyncResolve\((\w+)\)/g)]
            .filter(match => MOBILE_SCREEN_HELP[match[1]!]);
        expect(screens.length).toBeGreaterThan(40);
        expect(screens.filter(match => !mobilePages[`../../${imports.get(match[2]!)}`]?.includes('<screen-help'))
            .map(match => match[1])).toEqual([]);
    });

    test('every home block has its "i"', () => {
        const types = Object.keys({ ...DESKTOP_OVERVIEW_WIDGET_DEFINITIONS, ...MOBILE_OVERVIEW_WIDGET_DEFINITIONS }) as OverviewWidgetType[];
        expect(types.filter(type => type !== OverviewWidgetType.AddTransactionButton && !WIDGET_HELP[type])).toEqual([]);
    });

    test('every text exists in Portuguese and English', () => {
        const screens = [...Object.values(SCREEN_HELP), ...Object.values(MOBILE_SCREEN_HELP)];
        const keys = [...screens.map(help => help.text), ...Object.values(WIDGET_HELP)];
        expect(keys.filter(key => !has(ptBR, key!) || !has(en, key!))).toEqual([]);
        // a title in English is its own key; the Portuguese file has to translate it
        expect(screens.filter(help => !has(ptBR, help.title)).map(help => help.title)).toEqual([]);
    });
});
