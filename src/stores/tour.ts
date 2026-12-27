import { ref } from 'vue';
import { defineStore } from 'pinia';

import services from '@/lib/services.ts';
import logger from '@/lib/logger.ts';
import { TOUR_VERSION, type TourOutcome } from '@/lib/tour.ts';

// Phase of the guided tour; components/common/GuidedTour.vue draws it. The server remembers the
// answer, so a tour finished on one device is not offered on the other (issue #418).
export const useTourStore = defineStore('tour', () => {
    const phase = ref<'idle' | 'offer' | 'starting' | 'running'>('idle');

    // For a brand-new user, after the first-run wizard. Silent when the server cannot be asked.
    async function offerIfUnseen(): Promise<void> {
        try {
            const response = await services.getTourStatus();

            if (phase.value === 'idle' && response.data?.result && !response.data.result.seen) {
                phase.value = 'offer';
            }
        } catch (error) {
            logger.warn('failed to load the tour status', error);
        }
    }

    function save(outcome: TourOutcome): void {
        services.saveTourStatus({ outcome, version: TOUR_VERSION }).catch(error => {
            logger.warn('failed to save the tour status', error);
        });
    }

    // Also the "take the tour" entries, at any time.
    function start(): void {
        phase.value = 'starting';
    }

    function run(): void {
        phase.value = 'running';
    }

    function finish(outcome: TourOutcome): void {
        phase.value = 'idle';
        save(outcome);
    }

    function reset(): void {
        phase.value = 'idle';
    }

    return {
        phase,
        offerIfUnseen,
        start,
        run,
        finish,
        reset
    };
});
