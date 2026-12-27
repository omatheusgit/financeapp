import { ref } from 'vue';
import { defineStore } from 'pinia';

import type { AchievementPurchaseResponse, AchievementsResponse } from '@/models/finance_achievement.ts';

import services from '@/lib/services.ts';
import { getFinishedPurchases, getPurchaseKey } from '@/lib/announce_rules.ts';
import logger from '@/lib/logger.ts';

// The achievements and which of them were not announced yet (docs/domain/achievements.md).
export const useFinanceAchievementsStore = defineStore('financeAchievements', () => {
    const data = ref<AchievementsResponse | null>(null);
    const requested = ref<boolean>(false);
    // purchases that were new in this session, for the highlight of the screen
    const freshPurchaseIds = ref<string[]>([]);

    function loadAchievements(): Promise<AchievementsResponse | null> {
        requested.value = true;

        return services.getAchievements().then(response => {
            const result = response.data?.result ?? null;
            data.value = result;

            for (const purchase of result?.purchases ?? []) {
                if (result?.unseen.includes(getPurchaseKey(purchase)) && !freshPurchaseIds.value.includes(purchase.planId)) {
                    freshPurchaseIds.value.push(purchase.planId);
                }
            }

            return result;
        });
    }

    // Resolves to the keys this device was the first to claim; only those may be announced.
    function claim(keys: string[]): Promise<string[]> {
        if (data.value) {
            data.value.unseen = data.value.unseen.filter(key => !keys.includes(key));
        }

        return services.markAchievementsSeen(keys).then(response => response.data?.result?.marked ?? []).catch(error => {
            logger.warn('failed to mark the achievements as seen', error);
            return [];
        });
    }

    // The purchases that the statement paid at `paidUnixTime` has just finished.
    function claimFinishedPurchases(paidUnixTime: number): Promise<AchievementPurchaseResponse[]> {
        return loadAchievements().then(result => {
            const finished = result ? getFinishedPurchases(result, paidUnixTime) : [];

            if (!finished.length) {
                return finished;
            }

            return claim(finished.map(getPurchaseKey)).then(marked => finished.filter(purchase => marked.includes(getPurchaseKey(purchase))));
        }).catch(error => {
            logger.warn('failed to load the achievements after a payment', error);
            return [];
        });
    }

    function resetAchievements(): void {
        data.value = null;
        requested.value = false;
        freshPurchaseIds.value = [];
    }

    return {
        data,
        requested,
        freshPurchaseIds,
        loadAchievements,
        claim,
        claimFinishedPurchases,
        resetAchievements
    };
});
