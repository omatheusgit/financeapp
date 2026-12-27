<template>
    <div class="new-login-banner" :class="{ 'new-login-banner-mobile': mobile, 'new-login-banner-in-flow': inFlow }" role="alert"
         v-if="pendingEvent && !hidden">
        <span class="new-login-banner-text">
            {{ tt('New login on {device}, {time}. Was it not you? End the other sessions.', { device: pendingEvent.device, time: formatTime(pendingEvent.createdUnixTime) }) }}
        </span>
        <button type="button" class="new-login-banner-btn" :disabled="working" @click="revokeOthers">
            {{ tt('End other sessions') }}
        </button>
        <button type="button" class="new-login-banner-close" :aria-label="tt('Dismiss')" @click="dismiss">&times;</button>
    </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import { useLoginEventsStore } from '@/stores/loginEvents.ts';
import { useTokensStore } from '@/stores/token.ts';

import logger from '@/lib/logger.ts';

defineProps<{
    mobile?: boolean;
    // At the top of the page content, pushing it down instead of floating over it.
    inFlow?: boolean;
}>();

const emit = defineEmits<{
    (e: 'error', message: string): void;
}>();

const { tt } = useI18n();

const loginEventsStore = useLoginEventsStore();
const tokensStore = useTokensStore();

const working = ref<boolean>(false);
const hidden = ref<boolean>(false);

const pendingEvent = computed(() => loginEventsStore.pendingNewDeviceEvent);

function formatTime(unixTime: number): string {
    return new Date(unixTime * 1000).toLocaleString();
}

function dismiss(): void {
    hidden.value = true;
    loginEventsStore.acknowledgeLoginEvents();
}

function revokeOthers(): void {
    working.value = true;

    tokensStore.revokeAllTokens().then(() => {
        dismiss();
    }).catch((error: { message?: string } | string) => {
        logger.warn('failed to end the other sessions', error);

        // Keep the banner: the other sessions are still active.
        emit('error', (typeof error === 'object' && error?.message) || (error as string));
    }).finally(() => {
        working.value = false;
    });
}

onMounted(() => {
    loginEventsStore.loadLoginEvents();
});
</script>

<style scoped>
/* Fixed, so the banner never changes the height of the no-scroll dashboard. */
.new-login-banner {
    position: fixed;
    /* --v-layout-left is the width of the permanent navigation drawer (rail aware). */
    left: calc(var(--v-layout-left, 0px) + 16px);
    bottom: 16px;
    z-index: 1000;
    display: flex;
    align-items: center;
    gap: 8px;
    box-sizing: border-box;
    max-width: min(560px, calc(100vw - 32px));
    padding: 8px 12px;
    border-radius: 8px;
    font-size: 13px;
    line-height: 1.3;
    /* Card surface with an amber edge: the app theme on desktop, the framework variables on mobile. */
    color: rgb(var(--v-theme-on-surface, var(--ebk-banner-text, 22, 34, 42)));
    background: rgb(var(--v-theme-surface, var(--ebk-banner-surface, 255, 255, 255)));
    border: 1px solid rgba(var(--v-theme-on-surface, 22, 34, 42), 0.12);
    border-inline-start: 4px solid #f2b134;
    box-shadow: 0 2px 8px rgba(0, 0, 0, 0.18);
}

.new-login-banner-in-flow {
    position: static;
    margin-block-end: 16px;
    max-width: none;
    box-shadow: none;
}

.new-login-banner-mobile {
    /* In the page flow (top of the home), so it never covers the dashboard or the tab bar. */
    position: static;
    margin: 8px;
    width: auto;
    max-width: none;
    /* Text on its own line, buttons below it, so a narrow screen never squeezes the text into a thin column. */
    flex-wrap: wrap;
}

:global(.dark) .new-login-banner-mobile {
    --ebk-banner-text: 242, 242, 243;
    --ebk-banner-surface: var(--ebk-dark-card-rgb);
}

.new-login-banner-mobile .new-login-banner-text {
    flex: 1 1 100%;
}

/* One sentence, the action as a link and the close button on the top corner. */
.new-login-banner-mobile {
    /* Relative only to hold the close button: the floating offsets above must not move the box. */
    position: relative;
    left: auto;
    bottom: auto;
    margin: 8px 16px 12px;
    padding-inline-end: 44px;
}

.new-login-banner-mobile .new-login-banner-btn {
    width: auto;
    font-family: inherit;
    padding: 4px 0;
    border: 0;
    font-size: 14px;
    font-weight: 600;
    color: var(--f7-theme-color);
}

.new-login-banner-mobile .new-login-banner-close {
    position: absolute;
    top: 0;
    inset-inline-end: 0;
    width: 44px;
    min-width: 44px;
    min-height: 44px;
}

.new-login-banner-text {
    flex: 1 1 auto;
    min-width: 0;
    overflow-wrap: anywhere;
}

.new-login-banner-btn {
    flex: 0 0 auto;
    padding: 4px 10px;
    border: 1px solid currentColor;
    border-radius: 6px;
    background: transparent;
    color: inherit;
    font-size: 12px;
    cursor: pointer;
}

.new-login-banner-close {
    flex: 0 0 auto;
    border: 0;
    background: transparent;
    color: inherit;
    font-size: 20px;
    line-height: 1;
    cursor: pointer;
}
</style>
