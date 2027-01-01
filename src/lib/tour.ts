// The guided tour (issues #421, #422 and #475). Every screen has its own steps: they run one
// screen after the other ("see everything") or on the first visit of each one. A new function
// joins with one step below, the same `data-tour` value on the element and its text in the
// locales (docs/domain/screen-help.md).

// Raise it only when the tour changes enough to be worth recording again.
export const TOUR_VERSION = 1;

export type TourPlatform = 'desktop' | 'mobile';
export type TourOutcome = 'completed' | 'dismissed';

export interface TourStep {
    // `data-tour` values of the elements to highlight together; a step with none on screen is skipped
    targets: readonly string[];
    // locale key
    text: string;
}

export interface TourPage {
    // stored on the server once the screen was explained
    key: string;
    // locale key of the screen's name
    title: string;
    path: string;
    // where to go, when it is not the path alone
    link?: string;
    steps: readonly TourStep[];
}

export const TOUR_PAGES: Record<TourPlatform, readonly TourPage[]> = {
    desktop: [
        {
            key: 'home', title: 'Home', path: '/',
            steps: [
                { targets: ['safe-to-spend'], text: 'tour.step.safeToSpend' },
                { targets: ['add'], text: 'tour.step.add' },
                { targets: ['customize'], text: 'tour.step.customize' },
                { targets: ['menu-transactions'], text: 'tour.step.movements' },
                { targets: ['menu-bills'], text: 'tour.step.bills' },
                { targets: ['menu-limits', 'menu-goals'], text: 'tour.step.targets' }
            ]
        },
        {
            key: 'transactions', title: 'Transactions', path: '/transaction/list', link: '/transaction/list?pageType=0&dateType=7',
            steps: [
                { targets: ['section-tabs'], text: 'tour.step.transactionViews' },
                { targets: ['filters'], text: 'tour.step.filters' },
                { targets: ['import'], text: 'tour.step.importFile' }
            ]
        },
        {
            key: 'review', title: 'Review', path: '/finance/review',
            steps: [
                { targets: ['page-hint'], text: 'tour.step.review' }
            ]
        },
        {
            key: 'accounts', title: 'Banks and cards', path: '/account/list',
            steps: [
                { targets: ['new-account'], text: 'tour.step.newAccount' },
                { targets: ['current-balance'], text: 'tour.step.currentBalance' }
            ]
        },
        {
            key: 'net-worth', title: 'Net worth', path: '/finance/net-worth',
            steps: [
                { targets: ['summaries'], text: 'tour.step.netWorth' }
            ]
        },
        {
            key: 'bills', title: 'Bills and statements', path: '/finance/bills',
            steps: [
                { targets: ['page-hint'], text: 'tour.step.monthBills' },
                { targets: ['new'], text: 'tour.step.newBill' }
            ]
        },
        {
            key: 'installments', title: 'Installments', path: '/finance/installments',
            steps: [
                { targets: ['new'], text: 'tour.step.installments' }
            ]
        },
        {
            key: 'subscriptions', title: 'Subscriptions', path: '/finance/subscriptions',
            steps: [
                { targets: ['page-hint'], text: 'tour.step.subscriptions' }
            ]
        },
        {
            key: 'third-party', title: 'To receive back', path: '/finance/third-party',
            steps: [
                { targets: ['new'], text: 'tour.step.fiado' }
            ]
        },
        {
            key: 'limits', title: 'Limits', path: '/finance/limits',
            steps: [
                { targets: ['new'], text: 'tour.step.limits' }
            ]
        },
        {
            key: 'trips', title: 'Trips', path: '/finance/trips',
            steps: [
                { targets: ['new'], text: 'tour.step.trips' }
            ]
        },
        {
            key: 'goals', title: 'navSave', path: '/finance/goals',
            steps: [
                { targets: ['new'], text: 'tour.step.savePage' }
            ]
        },
        {
            key: 'investments', title: 'Investments', path: '/finance/investments',
            steps: [
                { targets: ['section-tabs'], text: 'tour.step.investmentViews' },
                { targets: ['new'], text: 'tour.step.newInvestment' },
                { targets: ['dividends-tab'], text: 'tour.step.dividends' },
                { targets: ['investment-evolution'], text: 'tour.step.investmentEvolution' }
            ]
        },
        {
            key: 'achievements', title: 'Achievements', path: '/finance/achievements',
            steps: [
                { targets: ['page-hint'], text: 'tour.step.achievements' }
            ]
        },
        {
            key: 'reports', title: 'Reports', path: '/finance/reports',
            steps: [
                { targets: ['page-title'], text: 'tour.step.reports' },
                { targets: ['report-scope'], text: 'tour.step.reportScope' },
                { targets: ['report-builder'], text: 'tour.step.reportBuilder' },
                { targets: ['compare'], text: 'tour.step.compare' }
            ]
        },
        {
            key: 'projection', title: 'Projection', path: '/finance/projection',
            steps: [
                { targets: ['page-hint'], text: 'tour.step.projection' }
            ]
        },
        {
            key: 'statistics', title: 'Statistics & Analysis', path: '/statistics/transaction',
            steps: [
                { targets: ['analysis'], text: 'tour.step.charts' }
            ]
        },
        {
            key: 'settings', title: 'Settings', path: '/settings/preferences',
            steps: [
                { targets: ['settings-menu'], text: 'tour.step.settings' }
            ]
        }
    ],
    // the other phone screens come with #476
    mobile: [
        {
            key: 'home', title: 'Home', path: '/',
            steps: [
                { targets: ['safe-to-spend'], text: 'tour.step.safeToSpend' },
                { targets: ['add'], text: 'tour.step.add' },
                { targets: ['tab-movements'], text: 'tour.step.movements' },
                { targets: ['tab-save'], text: 'tour.step.save' },
                { targets: ['tab-menu'], text: 'tour.step.menu' }
            ]
        },
        {
            key: 'transactions', title: 'Movements', path: '/transaction/list', link: '/transaction/list?root=1&pageType=0&dateType=7',
            steps: [
                { targets: ['section-tabs'], text: 'tour.step.transactionViews' },
                { targets: ['filters'], text: 'tour.step.filters' }
            ]
        },
        {
            key: 'review', title: 'Review', path: '/finance/review',
            steps: [
                { targets: ['page-hint'], text: 'tour.step.review' }
            ]
        },
        {
            key: 'accounts', title: 'Banks and cards', path: '/account/list',
            steps: [
                { targets: ['new-account'], text: 'tour.step.newAccount' },
                { targets: ['current-balance'], text: 'tour.step.currentBalance' }
            ]
        },
        {
            key: 'net-worth', title: 'Net worth', path: '/finance/net-worth',
            steps: [
                { targets: ['summaries'], text: 'tour.step.netWorth' }
            ]
        },
        {
            key: 'bills', title: 'Bills and statements', path: '/finance/bills',
            steps: [
                { targets: ['month'], text: 'tour.step.monthBillsPhone' },
                { targets: ['new'], text: 'tour.step.newBill' }
            ]
        },
        {
            key: 'installments', title: 'Installments', path: '/finance/installments',
            steps: [
                { targets: ['new'], text: 'tour.step.installments' }
            ]
        },
        {
            key: 'subscriptions', title: 'Subscriptions', path: '/finance/subscriptions',
            steps: [
                { targets: ['section-tabs'], text: 'tour.step.subscriptions' }
            ]
        },
        {
            key: 'third-party', title: 'To receive back', path: '/finance/third-party',
            steps: [
                { targets: ['new'], text: 'tour.step.fiado' }
            ]
        },
        {
            key: 'limits', title: 'Limits', path: '/finance/limits',
            steps: [
                { targets: ['new'], text: 'tour.step.limits' }
            ]
        },
        {
            key: 'trips', title: 'Trips', path: '/finance/trips',
            steps: [
                { targets: ['new'], text: 'tour.step.trips' }
            ]
        },
        {
            key: 'goals', title: 'navSave', path: '/finance/goals',
            steps: [
                { targets: ['new'], text: 'tour.step.savePage' }
            ]
        },
        {
            key: 'investments', title: 'Investments', path: '/finance/investments',
            steps: [
                { targets: ['section-tabs'], text: 'tour.step.investmentViews' },
                { targets: ['new'], text: 'tour.step.newInvestment' },
                { targets: ['dividends-tab'], text: 'tour.step.dividends' },
                { targets: ['investment-evolution'], text: 'tour.step.investmentEvolution' }
            ]
        },
        {
            key: 'achievements', title: 'Achievements', path: '/finance/achievements',
            steps: [
                { targets: ['page-hint'], text: 'tour.step.achievements' }
            ]
        },
        {
            key: 'reports', title: 'Reports', path: '/finance/reports',
            steps: [
                { targets: ['totals'], text: 'tour.step.reports' },
                { targets: ['report-scope'], text: 'tour.step.reportScope' },
                { targets: ['report-builder'], text: 'tour.step.reportBuilder' }
            ]
        },
        {
            key: 'projection', title: 'Projection', path: '/finance/projection',
            steps: [
                { targets: ['summaries'], text: 'tour.step.projection' }
            ]
        },
        {
            key: 'statistics', title: 'Statistics & Analysis', path: '/statistic/transaction',
            steps: [
                { targets: ['analysis'], text: 'tour.step.charts' }
            ]
        },
        {
            key: 'settings', title: 'Menu', path: '/settings',
            steps: [
                { targets: ['settings-menu'], text: 'tour.step.settings' }
            ]
        }
    ]
};

export function findTourPage(platform: TourPlatform, path: string): TourPage | undefined {
    const clean = path.split('?')[0]!.replace(/(.)\/$/, '$1');
    return TOUR_PAGES[platform].find(page => page.path === clean);
}

const HOLE_PADDING = 6;
const HOLE_EDGE = 2;

export const TOUR_END_TEXT: Record<TourPlatform, string> = {
    desktop: 'tour.end',
    mobile: 'tour.endMobile'
};

export interface TourRect {
    top: number;
    left: number;
    width: number;
    height: number;
}

export interface TourSize {
    width: number;
    height: number;
}

export interface TourPlacement {
    // a sheet takes the whole width, at the top or the bottom of the screen
    sheet: 'top' | 'bottom' | null;
    top: number;
    left: number;
}

// Screens shorter than this always get the sheet.
export const TOUR_SHORT_SCREEN = 600;

const GAP = 12;

export function unionRect(rects: readonly TourRect[]): TourRect | null {
    if (!rects.length) {
        return null;
    }

    const top = Math.min(...rects.map(rect => rect.top));
    const left = Math.min(...rects.map(rect => rect.left));
    const bottom = Math.max(...rects.map(rect => rect.top + rect.height));
    const right = Math.max(...rects.map(rect => rect.left + rect.width));

    return { top, left, width: right - left, height: bottom - top };
}

// Where the card goes so that it never covers the highlighted element: below, above, to the
// right or to the left of it, else a sheet on the far side of the screen.
// The frame around what a step shows: a little larger than it, and never cut by the edge of the screen.
export function tourHole(target: TourRect, viewport: TourSize): TourRect {
    const top = Math.max(HOLE_EDGE, target.top - HOLE_PADDING);
    const left = Math.max(HOLE_EDGE, target.left - HOLE_PADDING);
    const bottom = Math.min(viewport.height - HOLE_EDGE, target.top + target.height + HOLE_PADDING);
    const right = Math.min(viewport.width - HOLE_EDGE, target.left + target.width + HOLE_PADDING);

    return { top, left, width: Math.max(0, right - left), height: Math.max(0, bottom - top) };
}

export function placeTourCard(target: TourRect, card: TourSize, viewport: TourSize): TourPlacement {
    const clamp = (value: number, max: number): number => Math.max(GAP, Math.min(value, max - GAP));
    const centeredLeft = clamp(target.left + target.width / 2 - card.width / 2, viewport.width - card.width);
    const centeredTop = clamp(target.top + target.height / 2 - card.height / 2, viewport.height - card.height);
    const bottom = target.top + target.height;
    const right = target.left + target.width;

    if (viewport.height >= TOUR_SHORT_SCREEN) {
        const fitsBeside = right + GAP + card.width + GAP <= viewport.width;

        // the side menu reads better with the card next to it
        if (fitsBeside && right < viewport.width / 3 && viewport.width >= 960) {
            return { sheet: null, top: centeredTop, left: right + GAP };
        }

        if (bottom + GAP + card.height + GAP <= viewport.height) {
            return { sheet: null, top: bottom + GAP, left: centeredLeft };
        }

        if (target.top - GAP - card.height >= GAP) {
            return { sheet: null, top: target.top - GAP - card.height, left: centeredLeft };
        }

        if (fitsBeside) {
            return { sheet: null, top: centeredTop, left: right + GAP };
        }

        if (target.left - GAP - card.width >= GAP) {
            return { sheet: null, top: centeredTop, left: target.left - GAP - card.width };
        }
    }

    const sheet = target.top + target.height / 2 > viewport.height / 2 ? 'top' : 'bottom';
    return { sheet, top: 0, left: 0 };
}
