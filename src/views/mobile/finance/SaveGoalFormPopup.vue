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
                <template v-if="!editing">
                    <f7-list-input type="text" inputmode="decimal" :label="tt('challengeBase')"
                                   :value="challengeBaseText" @input="challengeBaseText = $event.target.value" />
                    <f7-list-item>
                        <template #inner>
                            <div class="width-100">
                                <f7-button role="button" small tonal :disabled="!challengeBaseCents" :text="tt('challengeUse')" @click="applyChallenge"></f7-button>
                                <div class="text-color-gray margin-top-half finance-page-hint">{{ challengeHint }}</div>
                            </div>
                        </template>
                    </f7-list-item>
                </template>
                <f7-list-input type="date" :label="tt('Target date (optional)')"
                               :value="targetDate" @input="targetDate = $event.target.value" />
                <f7-list-input type="select" :label="tt('Status')" v-if="editing"
                               :value="status" @change="status = $event.target.value">
                    <option value="active">{{ tt('Goal status active') }}</option>
                    <option value="done">{{ tt('Goal status done') }}</option>
                    <option value="archived">{{ tt('Goal status archived') }}</option>
                </f7-list-input>
            </f7-list>

            <f7-block-title>{{ tt('save.whereIsTheMoney') }}</f7-block-title>
            <f7-list strong inset dividers>
                <f7-list-item radio radio-icon="start" name="goal-place" :key="option.value" :value="option.value"
                              :title="option.title" :footer="option.hint" :checked="choice === option.value"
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
                <f7-block class="text-color-gray">{{ tt('save.onlyRecords') }}</f7-block>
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
import { ref, computed } from 'vue';

import SaveJarFields from './SaveJarFields.vue';

import { useI18nUIComponents } from '@/lib/ui/mobile.ts';
import { useMobileFinancePage } from './financePageHelpers.ts';
import { useAccountsStore } from '@/stores/account.ts';

import { DEFAULT_ACCOUNT_COLOR } from '@/consts/color.ts';
import { DEFAULT_ACCOUNT_ICON_ID } from '@/consts/icon.ts';
import { TRANSACTION_MAX_AMOUNT } from '@/consts/transaction.ts';
import type { GoalResponse, GoalStatus } from '@/models/finance_goal.ts';
import type { SavingsBoxResponse } from '@/models/finance_savings.ts';

import services from '@/lib/services.ts';
import { generateRandomUUID } from '@/lib/misc.ts';
import { parseAmountTextToCents } from '@/lib/finance_amount_text.ts';
import { withLinkedAccount } from '@/lib/finance/linked.ts';
import { CHALLENGE_WEEKS, getChallengeEndDate, getChallengeTarget, getChallengeWeekAmount } from '@/lib/finance/challenge52.ts';
import { targetDateToUnixTime, unixTimeToTargetDate } from '@/lib/finance/goals.ts';
import { type GoalPlaceChoice, getJarUse, isAmountWithoutPlace, ownsJar } from '@/lib/finance/save.ts';

import { type JarFields, emptyJarFields, canSaveJarFields, toJarRequest, centsToText } from './saveHelpers.ts';

const props = defineProps<{ goals: GoalResponse[], boxes: SavingsBoxResponse[] }>();
const emit = defineEmits<{ changed: [] }>();

const { showConfirm } = useI18nUIComponents();
const { tt, showToast, defaultCurrency, formatCents, handleError } = useMobileFinancePage();
const accountsStore = useAccountsStore();

const opened = ref<boolean>(false);
const submitting = ref<boolean>(false);
const editing = ref<GoalResponse | null>(null);
const name = ref<string>('');
const targetText = ref<string>('');
const targetDate = ref<string>('');
const status = ref<GoalStatus>('active');
const choice = ref<GoalPlaceChoice>('');
const accountId = ref<string>('');
const jarId = ref<string>('');
const ownerText = ref<string>('');
const initialText = ref<string>('');
const jarFields = ref<JarFields>(emptyJarFields());
const haveText = ref<string>('');
const haveFrom = ref<string>('');
const challengeBaseText = ref<string>('');
// one key per opening of the form, so tapping "Salvar" again never creates a second goal and box
let requestKey = '';

const previousInitial = computed<number>(() => editing.value?.initialAmount ?? 0);

const choices = computed<{ value: GoalPlaceChoice, title: string, hint: string }[]>(() => {
    const all: { value: GoalPlaceChoice, title: string, hint: string }[] = [
        { value: 'account', title: tt('save.place.account'), hint: tt('save.place.accountHint') }
    ];

    if (props.boxes.length) {
        all.push({ value: 'jar', title: tt('save.place.jar'), hint: '' });
    }

    if (!editing.value) {
        all.push({ value: 'newJar', title: tt('save.place.newJar'), hint: tt('save.place.newJarHint') });
    }

    // a goal that already has money somewhere does not go back to having no place
    if (!editing.value || editing.value.placeKind === 'pending' || !editing.value.progress?.noted) {
        all.push({ value: 'pending', title: tt('save.place.pending'), hint: editing.value ? '' : tt('save.place.pendingHint') });
    }

    return all;
});

const sourceAccounts = computed(() => accountsStore.allVisiblePlainAccounts
    .filter(account => account.isAsset && account.currency === defaultCurrency.value));

const placeAccounts = computed(() => {
    const boxIds = new Set(props.boxes.map(box => box.accountId));
    const accounts = accountsStore.allVisiblePlainAccounts.filter(account => account.isAsset && !boxIds.has(account.id));

    return withLinkedAccount(accounts, accountId.value, accountsStore.allAccountsMap);
});

const jarUse = computed(() => getJarUse(props.goals, jarId.value, editing.value?.id ?? ''));
const jarOwner = computed<GoalResponse | undefined>(() => choice.value === 'jar' && jarId.value ? jarUse.value.owner : undefined);
const samePlace = computed<boolean>(() => !!editing.value && choice.value === getChoice(editing.value)
    && (choice.value === 'account' ? accountId.value === editing.value.accountId : choice.value !== 'jar' || jarId.value === editing.value.accountId));
// the goal takes the whole box only when no other goal uses it
const linksJar = computed<boolean>(() => choice.value === 'jar' && !!jarId.value && !samePlace.value && !jarUse.value.owner && !jarUse.value.shared);
const showAlreadySaved = computed<boolean>(() => {
    switch (choice.value) {
        case 'account':
            return true;
        case 'jar':
            return !!jarId.value && !linksJar.value && !(samePlace.value && ownsJar(editing.value!));
        case 'pending':
            return previousInitial.value > 0;
        default:
            return false;
    }
});

const targetCents = computed<number | null>(() => parseAmountTextToCents(targetText.value));
const initialCents = computed<number | null>(() => initialText.value.trim() ? parseAmountTextToCents(initialText.value) : 0);
const haveCents = computed<number>(() => haveText.value.trim() ? parseAmountTextToCents(haveText.value) ?? 0 : 0);
const ownerCents = computed<number | null>(() => ownerText.value.trim() ? parseAmountTextToCents(ownerText.value) : null);
const valueWithoutPlace = computed<boolean>(() => isAmountWithoutPlace(choice.value, initialCents.value ?? 0, previousInitial.value));

const canSubmit = computed<boolean>(() => {
    const target = targetCents.value;

    if (!name.value.trim() || name.value.trim().length > 255
        || target === null || target < 1 || target > TRANSACTION_MAX_AMOUNT
        || (targetDate.value && targetDateToUnixTime(targetDate.value) <= 0)) {
        return false;
    }

    if (showAlreadySaved.value) {
        const initial = initialCents.value;

        if (initial === null || initial < 0 || initial > TRANSACTION_MAX_AMOUNT || valueWithoutPlace.value) {
            return false;
        }
    }

    switch (choice.value) {
        case 'account':
            return !!accountId.value;
        case 'jar':
            return !!jarId.value && (!jarOwner.value || (ownerCents.value !== null && ownerCents.value >= 0));
        case 'newJar':
            return canSaveJarFields(jarFields.value)
                && (!haveText.value.trim() || parseAmountTextToCents(haveText.value) !== null)
                && haveCents.value >= 0 && haveCents.value <= TRANSACTION_MAX_AMOUNT
                && (!haveCents.value || !!haveFrom.value);
        case 'pending':
            return true;
        default:
            return false;
    }
});

const challengeBaseCents = computed<number | null>(() => {
    const cents = parseAmountTextToCents(challengeBaseText.value);
    return cents && cents > 0 ? cents : null;
});
const challengeHint = computed<string>(() => {
    const base = challengeBaseCents.value;

    return base ? tt('challengeHint', {
        first: formatCents(getChallengeWeekAmount(base, 1)),
        last: formatCents(getChallengeWeekAmount(base, CHALLENGE_WEEKS)),
        total: formatCents(getChallengeTarget(base))
    }) : tt('challengeHintEmpty');
});

// Fills the new goal with the 52-week challenge: name, target amount and a date 52 weeks away.
function applyChallenge(): void {
    const base = challengeBaseCents.value;

    if (!base) {
        return;
    }

    name.value = tt('challengeGoalName');
    targetText.value = centsToText(getChallengeTarget(base));
    targetDate.value = getChallengeEndDate(new Date());
}

function getChoice(goal: GoalResponse): GoalPlaceChoice {
    switch (goal.placeKind) {
        case 'jar':
            return 'jar';
        case 'account':
            return 'account';
        default:
            return 'pending';
    }
}

function open(goal?: GoalResponse): void {
    editing.value = goal ?? null;
    name.value = goal?.name ?? '';
    targetText.value = centsToText(goal?.targetAmount ?? 0);
    targetDate.value = unixTimeToTargetDate(goal?.targetUnixTime ?? 0);
    status.value = goal?.status ?? 'active';
    choice.value = goal ? getChoice(goal) : '';
    accountId.value = goal?.placeKind === 'account' ? goal.accountId : '';
    jarId.value = goal?.placeKind === 'jar' ? goal.accountId : '';
    ownerText.value = '';
    initialText.value = centsToText(goal?.initialAmount ?? 0);
    jarFields.value = emptyJarFields();
    haveText.value = '';
    haveFrom.value = '';
    challengeBaseText.value = '';
    requestKey = generateRandomUUID();
    opened.value = true;
}

function submit(): void {
    const target = targetCents.value;

    if (!canSubmit.value || target === null) {
        return;
    }

    const goal = editing.value;
    const fields = {
        name: name.value.trim(),
        icon: goal?.icon && goal.icon !== '0' ? goal.icon : DEFAULT_ACCOUNT_ICON_ID,
        color: goal?.color || DEFAULT_ACCOUNT_COLOR,
        targetAmount: target,
        initialAmount: showAlreadySaved.value ? initialCents.value ?? 0 : previousInitial.value,
        targetUnixTime: targetDate.value ? targetDateToUnixTime(targetDate.value) : 0,
        status: status.value,
        displayOrder: goal?.displayOrder ?? 0
    };
    const fromAccount = haveFrom.value && haveFrom.value !== 'bank' ? haveFrom.value : '';
    const place = choice.value === 'account' ? accountId.value : (choice.value === 'jar' ? jarId.value : '0');

    submitting.value = true;

    const request = choice.value === 'newJar' ? services.addGoalWithJar({
        ...fields,
        jar: {
            name: fields.name.slice(0, 64),
            currency: defaultCurrency.value,
            ...toJarRequest(jarFields.value),
            initialBalance: fromAccount ? 0 : haveCents.value,
            fromAccountId: fromAccount || '0',
            transferAmount: fromAccount ? haveCents.value : 0
        }
    }, requestKey) : (goal ? services.modifyGoal : services.addGoal)({
        ...fields,
        id: goal?.id,
        accountId: place,
        wholeJar: linksJar.value ? true : undefined,
        jarOwnerAmount: jarOwner.value ? ownerCents.value ?? 0 : undefined
    });

    request.then(() => {
        opened.value = false;
        showToast('Goal saved');
        emit('changed');
    }).catch(error => {
        handleError(error, 'Unable to save goal');
    }).finally(() => {
        submitting.value = false;
    });
}

function remove(): void {
    const goal = editing.value;

    if (!goal) {
        return;
    }

    showConfirm('Are you sure you want to delete this goal?', () => {
        services.deleteGoal({ id: goal.id }).then(() => {
            opened.value = false;
            showToast('Goal deleted');
            emit('changed');
        }).catch(error => {
            handleError(error, 'Unable to delete goal');
        });
    });
}

defineExpose({ open });
</script>
