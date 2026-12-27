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
