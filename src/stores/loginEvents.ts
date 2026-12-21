import { ref, computed } from 'vue';
import { defineStore } from 'pinia';

import type { LoginEventResponse } from '@/models/finance_login_event.ts';

import services from '@/lib/services.ts';
import logger from '@/lib/logger.ts';
import { isUserLogined } from '@/lib/userstate.ts';

// Recent logins of the current user, used by the home banner for an unacknowledged
// new-device login (issue #178).
export const useLoginEventsStore = defineStore('loginEvents', () => {
    const events = ref<LoginEventResponse[]>([]);

    // The newest login from a new device that the user has not dismissed yet.
    const pendingNewDeviceEvent = computed<LoginEventResponse | null>(() => {
        return events.value.find(e => e.isNewDevice && !e.acknowledged) ?? null;
    });

    function loadLoginEvents(): Promise<LoginEventResponse[]> {
        // Without a token the request fails with "token is empty", and that error reloads the page,
        // which mounts the home page again: an endless loop on the login screen.
        if (!isUserLogined()) {
            events.value = [];
            return Promise.resolve(events.value);
        }

        return services.getLoginEvents().then(response => {
            events.value = response.data?.result ?? [];
            return events.value;
        }).catch(error => {
            // The banner is optional: a failed request must not break the home page.
            logger.warn('failed to load the login events', error);
            events.value = [];
            return events.value;
        });
    }

    function acknowledgeLoginEvents(): Promise<void> {
        const previous = events.value;
        events.value = previous.map(e => ({ ...e, acknowledged: true }));

        return services.acknowledgeLoginEvents().then(() => undefined).catch(error => {
            logger.warn('failed to acknowledge the login events', error);
            events.value = previous;
        });
    }

    function resetLoginEvents(): void {
        events.value = [];
    }

    return {
        events,
        pendingNewDeviceEvent,
        loadLoginEvents,
        acknowledgeLoginEvents,
        resetLoginEvents
    };
});
