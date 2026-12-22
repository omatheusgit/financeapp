// The server refuses transactions older than an account's opening balance, so it is dated at the
// start of the previous month: yesterday's and last month's spending can still be recorded.
export function getDefaultOpeningBalanceTime(now: Date = new Date()): number {
    return Math.floor(new Date(now.getFullYear(), now.getMonth() - 1, 1, 12).getTime() / 1000);
}
