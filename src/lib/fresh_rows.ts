// Ids that came into a newest-first list since it was last seen. A row that only moved up to fill
// the place of a removed one is older than every row already known, so it does not count.
export function getFreshRowIds(known: ReadonlySet<string>, ids: string[]): string[] {
    if (!known.size) {
        return ids;
    }

    let lastKnown = -1;

    ids.forEach((id, index) => {
        if (known.has(id)) {
            lastKnown = index;
        }
    });

    return ids.filter((id, index) => index < lastKnown && !known.has(id));
}

// The newest entry saved since the app was opened, until a list shows it.
let savedId = '';

export function markSavedRow(id: string): void {
    savedId = id;
}

// Returns that entry when it is among the shown rows, only once.
export function takeSavedRows(ids: string[]): string[] {
    if (!savedId || !ids.includes(savedId)) {
        return [];
    }

    const shown = [savedId];
    savedId = '';

    return shown;
}
