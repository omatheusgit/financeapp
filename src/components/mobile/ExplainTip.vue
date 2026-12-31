<template>
    <!-- Taps stay here: the "i" often sits inside a list item that opens something else. -->
    <span class="explain-tip" role="button" tabindex="0" :aria-label="tt('format.misc.howItWorks', { subject: title })"
          @click.stop.prevent="open" @keydown.enter.stop.prevent="open">
        <f7-icon f7="info_circle"></f7-icon>
    </span>
    <f7-sheet class="explain-tip-sheet" swipe-to-close backdrop close-by-backdrop-click close-on-escape
              :opened="opened" @sheet:closed="opened = false; shown = false">
        <!-- written only while shown, so the closed sheet does not repeat the screen's title in the page -->
        <f7-page-content v-if="shown">
            <f7-block-title medium>{{ title }}</f7-block-title>
            <f7-block class="explain-tip-text">{{ text }}</f7-block>
            <f7-block>
                <f7-button large fill sheet-close>{{ tt('Close') }}</f7-button>
                <f7-button large class="margin-top" @click="takeTour" v-if="!noTour">{{ tt('tour.restartPage') }}</f7-button>
            </f7-block>
        </f7-page-content>
    </f7-sheet>
</template>

<script setup lang="ts">
import { ref } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import { useTourStore } from '@/stores/tour.ts';

// The "i" next to a number or block, phone version (issue #420). `title` and `text` arrive
// translated; line breaks in `text` are kept. `noTour` drops the
// "explain this screen" button, for an "i" inside a form or detail that covers the screen.
defineProps<{ title: string, text: string, noTour?: boolean }>();

const { tt } = useI18n();

const opened = ref<boolean>(false);
const shown = ref<boolean>(false);

const tourStore = useTourStore();

function open(): void {
    shown.value = true;
    opened.value = true;
}

function takeTour(): void {
    opened.value = false;
    tourStore.start('page');
}
</script>

<style>
.explain-tip {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 44px;
    height: 44px;
    margin-block: -12px;
    color: var(--f7-theme-color);
}

/* Inside a screen the drawing goes with the text beside it; the one in the top bar keeps the
   size of the other bar icons. The touch area stays 44px. */
.page-content .explain-tip {
    margin-inline: -8px;
}

.page-content .explain-tip .f7-icons {
    font-size: 18px;
}

.explain-tip-sheet {
    height: auto;
    max-height: 80vh;
}

.explain-tip-text {
    white-space: pre-line;
}
</style>
