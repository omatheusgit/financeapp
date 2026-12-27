// Rules of the loose assistant (docs/design/ux-vida.md, "Assistente solto"): which one belongs to
// each screen, where it stays out, and what it has to say there.

import type { AssistantCharacter } from '@/lib/assistant_art.ts';
import type { DailyInsightsResponse, MoodReason } from '@/models/finance_insights.ts';

export interface CompanionArea {
    readonly character: AssistantCharacter;
    readonly reasons: MoodReason['kind'][]; // what it may talk about on this screen
}

const GOALS: MoodReason['kind'][] = ['goal_overdue', 'goal_behind', 'goal_reached'];
const LIMITS: MoodReason['kind'][] = ['limits_over', 'limits_near'];
const BILLS: MoodReason['kind'][] = ['overdue_bills'];
const ALL: MoodReason['kind'][] = ['safe_negative', ...BILLS, ...LIMITS, ...GOALS];

// Only the screens listed here have an assistant: never login, forms, security or data pages.
const AREAS: Record<string, CompanionArea> = {
    '/': { character: 'coin', reasons: ALL },
    '/transaction/list': { character: 'coin', reasons: [] },
    '/finance': { character: 'box', reasons: [...BILLS, ...LIMITS, ...GOALS] },
    '/finance/bills': { character: 'box', reasons: BILLS },
    '/finance/installments': { character: 'card', reasons: BILLS },
    '/finance/subscriptions': { character: 'box', reasons: [] },
    '/finance/third-party': { character: 'box', reasons: [] },
    '/finance/limits': { character: 'box', reasons: LIMITS },
    '/finance/trips': { character: 'piggy', reasons: [] },
    '/finance/goals': { character: 'piggy', reasons: GOALS },
    '/finance/savings': { character: 'piggy', reasons: [] },
    '/finance/achievements': { character: 'piggy', reasons: [] },
    '/account/list': { character: 'card', reasons: [] },
    '/finance/net-worth': { character: 'card', reasons: [] },
    '/settings': { character: 'card', reasons: [] },
    '/finance/reports': { character: 'note', reasons: [] },
    '/finance/review': { character: 'note', reasons: [] },
    '/finance/projection': { character: 'note', reasons: [] },
    '/statistic/transaction': { character: 'note', reasons: [] },
    '/statistics/transaction': { character: 'note', reasons: [] }
};

export function getCompanionArea(path: string): CompanionArea | null {
    const clean = (path.split('?')[0] ?? '').replace(/(.)\/$/, '$1');
    return AREAS[clean] ?? null;
}

// The reason of the day, when this screen is about it. The server sends "neutral" with a reason for
// a limit over or near and a late goal: that is attention too, not only "worried".
export function getCompanionAlert(daily: DailyInsightsResponse | null, area: CompanionArea): MoodReason | null {
    const reason = daily?.reason;

    if (!daily?.mood || (daily.mood !== 'worried' && daily.mood !== 'neutral') || !reason || !area.reasons.includes(reason.kind)) {
        return null;
    }

    return reason;
}
