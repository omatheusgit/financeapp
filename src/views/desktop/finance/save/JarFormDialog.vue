<template>
    <v-dialog width="600" v-model="opened">
        <v-card class="pa-2">
            <template #title>{{ editing ? tt('Edit savings box') : tt('New savings box') }}</template>
            <v-card-text v-if="removing">
                <template v-if="parent">
                    <div>{{ tt('format.misc.savingsDeleteReturns', { amount: ui.formatCents(boxBalance, currency), name: parent.name }) }}</div>
                </template>
                <template v-else>
                    <div class="mb-3">{{ tt('format.misc.savingsDeleteMoney', { name: accountName, amount: ui.formatCents(boxBalance, currency) }) }}</div>
                    <v-radio-group hide-details :model-value="moving" @update:model-value="setMoving">
                        <v-radio :value="false" :label="tt('format.misc.savingsDeleteKeep', { name: accountName })" />
                        <v-radio :value="true" :label="tt('save.deleteMove')" :disabled="!moveOptions.length" />
                    </v-radio-group>
                    <v-select class="mt-3" item-title="name" item-value="id" :label="tt('save.deleteMoveTo')" :items="moveOptions"
                              :model-value="moveToId || null" @update:model-value="moveToId = $event ?? ''" v-if="moving" />
                </template>
                <div class="text-caption text-medium-emphasis mt-2" v-if="boxYield">{{ tt('format.misc.savingsDeleteYield', { amount: ui.formatCents(boxYield, currency) }) }}</div>
            </v-card-text>
            <v-card-text v-else>
                <v-row>
                    <v-col cols="12" v-if="editing">
                        <v-select :label="tt('Account')" item-title="name" item-value="id" disabled :items="accountOptions"
                                  :model-value="accountId || null" />
                    </v-col>
                    <v-col cols="12" v-else-if="accountOptions.length">
                        <v-select :label="tt('save.jarAccount')" item-title="name" item-value="id" :items="options"
                                  :model-value="accountId" @update:model-value="accountId = $event" />
                    </v-col>
                    <template v-if="creating">
                        <v-col cols="12">
                            <v-text-field maxlength="64" :label="tt('save.jarName')" v-model="name" />
                        </v-col>
                        <v-col cols="12" sm="6">
                            <v-text-field inputmode="decimal" :label="tt('save.howMuch')" placeholder="0,00"
                                          :persistent-placeholder="true" :suffix="currency" v-model="amountText"
                                          :error-messages="amountError ? [tt('Type a valid amount')] : []" />
                        </v-col>
                        <v-col cols="12" sm="6">
                            <v-select :label="tt('save.from')" item-title="name" item-value="id" :items="sources"
                                      :model-value="fromId || null" @update:model-value="fromId = $event ?? ''" />
                        </v-col>
                        <v-col cols="12" class="pt-0" v-if="notEnough">
                            <div class="text-error">{{ tt('format.misc.savingsNotEnough', { name: source?.name ?? '' }) }}</div>
                            <v-btn class="px-0" color="primary" variant="text" @click="solveNotEnough">{{ tt('save.missing.solve') }}</v-btn>
                        </v-col>
                        <v-col cols="12" class="pt-0" v-else-if="source && amountCents > 0">
                            <div class="text-medium-emphasis">
                                {{ tt('format.misc.savingsMovePreview', { amount: ui.formatCents(amountCents, currency), name: source.name, rest: ui.formatCents(sourceBalance - amountCents, currency) }) }}
                            </div>
                        </v-col>
                        <v-col cols="12" sm="6" v-if="fromId === MONEY_OUTSIDE_APP && amountCents > 0">
                            <v-text-field :label="tt('Initial balance date')" type="date" :max="todayDate()" v-model="initialDate" />
                        </v-col>
                    </template>
                </v-row>
                <jar-fields-form v-model="fields" />
            </v-card-text>
            <v-card-actions v-if="removing">
                <v-spacer />
                <v-btn variant="text" :disabled="submitting" @click="removing = false">{{ tt('Cancel') }}</v-btn>
                <v-btn color="error" variant="flat" :loading="submitting" :disabled="submitting || (moving && !moveToId)" @click="confirmRemove">{{ tt(parent ? 'save.deleteReturn' : 'save.deleteJar') }}</v-btn>
            </v-card-actions>
            <v-card-actions v-else>
                <v-btn color="error" variant="text" :disabled="submitting" @click="remove" v-if="editing">{{ tt('save.deleteJar') }}</v-btn>
                <v-spacer />
                <v-btn variant="text" :disabled="submitting" @click="opened = false">{{ tt('Cancel') }}</v-btn>
                <v-btn data-enter-submit color="primary" variant="flat" :loading="submitting" :disabled="!canSubmit || submitting" @click="submit">{{ tt('Save') }}</v-btn>
            </v-card-actions>
        </v-card>
    </v-dialog>
    <confirm-dialog ref="confirmDialog" />
    <missing-money-dialog :missing="missing" @close="missing = null" @saved="reloadAccounts" />
</template>

<script setup lang="ts">
import { computed, ref, watch, useTemplateRef } from 'vue';

import ConfirmDialog from '@/components/desktop/ConfirmDialog.vue';
import JarFieldsForm from './JarFields.vue';

import MissingMoneyDialog from './MissingMoneyDialog.vue';
import { useSaveJarForm, MONEY_OUTSIDE_APP } from '@/views/base/finance/save/jarForm.ts';
import { NEW_SAVINGS_ACCOUNT } from '@/views/base/finance/savingsNewAccount.ts';
import { useDesktopSaveUi } from './ui.ts';

import { useAccountsStore } from '@/stores/account.ts';
import type { SavingsBoxResponse } from '@/models/finance_savings.ts';
import { todayDate } from '@/lib/finance/save.ts';

const props = defineProps<{ boxes: SavingsBoxResponse[] }>();
const emit = defineEmits<{ changed: [] }>();

const accountsStore = useAccountsStore();
const confirmDialog = useTemplateRef<InstanceType<typeof ConfirmDialog>>('confirmDialog');
const ui = useDesktopSaveUi(confirmDialog);
const { tt } = ui;

const {
    opened, submitting, editing, accountId, name, fields, fromId, amountText, initialDate,
    accountOptions, sourceOptions, creating, source, amountCents, sourceBalance, notEnough, amountError, canSubmit, missing, reloadAccounts, solveNotEnough,
    removing, moveToId, moveOptions, parent, boxBalance, boxYield, submit, remove, confirmRemove, open
} = useSaveJarForm(ui, props, emit);

const moving = ref<boolean>(false);
const accountName = computed<string>(() => ui.getAccountName(accountId.value));
const currency = computed<string>(() => accountsStore.allAccountsMap[accountId.value]?.currency || ui.defaultCurrency.value);
const options = computed(() => [
    { id: NEW_SAVINGS_ACCOUNT, name: tt('save.newBoxAccount') },
    ...accountOptions.value.map(account => ({ id: account.id, name: account.name }))
]);
const sources = computed(() => [
    ...sourceOptions.value.map(account => ({ id: account.id, name: account.name })),
    { id: MONEY_OUTSIDE_APP, name: tt('save.alreadyKept') }
]);

watch(removing, () => moving.value = !!parent.value);

function setMoving(value: boolean | null): void {
    moving.value = !!value;
    moveToId.value = '';
}

defineExpose({ open });
</script>
