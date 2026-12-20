<template>
    <f7-card class="install-prompt-card" v-if="visible">
        <f7-card-content>
            <div class="display-flex justify-content-space-between align-items-center">
                <strong>{{ tt('Install financeapp') }}</strong>
                <f7-link :aria-label="tt('Not now')" @click="dismiss">
                    <f7-icon f7="xmark"></f7-icon>
                </f7-link>
            </div>
            <p class="margin-top-half margin-bottom-half">{{ tt('Installing keeps your saved data on the phone for longer, so the app still opens without internet.') }}</p>
            <p class="margin-top-half margin-bottom-half" v-if="platform === 'ios'">{{ tt('On iPhone: tap Share, then Add to Home Screen.') }}</p>
            <div class="display-flex justify-content-flex-end" v-if="platform === 'prompt'">
                <f7-button small fill @click="install">{{ tt('Install') }}</f7-button>
            </div>
        </f7-card-content>
    </f7-card>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import {
    useInstallPromptState,
    shouldShowInstallPromptNow,
    getInstallPlatformNow,
    dismissInstallPrompt,
    triggerInstallPrompt
} from '@/lib/install_prompt.ts';

const { tt } = useI18n();

const state = useInstallPromptState();
const dismissed = ref<boolean>(false);

const visible = computed<boolean>(() => {
    // read reactive state so the card appears when beforeinstallprompt fires later
    void state.deferredPrompt;
    void state.installed;
    return !dismissed.value && shouldShowInstallPromptNow();
});

const platform = computed(() => {
    void state.deferredPrompt;
    return getInstallPlatformNow();
});

function dismiss(): void {
    dismissInstallPrompt();
    dismissed.value = true;
}

function install(): void {
    triggerInstallPrompt().then(accepted => {
        if (!accepted) {
            dismiss();
        }
    });
}
</script>
