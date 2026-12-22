import type { CategoryLimitStatusItem } from '@/models/finance_limit.ts';

type Translate = (key: string, params?: Record<string, unknown>) => string;

// The difference is in percentage points: formatted like a percentage, for the decimal mark, without the sign.
function formatPoints(value: number, formatPercent: (v: number) => string): string {
    return `${formatPercent(value).replace('%', '').trim()} p.p.`;
}

// Text comparing a category's share of the month's spending with its reference group (issue #94),
// or an empty string when the category matches no group.
export function getReferenceText(item: CategoryLimitStatusItem, tt: Translate, formatPercent: (v: number) => string): string {
    if (!item.comparison || item.referencePercent === undefined || item.sharePercent === undefined) {
        return '';
    }

    const share = formatPercent(item.sharePercent);
    const reference = formatPercent(item.referencePercent);
    const diff = Math.abs(item.sharePercent - item.referencePercent);
    const key = item.comparison === 'above' ? 'limitsReferenceAbove' : item.comparison === 'below' ? 'limitsReferenceBelow' : 'limitsReferenceAligned';
    let text = tt(key, { share, reference, points: formatPoints(diff, formatPercent) });

    if (item.limitSharePercent) {
        text += ' ' + tt('limitsReferenceLimitShare', { limitShare: formatPercent(item.limitSharePercent) });
    }

    return text;
}
