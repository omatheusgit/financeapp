// Pure helpers shared by the service worker and the UI. No DOM, Vue or workbox imports here,
// so they can be unit tested in node and bundled into sw.ts.

const API_PATH_MARKER = '/api/v1/';

// Read-only JSON endpoints (relative to /api/v1/) that the home, transactions, accounts and plan screens use.
const CACHEABLE_API_PATHS: readonly string[] = [
    'accounts/list.json',
    'accounts/get.json',
    'transaction/categories/list.json',
    'transaction/tags/list.json',
    'transaction/tags/groups/list.json',
    'transaction/templates/list.json',
    'transaction/templates/schedules/by_month.json',
    'transactions/list.json',
    'transactions/list/by_month.json',
    'transactions/get.json',
    'transactions/amounts.json',
    'transactions/amounts/daily.json',
    'transactions/statistics.json',
    'transactions/statistics/trends.json',
    'transactions/statistics/asset_trends.json',
    'users/profile/get.json',
    'users/settings/cloud/get.json',
    'exchange_rates/latest.json',
    'custom_icons/list.json',
    'finance/installments/list.json',
    'finance/bills/list.json',
    'finance/bills/occurrences.json',
    'finance/limits/list.json',
    'finance/limits/status.json',
    'finance/cards/list.json',
    'finance/cards/statements.json',
    'finance/goals/list.json',
    'finance/goals/contributions/list.json',
    'finance/savings/list.json',
    'finance/savings/get.json',
    'finance/investments/list.json',
    'finance/investments/market.json',
    'finance/investments/evolution.json',
    'finance/investments/dividends/list.json',
    'finance/reserve.json',
    'finance/networth/summary.json',
    'finance/schedules/overrides/list.json'
];

// Defense in depth: never cache anything that looks like auth, even if someone adds it to the list by mistake.
const SENSITIVE_PATH_PATTERN = /authorize|token|2fa|logout|session|password|verify_email|external_auth|oauth2|export/i;

export function isCacheableApiRequest(method: string, pathname: string): boolean {
    if (method.toUpperCase() !== 'GET') {
        return false;
    }

    const markerIndex = pathname.indexOf(API_PATH_MARKER);

    if (markerIndex < 0) {
        return false;
    }

    const apiPath = pathname.substring(markerIndex + API_PATH_MARKER.length);

    if (SENSITIVE_PATH_PATTERN.test(apiPath)) {
        return false;
    }

    return CACHEABLE_API_PATHS.includes(apiPath);
}

export function isCacheableApiResponseStatus(status: number): boolean {
    return status === 200;
}

export function shouldClearApiCacheForUser(previousUser: string | null | undefined, currentUser: string | null | undefined): boolean {
    if (!currentUser) {
        return false;
    }

    return !!previousUser && previousUser !== currentUser;
}
