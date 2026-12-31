<template>
    <div class="net-worth-split">
        <span class="net-worth-split-part">{{ tt('netWorthAvailable') }} <strong>{{ available }}</strong></span>
        <span class="net-worth-split-part">
            {{ tt('netWorthLocked') }} <strong>{{ locked }}</strong>
            <explain-tip :title="tt('netWorthSplitTitle')" :text="tt('explain.netWorthSplit')" />
        </span>
    </div>
</template>

<script setup lang="ts">
import ExplainTip from './ExplainTip.vue';

import { useI18n } from '@/locales/helpers.ts';

// What can be withdrawn within a day and what cannot, under the net worth total (issue #624).
// Both amounts arrive formatted.
defineProps<{ available: string, locked: string }>();

const { tt } = useI18n();
</script>

<style>
.net-worth-split {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 2px 16px;
    margin-top: 4px;
    font-size: 13px;
    line-height: 20px;
    font-weight: 400;
}

.net-worth-split-part {
    white-space: nowrap;
}
</style>
