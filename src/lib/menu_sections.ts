// Screens that share one main menu entry. Each keeps its own route; the tabs on top of a screen
// switch between the screens of its section, on desktop and on the phone.

export interface MenuSectionTab {
    title: string;
    path: string;
    // only when the address differs from `path` on that app
    desktopLink?: string;
    mobilePath?: string;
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
        { title: 'Transactions', path: '/transaction/list', desktopLink: '/transaction/list?pageType=0&dateType=7' },
        { title: 'Review', path: '/finance/review' }
    ]
};

export const ACCOUNTS_SECTION: MenuSection = {
    key: 'accounts',
    title: 'Accounts',
    tabs: [
        { title: 'Accounts', path: '/account/list' },
        { title: 'Net worth', path: '/finance/net-worth' }
    ]
};

export const BILLS_SECTION: MenuSection = {
    key: 'bills',
    title: 'Bills and statements',
    tabs: [
        { title: 'Bills and statements', path: '/finance/bills' },
        { title: 'Installments', path: '/finance/installments' },
        { title: 'Subscriptions', path: '/finance/subscriptions' },
        { title: 'To receive back', path: '/finance/third-party' }
    ]
};

export const LIMITS_SECTION: MenuSection = {
    key: 'limits',
    title: 'Limits',
    tabs: [
        { title: 'Limits', path: '/finance/limits' },
        { title: 'Trips', path: '/finance/trips' }
    ]
};

export const GOALS_SECTION: MenuSection = {
    key: 'goals',
    title: 'Goals and savings boxes',
    tabs: [
        { title: 'Goals', path: '/finance/goals' },
        { title: 'Savings boxes', path: '/finance/savings' }
    ]
};

export const REPORTS_SECTION: MenuSection = {
    key: 'reports',
    title: 'Reports',
    tabs: [
        { title: 'Reports', path: '/finance/reports' },
        { title: 'Projection', path: '/finance/projection' },
        { title: 'Statistics', path: '/statistics/transaction', mobilePath: '/statistic/transaction' },
        { title: 'Cash and accrual', path: '/finance/cash-basis' }
    ]
};

export const MENU_SECTIONS: MenuSection[] = [
    TRANSACTIONS_SECTION,
    ACCOUNTS_SECTION,
    BILLS_SECTION,
    LIMITS_SECTION,
    GOALS_SECTION,
    REPORTS_SECTION
];

export function findMenuSection(path: string): MenuSection | undefined {
    return MENU_SECTIONS.find(section => section.tabs.some(tab => tab.path === path));
}
