export interface MoodReason {
    readonly kind: 'safe_negative' | 'overdue_bills' | 'goal_overdue' | 'limits_over' | 'limits_near' | 'goal_behind' | 'goal_reached';
    readonly count: number;
}

// An entry that may not have been recorded: a repeated expense (name and day of the month) or
// some days without any entry (day is how many).
export interface MissingEntry {
    readonly id: string;
    readonly kind: 'recurring' | 'no_entries';
    readonly name: string;
    readonly day: number;
}

// Response of GET /api/v1/finance/insights/daily.json. The server sends only a kind and params;
// the text is written in the locale files (see lib/finance/insights.ts).
export type InsightMood = 'great' | 'good' | 'neutral' | 'worried';
export type InsightSeverity = 'info' | 'warning' | 'positive';

export type InsightKind =
    'goal_no_deposits' | 'goal_off_track' | 'goal_overdue' | 'goal_reached' | 'goals_stale' |
    'limit_near' | 'limit_over' | 'no_entries_days' | 'savings_check_stale' | 'savings_iof_soon' |
    'subscription_price_up' | 'limit_pace' | 'weekday_spend';

export interface DailyInsight {
    readonly id: string;
    readonly kind: InsightKind;
    readonly severity: InsightSeverity;
    // goalName, categoryName, boxName: strings; name: string; days, percent, day, weekday (0 is Sunday): numbers; monthlyNeeded, amount, previous: centavos.
    readonly params: Record<string, string | number>;
}

export interface DailyInsightsResponse {
    readonly mood: InsightMood;
    readonly reason?: MoodReason;
    readonly insights: DailyInsight[];
    // The most important insight that no dashboard block already says.
    readonly tip?: DailyInsight;
    readonly missing?: MissingEntry;
}
