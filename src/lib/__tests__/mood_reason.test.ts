import { describe, expect, it } from 'vitest';

import { getReasonTextKey } from '@/lib/finance/insights.ts';
import en from '@/locales/en.json';
import ptBr from '@/locales/pt_BR.json';

describe('mood reason text', () => {
    it('has a text in both languages for every reason, one and many', () => {
        const kinds = ['safe_negative', 'overdue_bills', 'goal_overdue', 'limits_over', 'limits_near', 'goal_behind', 'goal_reached'] as const;

        for (const kind of kinds) {
            for (const count of [1, 3]) {
                const key = getReasonTextKey({ kind, count });
                expect((en as Record<string, unknown>)[key], key).toBeTruthy();
                expect((ptBr as Record<string, unknown>)[key], key).toBeTruthy();
            }
        }
    });
});
