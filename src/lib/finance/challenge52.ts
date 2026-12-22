// "Desafio das 52 semanas": save 1 x base in week 1, 2 x base in week 2, and so on up to
// 52 x base in week 52. It is a template for a normal goal: name, target amount and target date.

export const CHALLENGE_WEEKS = 52;

// 1 + 2 + ... + 52
const WEEK_FACTOR_SUM = (CHALLENGE_WEEKS * (CHALLENGE_WEEKS + 1)) / 2;

// What week `week` (1-52) asks to save, in centavos.
export function getChallengeWeekAmount(baseCents: number, week: number): number {
    return baseCents * Math.min(Math.max(Math.trunc(week), 1), CHALLENGE_WEEKS);
}

// What the whole challenge saves, in centavos (1378 x base).
export function getChallengeTarget(baseCents: number): number {
    return baseCents * WEEK_FACTOR_SUM;
}

function pad(value: number): string {
    return value.toString().padStart(2, '0');
}

// The date 52 weeks after `start`, as yyyy-MM-dd in the local calendar.
export function getChallengeEndDate(start: Date): string {
    const end = new Date(start.getFullYear(), start.getMonth(), start.getDate() + CHALLENGE_WEEKS * 7);

    return `${end.getFullYear()}-${pad(end.getMonth() + 1)}-${pad(end.getDate())}`;
}
