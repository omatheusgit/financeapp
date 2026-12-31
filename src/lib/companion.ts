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
    '/finance/bills': { character: 'box', reasons: BILLS },
    '/finance/installments': { character: 'card', reasons: BILLS },
    '/finance/subscriptions': { character: 'box', reasons: [] },
    '/finance/third-party': { character: 'piggy', reasons: [] },
    '/finance/limits': { character: 'box', reasons: LIMITS },
    '/finance/trips': { character: 'piggy', reasons: [] },
    '/finance/goals': { character: 'piggy', reasons: GOALS },
    '/finance/investments': { character: 'sprout', reasons: [] },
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

// What a screen has for its assistant to say when tapped, already translated: the screen is the
// one that knows what it shows. Each tap says the next one.
const screenLines = new Map<string, { lines: readonly string[], next: number }>();

export function setScreenLines(path: string, lines: readonly string[]): void {
    screenLines.set(path, { lines, next: 0 });
}

export function takeScreenLine(path: string): string {
    const entry = screenLines.get((path.split('?')[0] ?? '').replace(/(.)\/$/, '$1'));
    return entry?.lines.length ? entry.lines[entry.next++ % entry.lines.length] as string : '';
}

// Where the person left the assistant on the phone: from the left edge and above the bottom bar.
export interface Spot {
    readonly x: number;
    readonly lift: number;
}

// Keeps it on the screen, below the title bar, above the bottom bar and off the "+" that sticks
// out of the middle of that bar.
export function placeSpot(spot: Spot, screen: { width: number, height: number, bar: number }, size: number): { x: number, bottom: number } {
    const x = Math.min(Math.max(spot.x, 4), screen.width - size - 4);
    const overPlus = !!screen.bar && Math.abs(x + size / 2 - screen.width / 2) < 28 + size / 2;
    const highest = screen.height - screen.bar - size - 64;
    const lift = Math.max(Math.min(spot.lift, highest), overPlus ? 24 : 8);

    return { x, bottom: screen.bar + lift };
}
