import { describe, expect, test } from 'vitest';

import { drawReaction, TAP_REACTIONS, type Reaction } from '../companion_reactions.ts';

function all(last: Reaction | undefined, problem: boolean): Reaction[] {
    return TAP_REACTIONS.map((_, i) => drawReaction(TAP_REACTIONS, last, problem, () => i / TAP_REACTIONS.length));
}

describe('drawReaction', () => {
    test('never repeats the last one', () => {
        expect(all('hop', false)).not.toContain('hop');
        expect(new Set(all(undefined, false))).toEqual(new Set(TAP_REACTIONS));
    });

    test('keeps the party out while there is a problem', () => {
        for (const name of ['dance', 'somersault', 'coins', 'nap']) {
            expect(all(undefined, true)).not.toContain(name);
        }
    });
});
