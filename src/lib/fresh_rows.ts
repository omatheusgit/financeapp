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

// New entries saved since the app was opened that no list has shown yet.
const savedIds = new Set<string>();

export function markSavedRow(id: string): void {
    savedIds.add(id);
}

// Returns which of the shown rows were just saved, only once for each.
export function takeSavedRows(ids: string[]): string[] {
    return ids.filter(id => savedIds.delete(id));
}
