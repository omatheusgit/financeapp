<template>
    <v-dialog width="520" v-model="opened">
        <v-card class="pa-2">
            <template #title>{{ tt('reserve.dialogTitle') }}</template>
            <v-card-text>
                <div class="text-medium-emphasis mb-4">{{ tt('reserve.costHint') }} <template v-if="suggestion">{{ suggestion }}</template></div>
                <v-row>
                    <v-col cols="12">
                        <amount-input :label="tt('reserve.costLabel')" :currency="ui.defaultCurrency.value" :show-currency="true"
                                      :persistent-placeholder="true" v-model="cost" />
                    </v-col>
                    <v-col cols="12" sm="6">
                        <v-text-field type="text" inputmode="numeric" :label="tt('reserve.greenLabel')" v-model="form.greenText" />
                    </v-col>
                    <v-col cols="12" sm="6">
                        <v-text-field type="text" inputmode="numeric" :label="tt('reserve.fullLabel')" v-model="form.fullText" />
                    </v-col>
                </v-row>
                <div class="text-error" v-if="!settings">{{ tt('reserve.invalid') }}</div>
            </v-card-text>
            <v-card-actions class="justify-end">
                <v-btn variant="text" :disabled="submitting" @click="opened = false">{{ tt('Cancel') }}</v-btn>
                <v-btn data-enter-submit color="primary" variant="flat" :loading="submitting" :disabled="!settings || submitting" @click="save">{{ tt('Save') }}</v-btn>
            </v-card-actions>
        </v-card>
    </v-dialog>
</template>

<script setup lang="ts">
import { useReserveSettings } from '@/views/base/finance/save/reserveSettings.ts';
import { useDesktopSaveUi, useCentsModel } from './ui.ts';

import { computed } from 'vue';

const emit = defineEmits<{ changed: [] }>();

const ui = useDesktopSaveUi();
const { tt } = ui;

const { opened, submitting, form, settings, suggestion, open, save } = useReserveSettings(ui, emit);

const cost = useCentsModel(computed({ get: () => form.value.costText, set: text => form.value.costText = text }));

defineExpose({ open });
</script>
