<template>
    <div class="offline-banner" role="status" aria-live="polite" v-if="visible">
        {{ message }}
    </div>
</template>

<script setup lang="ts">
import { computed } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import { useOfflineState, isBannerVisible } from '@/lib/offline.ts';
import { parseDateTimeFromUnixTime } from '@/lib/datetime.ts';

const { tt, formatDateTimeToShortDateTime } = useI18n();

const state = useOfflineState();

const visible = computed<boolean>(() => isBannerVisible(state.online, state.cachedAt));

const message = computed<string>(() => {
    if (state.cachedAt === null) {
        return tt('You are offline.');
    }

    const time = formatDateTimeToShortDateTime(parseDateTimeFromUnixTime(Math.floor(state.cachedAt / 1000)));
    return state.online ? tt('Showing data saved on {time}', { time }) : tt('You are offline. Showing data saved on {time}', { time });
});
</script>

<style>
.offline-banner {
    position: fixed;
    top: 0;
    left: 0;
    right: 0;
    z-index: 13000;
    padding: calc(var(--f7-safe-area-top, 0px) + 4px) 12px 4px;
    font-size: 12px;
    text-align: center;
    color: #fff;
    background-color: #0b7a8f;
    pointer-events: none;
}
</style>
