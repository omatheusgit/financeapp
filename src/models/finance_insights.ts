// Response of GET /api/v1/finance/insights/daily.json. The server sends only a kind and params;
// the text is written in the locale files (see lib/finance/insights.ts).
export type InsightMood = 'great' | 'good' | 'neutral' | 'worried';
export type InsightSeverity = 'info' | 'warning' | 'positive';

export type InsightKind =
    'goal_no_deposits' | 'goal_off_track' | 'goal_overdue' | 'goal_reached' | 'goals_stale' |
    'limit_near' | 'limit_over' | 'no_entries_days' | 'savings_check_stale' | 'savings_iof_soon';

export interface DailyInsight {
    readonly id: string;
    readonly kind: InsightKind;
    readonly severity: InsightSeverity;
    // goalName, categoryName, boxName: strings; days, percent: numbers; monthlyNeeded, amount: centavos.
    readonly params: Record<string, string | number>;
}

export interface DailyInsightsResponse {
    readonly mood: InsightMood;
    readonly insights: DailyInsight[];
}
