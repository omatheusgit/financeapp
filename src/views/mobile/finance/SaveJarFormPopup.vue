<template>
    <f7-popup push swipe-to-close :opened="opened" @popup:closed="opened = false">
        <f7-page>
            <f7-navbar>
                <f7-nav-left><f7-link popup-close :text="tt('Cancel')"></f7-link></f7-nav-left>
                <f7-nav-title :title="editing ? tt('Edit savings box') : tt('New savings box')"></f7-nav-title>
                <f7-nav-right>
                    <f7-link :class="{ disabled: !canSubmit || submitting }" :text="tt('Save')" @click="submit"></f7-link>
                </f7-nav-right>
            </f7-navbar>
            <f7-block class="text-color-gray" v-if="!editing">{{ tt('savingsBoxAccountHint') }}</f7-block>
            <f7-list strong inset dividers>
                <f7-list-input type="select" :label="tt('Account')" :disabled="editing"
                               :value="accountId" @change="accountId = $event.target.value">
                    <option value="">-</option>
                    <option :key="account.id" :value="account.id" v-for="account in accountOptions">{{ account.name }}</option>
                    <option :value="NEW_SAVINGS_ACCOUNT" v-if="!editing">{{ tt('savingsNewAccountOption') }}</option>
                </f7-list-input>
                <f7-list-input type="text" maxlength="64" :label="tt('onboarding.accountName')" v-if="accountId === NEW_SAVINGS_ACCOUNT"
                               :value="newAccountName" @input="newAccountName = $event.target.value" />
            </f7-list>
            <save-jar-fields v-model="fields" />
            <template v-if="!editing">
                <f7-list strong inset dividers>
                    <f7-list-input type="text" inputmode="decimal" :label="tt('Initial balance (money you already had)')" placeholder="0,00"
                                   :error-message="tt('Type a valid amount')" :error-message-force="initialError"
                                   :value="initialText" @input="initialText = $event.target.value" />
                    <f7-list-input type="date" v-if="initialCents > 0" :label="tt('Initial balance date')" :max="todayDate()"
                                   :value="initialDate" @input="initialDate = $event.target.value" />
                </f7-list>
                <f7-block class="text-color-gray">{{ tt('savingsInitialBalanceHint') }}</f7-block>
            </template>
            <f7-block class="text-color-gray">{{ tt('savingsLiquidityHint') }}</f7-block>
            <f7-block v-if="editing">
                <f7-button role="button" large tonal color="red" :text="tt('save.deleteJar')" @click="remove"></f7-button>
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

import { NEW_SAVINGS_ACCOUNT, createSavingsAccount } from '@/views/base/finance/savingsNewAccount.ts';
import { TRANSACTION_MAX_AMOUNT } from '@/consts/transaction.ts';
import type { SavingsBoxResponse } from '@/models/finance_savings.ts';

import services from '@/lib/services.ts';
import { parseAmountTextToCents } from '@/lib/finance_amount_text.ts';
import { basisPointsToPercent } from '@/lib/finance/savings.ts';

import { type JarFields, emptyJarFields, canSaveJarFields, toJarRequest, todayDate } from './saveHelpers.ts';

const props = defineProps<{ boxes: SavingsBoxResponse[] }>();
const emit = defineEmits<{ changed: [] }>();

const { showConfirm } = useI18nUIComponents();
const { tt, showToast, defaultCurrency, handleError } = useMobileFinancePage();
const accountsStore = useAccountsStore();

const opened = ref<boolean>(false);
const submitting = ref<boolean>(false);
const editing = ref<boolean>(false);
const accountId = ref<string>('');
const newAccountName = ref<string>('');
const fields = ref<JarFields>(emptyJarFields());
const goalId = ref<string>('0');
const initialText = ref<string>('');
const initialDate = ref<string>(todayDate());

// A box can sit on a hidden account, so editing lists every account; a new box only the free visible assets.
const accountOptions = computed(() => {
    if (editing.value) {
        return accountsStore.allPlainAccounts;
    }

    const used = new Set(props.boxes.map(box => box.accountId));
    return accountsStore.allVisiblePlainAccounts.filter(account => account.isAsset && !used.has(account.id));
});

const initialParsed = computed<number | null>(() => initialText.value.trim() ? parseAmountTextToCents(initialText.value) : 0);
const initialCents = computed<number>(() => initialParsed.value ?? 0);
const initialError = computed<boolean>(() => !editing.value && initialParsed.value === null);

const canSubmit = computed<boolean>(() => !!accountId.value
    && (accountId.value !== NEW_SAVINGS_ACCOUNT || !!newAccountName.value.trim())
    && !initialError.value && initialCents.value <= TRANSACTION_MAX_AMOUNT
    && canSaveJarFields(fields.value));

function open(box?: SavingsBoxResponse): void {
    editing.value = !!box;
    accountId.value = box?.accountId ?? '';
    newAccountName.value = '';
    goalId.value = box?.goalId || '0';
    initialText.value = '';
    initialDate.value = todayDate();
    fields.value = box ? {
        yieldKind: box.yieldKind,
        rate: box.yieldKind === 'none' ? '' : basisPointsToPercent(box.yieldRateBp),
        taxKind: box.taxKind,
        assetClass: box.assetClass || 'reserve',
        liquidityDays: box.liquidityDays,
        redeemRule: box.redeemRule || 'unknown',
        graceDays: box.graceDays,
        maturityDate: box.maturityDate
    } : emptyJarFields();
    opened.value = true;
}

// 0 means "now" (today or no date); a past day is sent as noon local time of that day.
function initialUnixTime(): number {
    if (initialCents.value <= 0 || !initialDate.value || initialDate.value >= todayDate()) {
        return 0;
    }

    const ms = new Date(`${initialDate.value}T12:00:00`).getTime();
    return Number.isNaN(ms) ? 0 : Math.floor(ms / 1000);
}

function submit(): void {
    if (!canSubmit.value) {
        return;
    }

    submitting.value = true;

    const accountReady = accountId.value === NEW_SAVINGS_ACCOUNT
        ? createSavingsAccount(newAccountName.value, defaultCurrency.value).then(id => { accountId.value = id; })
        : Promise.resolve();

    accountReady.then(() => services.saveSavingsBox({
        accountId: accountId.value,
        ...toJarRequest(fields.value),
        goalId: goalId.value,
        initialBalance: editing.value ? 0 : initialCents.value,
        initialUnixTime: editing.value ? 0 : initialUnixTime()
    })).then(() => {
        opened.value = false;
        showToast('Savings box saved');
        accountsStore.updateAccountListInvalidState(true);
        emit('changed');
    }).catch(error => {
        handleError(error, 'Unable to save savings box');
    }).finally(() => {
        submitting.value = false;
    });
}

function remove(): void {
    showConfirm('Are you sure you want to delete this savings box?', () => {
        services.deleteSavingsBox({ accountId: accountId.value }).then(() => {
            opened.value = false;
            showToast('Savings box deleted');
            emit('changed');
        }).catch(error => {
            handleError(error, 'Unable to delete savings box');
        });
    });
}

defineExpose({ open });
</script>
