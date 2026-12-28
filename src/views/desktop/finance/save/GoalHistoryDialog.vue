<template>
    <v-dialog width="640" v-model="opened">
        <v-card class="pa-2">
            <template #title>{{ tt('Linked transactions') }}</template>
            <template #subtitle>{{ goal?.name }}</template>
            <v-card-text>
                <div class="text-center py-4" v-if="loading">
                    <v-progress-circular indeterminate size="24" />
                </div>
                <div class="text-center text-medium-emphasis py-4" v-else-if="contributions.length < 1">{{ tt('No linked transactions yet') }}</div>
                <template v-else>
                    <div class="text-title-small mb-1">{{ tt('Contributions by month') }}</div>
                    <v-list density="compact" class="mb-2">
                        <v-list-item :key="row.month" v-for="row in months">
                            <v-list-item-title>{{ formatMonthKey(row.month) }}</v-list-item-title>
                            <template #append>
                                <span :class="row.total < 0 ? 'text-error' : ''">{{ ui.formatCents(row.total) }}</span>
                            </template>
                        </v-list-item>
                    </v-list>
                    <v-divider class="mb-2" />
                    <v-list density="compact">
                        <v-list-item :key="item.id" v-for="item in contributions">
                            <v-list-item-title>{{ getTitle(item) }}</v-list-item-title>
                            <v-list-item-subtitle>{{ getSubtitle(item) }}</v-list-item-subtitle>
                            <template #append>
                                <span class="me-2" :class="item.amount < 0 ? 'text-error' : ''">{{ ui.formatCents(item.amount) }}</span>
                                <v-btn density="compact" variant="text" :icon="true" :aria-label="tt('Remove')" @click="remove(item)">
                                    <v-icon :icon="mdiClose" size="20" />
                                    <v-tooltip activator="parent">{{ tt('Remove') }}</v-tooltip>
                                </v-btn>
                            </template>
                        </v-list-item>
                    </v-list>
                </template>
            </v-card-text>
            <v-card-actions class="justify-end">
                <v-btn variant="text" @click="opened = false">{{ tt('Close') }}</v-btn>
            </v-card-actions>
        </v-card>
    </v-dialog>
</template>

<script setup lang="ts">
import { useSaveGoalHistory } from '@/views/base/finance/save/goalHistory.ts';
import { useDesktopSaveUi } from './ui.ts';

import { mdiClose } from '@mdi/js';

const emit = defineEmits<{ changed: [] }>();

const ui = useDesktopSaveUi();
const { tt } = ui;

const { opened, loading, goal, contributions, months, formatMonthKey, getTitle, getSubtitle, remove, open } = useSaveGoalHistory(ui, emit);

defineExpose({ open });
</script>
