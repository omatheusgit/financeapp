import type { CategoryLimitStatusItem } from '@/models/finance_limit.ts';

type Translate = (key: string, params?: Record<string, unknown>) => string;

function formatPoints(value: number): string {
    return `${value.toFixed(1)} p.p.`;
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
    let text = tt(key, { share, reference, points: formatPoints(diff) });

    if (item.limitSharePercent) {
        text += ' ' + tt('limitsReferenceLimitShare', { limitShare: formatPercent(item.limitSharePercent) });
    }

    return text;
}
