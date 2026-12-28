<template>
    <v-dialog width="600" v-model="opened">
        <v-card class="pa-2">
            <template #title>{{ editing ? tt('Edit goal') : tt('New goal') }}</template>
            <v-card-text>
                <v-form @submit.prevent="submit">
                    <v-row>
                        <v-col cols="12" sm="8">
                            <v-text-field :label="tt('Goal name')" :placeholder="tt('e.g. Trip')" maxlength="255" v-model="name" />
                        </v-col>
                        <v-col cols="12" sm="4">
                            <icon-select type="account" :all-system-icon-infos="ALL_ACCOUNT_ICONS" :label="tt('Icon')" :color="color"
                                         :icon-type="IconType.System" @update:icon-type="onIconTypeChanged" v-model="icon" />
                        </v-col>
                        <v-col cols="12" sm="6">
                            <amount-input :label="tt('Target amount')" :currency="currency" :show-currency="true"
                                          :persistent-placeholder="true" v-model="target" />
                        </v-col>
                        <v-col cols="12" sm="6">
                            <v-text-field :label="tt('Target date (optional)')" type="date" clearable
                                          :model-value="targetDate" @update:model-value="targetDate = $event ?? ''" />
                        </v-col>
                        <v-col cols="12" class="py-0" v-if="!editing">
                            <v-btn variant="text" class="px-1" :append-icon="challengeOpen ? mdiChevronUp : mdiChevronDown"
                                   :aria-expanded="challengeOpen" @click="challengeOpen = !challengeOpen">{{ tt('challengeUse') }}</v-btn>
                            <div class="my-2" v-if="challengeOpen">
                                <div class="d-flex align-center flex-wrap ga-2">
                                    <v-text-field class="save-challenge-base" density="compact" variant="outlined" hide-details inputmode="decimal"
                                                  :label="tt('challengeBase')" v-model="challengeBaseText" />
                                    <v-btn variant="tonal" :disabled="!challengeBaseCents" @click="applyChallenge">{{ tt('challengeFill') }}</v-btn>
                                </div>
                                <div class="text-caption text-medium-emphasis mt-1">{{ challengeHint }}</div>
                            </div>
                        </v-col>
                        <v-col cols="12" sm="6" v-if="editing">
                            <v-select :label="tt('Status')" item-title="title" item-value="value" :items="statusOptions" v-model="status" />
                        </v-col>
                        <v-col cols="12">
                            <v-radio-group hide-details :label="tt('save.whereIsTheMoney')" v-model="choice">
                                <v-radio :key="option.value" :value="option.value" v-for="option in choices">
                                    <template #label>
                                        <div>
                                            <div>{{ option.title }}</div>
                                            <div class="text-caption" v-if="option.hint && choice === option.value">{{ option.hint }}</div>
                                        </div>
                                    </template>
                                </v-radio>
                            </v-radio-group>
                        </v-col>
                        <v-col cols="12" v-if="choice === 'account'">
                            <v-select :label="tt('Account')" item-title="name" item-value="id" :no-data-text="tt('No accounts available')"
                                      :items="placeAccounts" v-model="accountId" />
                        </v-col>
                        <template v-if="choice === 'jar'">
                            <v-col cols="12">
                                <v-select :label="tt('save.jar')" item-title="name" item-value="accountId" :items="boxes" v-model="jarId" />
                            </v-col>
                            <v-col cols="12" v-if="jarOwner">
                                <v-text-field inputmode="decimal" :label="tt('save.jarOwnerAmount', { name: jarOwner.name })" v-model="ownerText" />
                            </v-col>
                            <v-col cols="12" class="text-medium-emphasis" v-if="linksJar">{{ tt('save.wholeJarHint') }}</v-col>
                        </template>
                        <template v-if="choice === 'newJar'">
                            <v-col cols="12">
                                <jar-fields-form v-model="jarFields" />
                            </v-col>
                            <v-col cols="12" sm="6">
                                <amount-input :label="tt('save.alreadyHave')" :currency="currency" :show-currency="true"
                                              :persistent-placeholder="true" v-model="have" />
                            </v-col>
                            <v-col cols="12" sm="6" v-if="haveCents">
                                <v-select :label="tt('save.whereNow')" item-title="name" item-value="id" :items="haveOptions" v-model="haveFrom" />
                            </v-col>
                            <v-col cols="12" class="text-medium-emphasis" v-if="haveCents">{{ tt('save.onlyRecords') }}</v-col>
                        </template>
                        <v-col cols="12" v-if="showAlreadySaved">
                            <amount-input :label="tt('Already saved')" :currency="currency" :show-currency="true"
                                          :persistent-placeholder="true" v-model="initial" />
                            <div class="text-caption text-error" v-if="valueWithoutPlace">{{ tt('save.pendingNoValue') }}</div>
                        </v-col>
                    </v-row>
                </v-form>
            </v-card-text>
            <v-card-actions>
                <v-btn color="error" variant="text" :disabled="submitting" @click="remove" v-if="editing">{{ tt('save.deleteGoal') }}</v-btn>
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
import { computed, useTemplateRef } from 'vue';
import { mdiChevronDown, mdiChevronUp } from '@mdi/js';

import ConfirmDialog from '@/components/desktop/ConfirmDialog.vue';
import JarFieldsForm from './JarFields.vue';

import MissingMoneyDialog from './MissingMoneyDialog.vue';
import { useSaveGoalForm } from '@/views/base/finance/save/goalForm.ts';
import { useDesktopSaveUi, useCentsModel } from './ui.ts';

import { IconType } from '@/core/icon.ts';
import { ALL_ACCOUNT_ICONS, DEFAULT_ACCOUNT_ICON_ID } from '@/consts/icon.ts';
import type { GoalResponse } from '@/models/finance_goal.ts';
import type { SavingsBoxResponse } from '@/models/finance_savings.ts';

const props = defineProps<{ goals: GoalResponse[], boxes: SavingsBoxResponse[] }>();
const emit = defineEmits<{ changed: [] }>();

const confirmDialog = useTemplateRef<InstanceType<typeof ConfirmDialog>>('confirmDialog');
const ui = useDesktopSaveUi(confirmDialog);
const { tt } = ui;
const currency = computed<string>(() => ui.defaultCurrency.value);

const { missing, reloadAccounts, opened, submitting, editing, name, targetText, targetDate, status, icon, color, choice, accountId, jarId, ownerText, initialText, jarFields, haveText, haveFrom, challengeBaseText, challengeOpen, choices, sourceAccounts, placeAccounts, jarOwner, linksJar, showAlreadySaved, haveCents, valueWithoutPlace, canSubmit, challengeBaseCents, challengeHint, applyChallenge, submit, remove, open } = useSaveGoalForm(ui, props, emit);

const target = useCentsModel(targetText);
const initial = useCentsModel(initialText);
const have = useCentsModel(haveText);

const statusOptions = computed(() => [
    { value: 'active', title: tt('Goal status active') },
    { value: 'done', title: tt('Goal status done') },
    { value: 'archived', title: tt('Goal status archived') }
]);
const haveOptions = computed(() => [
    { id: 'bank', name: tt('save.atTheBank') },
    ...sourceAccounts.value.map(account => ({ id: account.id, name: tt('save.comesFrom', { account: account.name }) }))
]);

function onIconTypeChanged(type: IconType): void {
    // Goals store system icon ids only.
    if (type !== IconType.System) {
        icon.value = DEFAULT_ACCOUNT_ICON_ID;
    }
}

defineExpose({ open });
</script>

<style>
.save-challenge-base {
    max-width: 220px;
}
</style>
