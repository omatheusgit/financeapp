import { ref } from 'vue';
import { defineStore } from 'pinia';

import services from '@/lib/services.ts';
import logger from '@/lib/logger.ts';
import { TOUR_VERSION, type TourOutcome } from '@/lib/tour.ts';

export type TourMode = 'auto' | 'off';

export interface TourRequest {
    // every screen in a row, or only the current one
    kind: 'all' | 'page';
    // how it began: the first-login offer, a "take the tour" entry or the first visit of a screen
    from: 'offer' | 'replay' | 'visit';
}

// What the guided tour is doing and what the server remembers about it (issues #418 and #474);
// components/common/GuidedTour.vue draws it.
export const useTourStore = defineStore('tour', () => {
    const phase = ref<'idle' | 'offer' | 'starting' | 'running'>('idle');
    const request = ref<TourRequest>({ kind: 'all', from: 'replay' });
    const mode = ref<TourMode>('off');
    const seenPages = ref<string[]>([]);
    const loaded = ref<boolean>(false);

    // answers are saved one after the other: the server keeps screens only once there is an answer
    let saving: Promise<unknown> = Promise.resolve();

    function apply(result: { seen: boolean, mode?: string, pages?: string[] } | undefined): void {
        if (result) {
            mode.value = result.mode === 'auto' ? 'auto' : 'off';
            seenPages.value = result.pages ?? [];
        }
    }

    // Once per session. Silent when the server cannot be asked: then no screen explains itself.
    async function load(): Promise<boolean> {
        loaded.value = true;

        try {
            const response = await services.getTourStatus();
            apply(response.data?.result);
            return !!response.data?.result && !response.data.result.seen;
        } catch (error) {
            logger.warn('failed to load the tour status', error);
            return false;
        }
    }

    // For a brand-new user, after the first-run wizard.
    async function offerIfUnseen(): Promise<void> {
        if (await load() && phase.value === 'idle') {
            phase.value = 'offer';
        }
    }

    function save(outcome: TourOutcome, newMode?: TourMode): void {
        if (newMode) {
            mode.value = newMode;
        }

        saving = saving.then(() => services.saveTourStatus({ outcome, version: TOUR_VERSION, mode: newMode })).catch(error => {
            logger.warn('failed to save the tour status', error);
        });
    }

    // After save() when both happen: the server keeps screens only once there is an answer.
    function markSeen(pages: string[]): void {
        seenPages.value = Array.from(new Set([...seenPages.value, ...pages]));
        saving = saving.then(() => services.saveTourSeen({ pages })).catch(error => {
            logger.warn('failed to save the explained screens', error);
        });
    }

    function start(kind: TourRequest['kind'], from: TourRequest['from'] = 'replay'): void {
        request.value = { kind, from };
        phase.value = 'starting';
    }

    function run(): void {
        phase.value = 'running';
    }

    function stop(): void {
        phase.value = 'idle';
    }

    // Leaving the account: the next one has its own answers.
    function reset(): void {
        phase.value = 'idle';
        mode.value = 'off';
        seenPages.value = [];
        loaded.value = false;
    }

    return {
        phase,
        request,
        mode,
        seenPages,
        loaded,
        load,
        offerIfUnseen,
        save,
        markSeen,
        start,
        run,
        stop,
        reset
    };
});
