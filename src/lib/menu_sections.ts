// Screens that share one main menu entry. Each keeps its own route; the tabs on top of a screen
// switch between the screens of its section, on desktop and on the phone.

export interface MenuSectionTab {
    title: string;
    path: string;
    // only when the address differs from `path` on that app
    desktopLink?: string;
    mobilePath?: string;
    // the tabs of the phone leave this screen out: there it opens from the Menu
    desktopOnly?: boolean;
    // tells apart tabs that are views of the same screen
    pageType?: string;
    // what the guided tour points at
    tour?: string;
}

export interface MenuSection {
    key: string;
    title: string;
    tabs: MenuSectionTab[];
}

export const TRANSACTIONS_SECTION: MenuSection = {
    key: 'transactions',
    title: 'Transactions',
    tabs: [
        { title: 'List', path: '/transaction/list', desktopLink: '/transaction/list?pageType=0&dateType=7', pageType: '0' },
        { title: 'Calendar', path: '/transaction/list', desktopLink: '/transaction/list?pageType=1&dateType=7', pageType: '1' },
        { title: 'Receipts', path: '/transaction/list', desktopLink: '/transaction/list?pageType=2&dateType=7', pageType: '2' },
        { title: 'Review', path: '/finance/review' }
    ]
};

export const ACCOUNTS_SECTION: MenuSection = {
    key: 'accounts',
    title: 'Banks and cards',
    tabs: [
        { title: 'Balances', path: '/account/list' },
        { title: 'Net worth', path: '/finance/net-worth' }
    ]
};

export const BILLS_SECTION: MenuSection = {
    key: 'bills',
    title: 'Bills and statements',
    tabs: [
        { title: 'Of the month', path: '/finance/bills' },
        { title: 'Installments', path: '/finance/installments' },
        { title: 'Subscriptions', path: '/finance/subscriptions' },
        { title: 'To receive back', path: '/finance/third-party' }
    ]
};

export const LIMITS_SECTION: MenuSection = {
    key: 'limits',
    title: 'Limits',
    tabs: [
        { title: 'Of the month', path: '/finance/limits' },
        { title: 'Trips', path: '/finance/trips' }
    ]
};

export const GOALS_SECTION: MenuSection = {
    key: 'goals',
    title: 'navSave',
    tabs: [
        { title: 'navSave', path: '/finance/goals' },
        { title: 'Achievements', path: '/finance/achievements', desktopOnly: true }
    ]
};

export const INVESTMENTS_SECTION: MenuSection = {
    key: 'investments',
    title: 'Investments',
    tabs: [
        { title: 'Summary', path: '/finance/investments', pageType: '0' },
        { title: 'Portfolio', path: '/finance/investments', desktopLink: '/finance/investments?pageType=1', pageType: '1' },
        { title: 'Dividends', path: '/finance/investments', desktopLink: '/finance/investments?pageType=3', pageType: '3', tour: 'dividends-tab', desktopOnly: true },
        { title: 'Market', path: '/finance/investments', desktopLink: '/finance/investments?pageType=2', pageType: '2' }
    ]
};

export const REPORTS_SECTION: MenuSection = {
    key: 'reports',
    title: 'Reports',
    tabs: [
        { title: 'Summary', path: '/finance/reports' },
        { title: 'Projection', path: '/finance/projection' },
        { title: 'Charts', path: '/statistics/transaction', mobilePath: '/statistic/transaction' }
    ]
};

export const MENU_SECTIONS: MenuSection[] = [
    TRANSACTIONS_SECTION,
    ACCOUNTS_SECTION,
    BILLS_SECTION,
    LIMITS_SECTION,
    GOALS_SECTION,
    INVESTMENTS_SECTION,
    REPORTS_SECTION
];

export function getMobileTabs(section: MenuSection): MenuSectionTab[] {
    return section.tabs.filter(tab => !tab.desktopOnly);
}

export function findMenuSection(path: string): MenuSection | undefined {
    return MENU_SECTIONS.find(section => section.tabs.some(tab => tab.path === path));
}

export function isActiveTab(tab: MenuSectionTab, path: string, pageType?: string): boolean {
    return tab.path === path && (!tab.pageType || tab.pageType === (pageType || '0'));
}
