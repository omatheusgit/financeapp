// The person picks only the day of an entry; the time stays stored but hidden (ADR-0035).

const SECONDS_PER_DAY = 86400;

// Just after noon: not before an opening balance dated at noon of the same day, and no usual
// time zone difference moves it to another day. The server keeps the entry order within a second.
const SECONDS_AFTER_MIDNIGHT = 12 * 3600 + 1;

function getDayNumber(unixTime: number, utcOffsetMinutes: number): number {
    return Math.floor((unixTime + utcOffsetMinutes * 60) / SECONDS_PER_DAY);
}

export function isSameEntryDay(unixTime1: number, unixTime2: number, utcOffsetMinutes: number): boolean {
    return getDayNumber(unixTime1, utcOffsetMinutes) === getDayNumber(unixTime2, utcOffsetMinutes);
}

// The time to store when the day of pickedTime is chosen: the current time for today.
export function getEntryTimeForDay(pickedTime: number, utcOffsetMinutes: number, now: number): number {
    if (isSameEntryDay(pickedTime, now, utcOffsetMinutes)) {
        return now;
    }

    return getDayNumber(pickedTime, utcOffsetMinutes) * SECONDS_PER_DAY + SECONDS_AFTER_MIDNIGHT - utcOffsetMinutes * 60;
}

// The phone form to add the next entry, on the same day as the one just saved.
export function getNextEntryUrl(savedTime: number, utcOffsetMinutes: number, now: number): string {
    return isSameEntryDay(savedTime, now, utcOffsetMinutes) ? '/transaction/add' : `/transaction/add?time=${savedTime}`;
}
