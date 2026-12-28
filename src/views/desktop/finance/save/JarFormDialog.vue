<template>
    <v-dialog width="600" v-model="opened">
        <v-card class="pa-2">
            <template #title>{{ editing ? tt('Edit savings box') : tt('New savings box') }}</template>
            <v-card-text>
                <div class="text-medium-emphasis mb-4" v-if="!editing">{{ tt('savingsBoxAccountHint') }}</div>
                <v-row>
                    <v-col cols="12">
                        <v-select :label="tt('Account')" item-title="name" item-value="id" :disabled="editing"
                                  :no-data-text="tt('No accounts available')" :items="options"
                                  :model-value="accountId || null" @update:model-value="accountId = $event ?? ''" />
                    </v-col>
                    <v-col cols="12" v-if="accountId === NEW_SAVINGS_ACCOUNT">
                        <v-text-field maxlength="64" :label="tt('onboarding.accountName')" v-model="newAccountName" />
                    </v-col>
                </v-row>
                <jar-fields-form v-model="fields" />
                <v-row v-if="!editing">
                    <v-col cols="12" sm="6">
                        <amount-input :label="tt('Initial balance (money you already had)')" :currency="currency" :show-currency="true"
                                      :persistent-placeholder="true" v-model="initial" />
                        <div class="text-caption text-medium-emphasis mt-1">{{ tt('savingsInitialBalanceHint') }}</div>
                    </v-col>
                    <v-col cols="12" sm="6" v-if="initialCents > 0">
                        <v-text-field :label="tt('Initial balance date')" type="date" :max="todayDate()" v-model="initialDate" />
                    </v-col>
                </v-row>
            </v-card-text>
            <v-card-actions>
                <v-btn color="error" variant="text" :disabled="submitting" @click="remove" v-if="editing">{{ tt('save.deleteJar') }}</v-btn>
                <v-spacer />
                <v-btn variant="text" :disabled="submitting" @click="opened = false">{{ tt('Cancel') }}</v-btn>
                <v-btn data-enter-submit color="primary" variant="flat" :loading="submitting" :disabled="!canSubmit || submitting" @click="submit">{{ tt('Save') }}</v-btn>
            </v-card-actions>
        </v-card>
    </v-dialog>
    <confirm-dialog ref="confirmDialog" />
</template>

<script setup lang="ts">
import { computed, useTemplateRef } from 'vue';

import ConfirmDialog from '@/components/desktop/ConfirmDialog.vue';
import JarFieldsForm from './JarFields.vue';

import { useSaveJarForm } from '@/views/base/finance/save/jarForm.ts';
import { NEW_SAVINGS_ACCOUNT } from '@/views/base/finance/savingsNewAccount.ts';
import { useDesktopSaveUi, useCentsModel } from './ui.ts';

import { useAccountsStore } from '@/stores/account.ts';
import type { SavingsBoxResponse } from '@/models/finance_savings.ts';
import { todayDate } from '@/lib/finance/save.ts';

const props = defineProps<{ boxes: SavingsBoxResponse[] }>();
const emit = defineEmits<{ changed: [] }>();

const accountsStore = useAccountsStore();
const confirmDialog = useTemplateRef<InstanceType<typeof ConfirmDialog>>('confirmDialog');
const ui = useDesktopSaveUi(confirmDialog);
const { tt } = ui;

const { opened, submitting, editing, accountId, newAccountName, fields, initialText, initialDate, accountOptions, initialCents, canSubmit, submit, remove, open } = useSaveJarForm(ui, props, emit);

const initial = useCentsModel(initialText);
const currency = computed<string>(() => accountsStore.allAccountsMap[accountId.value]?.currency || ui.defaultCurrency.value);
const options = computed(() => {
    const list = accountOptions.value.map(account => ({ id: account.id, name: account.name }));
    return editing.value ? list : [...list, { id: NEW_SAVINGS_ACCOUNT, name: tt('savingsNewAccountOption') }];
});

defineExpose({ open });
</script>
