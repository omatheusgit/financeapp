<template>
    <f7-popup class="save-goal-form" push swipe-to-close :opened="opened" @popup:closed="opened = false">
        <f7-page>
            <f7-navbar>
                <f7-nav-left><f7-link popup-close :text="tt('Cancel')"></f7-link></f7-nav-left>
                <f7-nav-title :title="editing ? tt('Edit goal') : tt('New goal')"></f7-nav-title>
                <f7-nav-right>
                    <f7-link :class="{ disabled: !canSubmit || submitting }" :text="tt('Save')" @click="submit"></f7-link>
                </f7-nav-right>
            </f7-navbar>
            <f7-list strong inset dividers>
                <f7-list-input type="text" :label="tt('Goal name')" :placeholder="tt('e.g. Trip')" maxlength="255"
                               :value="name" @input="name = $event.target.value" />
                <f7-list-input type="text" inputmode="decimal" :label="tt('Target amount')"
                               :value="targetText" @input="targetText = $event.target.value" />
                <f7-list-input type="date" :label="tt('Target date (optional)')"
                               :value="targetDate" @input="targetDate = $event.target.value" />
                <f7-list-input type="select" :label="tt('Status')" v-if="editing"
                               :value="status" @change="status = $event.target.value">
                    <option value="active">{{ tt('Goal status active') }}</option>
                    <option value="done">{{ tt('Goal status done') }}</option>
                    <option value="archived">{{ tt('Goal status archived') }}</option>
                </f7-list-input>
                <template v-if="!editing">
                    <f7-list-button :title="tt('challengeUse')" :aria-expanded="challengeOpen" @click="challengeOpen = !challengeOpen" />
                    <template v-if="challengeOpen">
                        <f7-list-input type="text" inputmode="decimal" :label="tt('challengeBase')"
                                       :value="challengeBaseText" @input="challengeBaseText = $event.target.value" />
                        <f7-list-item>
                            <template #inner>
                                <div class="width-100">
                                    <f7-button role="button" small tonal :disabled="!challengeBaseCents" :text="tt('challengeFill')" @click="applyChallenge"></f7-button>
                                    <div class="text-color-gray margin-top-half finance-page-hint">{{ challengeHint }}</div>
                                </div>
                            </template>
                        </f7-list-item>
                    </template>
                </template>
            </f7-list>

            <f7-block-title>{{ tt('save.whereIsTheMoney') }}</f7-block-title>
            <f7-list strong inset dividers>
                <f7-list-item radio radio-icon="start" name="goal-place" :key="option.value" :value="option.value"
                              :title="option.title" :footer="choice === option.value ? option.hint : ''" :checked="choice === option.value"
                              @change="choice = option.value" v-for="option in choices" />
            </f7-list>

            <f7-list strong inset dividers v-if="choice === 'account'">
                <f7-list-input type="select" :label="tt('Account')" :value="accountId" @change="accountId = $event.target.value">
                    <option value="">-</option>
                    <option :key="account.id" :value="account.id" v-for="account in placeAccounts">{{ account.name }}</option>
                </f7-list-input>
            </f7-list>

            <template v-if="choice === 'jar'">
                <f7-list strong inset dividers>
                    <f7-list-input type="select" :label="tt('save.jar')" :value="jarId" @change="jarId = $event.target.value">
                        <option value="">-</option>
                        <option :key="box.accountId" :value="box.accountId" v-for="box in boxes">{{ box.name }}</option>
                    </f7-list-input>
                    <f7-list-input type="text" inputmode="decimal" v-if="jarOwner" :label="tt('save.jarOwnerAmount', { name: jarOwner.name })"
                                   :value="ownerText" @input="ownerText = $event.target.value" />
                </f7-list>
                <f7-block class="text-color-gray" v-if="linksJar">{{ tt('save.wholeJarHint') }}</f7-block>
            </template>

            <template v-if="choice === 'newJar'">
                <save-jar-fields v-model="jarFields" />
                <f7-list strong inset dividers>
                    <f7-list-input type="text" inputmode="decimal" :label="tt('save.alreadyHave')" placeholder="0,00"
                                   :value="haveText" @input="haveText = $event.target.value" />
                    <f7-list-input type="select" :label="tt('save.whereNow')" v-if="haveCents"
                                   :value="haveFrom" @change="haveFrom = $event.target.value">
                        <option value="">-</option>
                        <option value="bank">{{ tt('save.atTheBank') }}</option>
                        <option :key="account.id" :value="account.id" v-for="account in sourceAccounts">{{ tt('save.comesFrom', { account: account.name }) }}</option>
                    </f7-list-input>
                </f7-list>
                <f7-block class="text-color-gray" v-if="haveCents">{{ tt('save.onlyRecords') }}</f7-block>
            </template>

            <template v-if="showAlreadySaved">
                <f7-list strong inset dividers>
                    <f7-list-input type="text" inputmode="decimal" :label="tt('Already saved')" placeholder="0,00"
                                   :error-message="tt('save.pendingNoValue')" :error-message-force="valueWithoutPlace"
                                   :value="initialText" @input="initialText = $event.target.value" />
                </f7-list>
            </template>

            <f7-block v-if="editing">
                <f7-button role="button" large tonal color="red" :text="tt('save.deleteGoal')" @click="remove"></f7-button>
            </f7-block>
        </f7-page>
    </f7-popup>
</template>

<script setup lang="ts">
import SaveJarFields from './SaveJarFields.vue';
import { useMissingMoneyPrompt } from './missingMoneyPrompt.ts';
import { useSaveGoalForm } from '@/views/base/finance/save/goalForm.ts';
import { useMobileSaveUi } from './financePageHelpers.ts';
import type { GoalResponse } from '@/models/finance_goal.ts';
import type { SavingsBoxResponse } from '@/models/finance_savings.ts';

const props = defineProps<{ goals: GoalResponse[], boxes: SavingsBoxResponse[] }>();
const emit = defineEmits<{ changed: [] }>();
const ui = useMobileSaveUi();
const { tt } = ui;
const { missing, opened, submitting, editing, name, targetText, targetDate, status, choice, accountId, jarId, ownerText, initialText, jarFields, haveText, haveFrom, challengeBaseText, challengeOpen, choices, sourceAccounts, placeAccounts, jarOwner, linksJar, showAlreadySaved, haveCents, valueWithoutPlace, canSubmit, challengeBaseCents, challengeHint, applyChallenge, submit, remove, open } = useSaveGoalForm(ui, props, emit);
useMissingMoneyPrompt(ui, missing, () => opened.value = false);

defineExpose({ open });
</script>
