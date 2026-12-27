// Marks pages for the motion in styles/mobile/base/_motion.scss.
import type Framework7 from 'framework7';
import type { Router } from 'framework7/types';

import { MENU_SECTIONS, getMobileTabs } from '@/lib/menu_sections.ts';

export type SlideDirection = 'forward' | 'back';

// The screens of the bottom bar, from left to right.
const BAR_PATHS = ['/', '/transaction/list', '/finance/goals', '/settings'];
// After this the screen is in place: what shows up later does not come in again.
const ENTRANCE_MILLISECONDS = 450;
const THEME_FADE_MILLISECONDS = 250;

// Which way the content slides between two screens of the bar or two tabs of a section.
// Null for any other pair, which keeps the usual page transition.
export function getSlideDirection(fromPath: string | undefined, toPath: string | undefined): SlideDirection | null {
    if (!fromPath || !toPath || fromPath === toPath) {
        return null;
    }

    const orders = [...MENU_SECTIONS.map(section => getMobileTabs(section).map(tab => tab.mobilePath || tab.path)), BAR_PATHS];

    for (const paths of orders) {
        // "Guardar" stays the bar item on its second tab
        const onBar = (path: string): string => paths === BAR_PATHS && path === '/finance/savings' ? '/finance/goals' : path;
        const from = paths.indexOf(onBar(fromPath));
        const to = paths.indexOf(onBar(toPath));

        if (from >= 0 && to >= 0) {
            return to > from ? 'forward' : 'back';
        }
    }

    return null;
}

export function setMotionEnabled(enabled: boolean): void {
    document.documentElement.classList.toggle('ebk-still', !enabled);
}

let themeFadeTimer: number | undefined;

export function fadeThemeChange(): void {
    window.clearTimeout(themeFadeTimer);
    document.documentElement.classList.add('ebk-theme-fade');
    themeFadeTimer = window.setTimeout(() => document.documentElement.classList.remove('ebk-theme-fade'), THEME_FADE_MILLISECONDS);
}

function markEntered(page: HTMLElement): void {
    page.setAttribute('data-ebk-entered', '');
    page.removeAttribute('data-ebk-slide');
}

export function setupMobileMotion(f7: Framework7): void {
    let slide: SlideDirection | null = null;

    f7.on('routeChange', (newRoute: Router.Route, previousRoute: Router.Route) => {
        slide = getSlideDirection(previousRoute?.path, newRoute?.path);
    });

    f7.on('pageInit', page => {
        const element = page.el as HTMLElement;

        // A page that Framework7 is already moving in does not slide a second time.
        if (slide && !element.classList.contains('page-next') && !element.classList.contains('page-previous')) {
            element.setAttribute('data-ebk-slide', slide);
        }

        slide = null;
        window.setTimeout(() => markEntered(element), ENTRANCE_MILLISECONDS);
    });

    // Coming back to a screen shows it as it was left.
    f7.on('pageBeforeOut', page => {
        const element = page.el as HTMLElement;
        element.setAttribute('data-ebk-left', '');
        markEntered(element);
    });
}
