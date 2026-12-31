<template>
    <v-dialog width="520" v-model="opened">
        <v-card class="pa-2" v-if="holding">
            <template #title>{{ tt('investments.delete') }}</template>
            <v-card-text>
                <template v-if="hasMoney">
                    <div class="mb-3">{{ tt('investments.deleteMoney', { name: holding.name, amount: ui.formatCents(holding.value, currency) }) }}</div>
                    <v-radio-group hide-details :model-value="moving" @update:model-value="setMoving(!!$event)">
                        <v-radio :value="false" :label="tt('investments.deleteKeep', { name: holding.name })" />
                        <v-radio :value="true" :label="tt('investments.deleteMove')" :disabled="!accountOptions.length" />
                    </v-radio-group>
                    <v-select class="mt-3" item-title="name" item-value="id" :label="tt('investments.deleteMoveTo')" :items="accountOptions"
                              :model-value="moveToId || null" @update:model-value="moveToId = $event ?? ''" v-if="moving" />
                </template>
                <div v-else>{{ tt('investments.deleteQuestion', { name: holding.name }) }}</div>
                <div class="text-caption text-medium-emphasis mt-3">{{ tt('investments.deleteHint') }}</div>
            </v-card-text>
            <v-card-actions class="justify-end">
                <v-btn variant="text" :disabled="submitting" @click="opened = false">{{ tt('Cancel') }}</v-btn>
                <v-btn color="error" variant="flat" :loading="submitting" :disabled="!canSubmit || submitting" @click="submit">{{ tt('investments.delete') }}</v-btn>
            </v-card-actions>
        </v-card>
    </v-dialog>
</template>

<script setup lang="ts">
import { useInvestmentRemove } from '@/views/base/finance/investments/remove.ts';
import { useDesktopSaveUi } from '../save/ui.ts';

const emit = defineEmits<{ changed: [] }>();

const ui = useDesktopSaveUi();
const { tt } = ui;

const { opened, submitting, holding, moving, moveToId, currency, accountOptions, hasMoney, canSubmit, open, setMoving, submit } = useInvestmentRemove(ui, emit);

defineExpose({ open });
</script>
