<template>
    <div class="new-login-banner" :class="{ 'new-login-banner-mobile': mobile }" role="alert"
         v-if="pendingEvent && !hidden">
        <span class="new-login-banner-text">
            {{ tt('New login on {device}, {time}. Was it not you? End the other sessions.', { device: pendingEvent.device, time: formatTime(pendingEvent.createdUnixTime) }) }}
        </span>
        <button type="button" class="new-login-banner-btn" :disabled="working" @click="revokeOthers">
            {{ tt('End other sessions') }}
        </button>
        <button type="button" class="new-login-banner-close" :aria-label="tt('Dismiss')" @click="dismiss">&times;</button>
    </div>
    <snack-bar v-if="!mobile" ref="snackbar" />
</template>

<script setup lang="ts">
import SnackBar from '@/components/desktop/SnackBar.vue';

import { ref, computed, onMounted, useTemplateRef } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import { useLoginEventsStore } from '@/stores/loginEvents.ts';
import { useTokensStore } from '@/stores/token.ts';

import logger from '@/lib/logger.ts';
import { useI18nUIComponents } from '@/lib/ui/mobile.ts';

type SnackBarType = InstanceType<typeof SnackBar>;

const props = defineProps<{
    mobile?: boolean;
}>();

const { tt } = useI18n();

const { showToast } = useI18nUIComponents();
const snackbar = useTemplateRef<SnackBarType>('snackbar');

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
        if (props.mobile) {
            showToast((typeof error === 'object' && error?.message) || (error as string));
        } else {
            snackbar.value?.showError(error as string | { message: string });
        }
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
    max-width: min(560px, calc(100vw - 32px));
    padding: 8px 12px;
    border-radius: 8px;
    font-size: 13px;
    line-height: 1.3;
    color: #5f2c00;
    background: #fff3cd;
    box-shadow: 0 2px 8px rgba(0, 0, 0, 0.25);
}

.new-login-banner-mobile {
    left: 8px;
    right: 8px;
    bottom: calc(var(--f7-toolbar-height, 56px) + env(safe-area-inset-bottom, 0px) + 8px);
    max-width: none;
}

.new-login-banner-text {
    flex: 1 1 auto;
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
