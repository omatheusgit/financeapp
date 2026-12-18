// Month overrides of scheduled transactions (pkg/finance/schedules). Amounts are integers in centavos.

export type ScheduleOverrideAction = 'skip' | 'amount';

export interface ScheduleOverrideResponse {
    readonly id: string;
    readonly templateId: string;
    readonly year: number;
    readonly month: number;
    readonly action: ScheduleOverrideAction;
    readonly amount: number;
}

export interface ScheduleOverrideCreateRequest {
    readonly templateId: string;
    readonly year: number;
    readonly month: number;
    readonly action: ScheduleOverrideAction;
    readonly amount: number;
}
