<template>
    <div class="quick-entry" :class="{ 'quick-entry-typing-text': descriptionFocused }">
        <div class="quick-entry-top">
            <f7-segmented strong round class="quick-entry-type">
                <f7-button round :text="tt(item.name)" :active="transaction.type === item.type" :key="item.type"
                           :disabled="!isAdd && transaction.type !== item.type"
                           v-for="item in types" @click="transaction.type = item.type"></f7-button>
            </f7-segmented>

            <a href="#" class="quick-entry-amount" :class="amountClass" :aria-label="`${tt(amountTitle)} ${amountText}`"
               @click.prevent="openPad" v-if="!deviceKeyboard">{{ amountText }}</a>
            <!-- Device keyboard: the digits are typed in a clear field over the formatted amount. -->
            <div class="quick-entry-device" v-else>
                <button type="button" class="quick-entry-key" :aria-label="tt('Two zeros')"
                        @pointerdown.prevent @mousedown.prevent @click="typeTwoZeros">00</button>
                <label class="quick-entry-amount" :class="amountClass">
                    <span aria-hidden="true">{{ amountText }}</span>
                    <input ref="deviceInput" type="text" inputmode="numeric" pattern="[0-9]*" enterkeyhint="done" autocomplete="off"
                           :aria-label="`${tt(amountTitle)} ${amountText}`"
                           @input="typeAmount(($event.target as HTMLInputElement).value)"
                           @focus="keepCaretAtEnd" @click="keepCaretAtEnd"
                           @keydown.enter="($event.target as HTMLInputElement).blur()" />
                </label>
                <button type="button" class="quick-entry-key" @click="deviceInput?.blur()">OK</button>
            </div>
            <a href="#" class="quick-entry-second-amount" v-if="secondAmountText"
               @click.prevent="emit('destination-amount')">{{ tt(secondAmountTitle) }}: {{ secondAmountText }}</a>

            <!-- Where the money comes from or goes to: the same place for the three types. -->
            <div class="quick-entry-accounts" :class="{ 'quick-entry-swapped': typeChanged }">
                <a href="#" class="quick-entry-field ebk-press" :key="field.role" v-for="field in accountFields"
                   @click.prevent="field.role === 'source' ? emit('source-account') : emit('destination-account')">
                    <span :class="getItemBadgeClass('account', field.account)" v-if="field.account">
                        <ItemIcon :icon-type="getIconType('account', field.account.iconType)" :icon-id="field.account.icon" :color="field.account.color"></ItemIcon>
                    </span>
                    <f7-icon f7="creditcard" aria-hidden="true" v-else></f7-icon>
                    <span class="quick-entry-field-text">
                        <span class="quick-entry-field-label">{{ tt(field.label) }}</span>
                        <span class="quick-entry-field-value">{{ field.name }}</span>
                    </span>
                    <span class="quick-entry-field-note">{{ field.note }}</span>
                    <f7-icon class="quick-entry-field-more" f7="chevron_down" aria-hidden="true"></f7-icon>
                </a>
            </div>

            <div class="quick-entry-line" v-if="transaction.type !== TransactionType.Transfer">
                <div class="quick-entry-frequent" v-if="!transaction.sourceAmount && frequentEntries.length">
                    <f7-chip class="ebk-press" :key="entry.comment" :text="entry.label"
                             v-for="entry in frequentEntries" @click="useFrequentEntry(entry)"></f7-chip>
                </div>
                <div class="quick-entry-effect quick-entry-effect-warning" role="status" v-else-if="categoryMissing">
                    {{ tt('Choose a category') }}
                </div>
                <div class="quick-entry-effect" :class="`quick-entry-effect-${effect.level}`" role="status" v-else-if="effect">
                    <f7-icon f7="exclamationmark_triangle_fill" aria-hidden="true" v-if="effect.level !== 'ok'"></f7-icon>
                    <span>{{ effect.text }}</span>
                </div>
            </div>

            <div class="quick-entry-categories" :key="transaction.type"
                 :class="{ 'quick-entry-categories-missing': categoryMissing, 'quick-entry-swapped': typeChanged }"
                 v-if="transaction.type !== TransactionType.Transfer">
                <a href="#" class="quick-entry-category ebk-press" :class="{ 'quick-entry-category-selected': tile.id === selectedCategoryId }"
                   :aria-pressed="tile.id === selectedCategoryId" :key="tile.id"
                   v-for="tile in tiles" @click.prevent="selectCategory(tile.id)">
                    <span class="quick-entry-badge ebk-tone-badge ebk-tone--primary">
                        <ItemIcon :icon-type="getCategoryIconType(tile.iconType)" :icon-id="tile.icon" :color="tile.color"></ItemIcon>
                    </span>
                    <span class="quick-entry-category-name">{{ tile.name }}</span>
                </a>
                <a href="#" class="quick-entry-category quick-entry-all ebk-press" @click.prevent="emit('categories')">
                    <span class="quick-entry-badge"><f7-icon f7="square_grid_2x2" aria-hidden="true"></f7-icon></span>
                    <span class="quick-entry-category-name">{{ tt('All categories short') }}</span>
                </a>
            </div>

            <div class="quick-entry-note">
                <label class="quick-entry-description">
                    <f7-icon f7="pencil" aria-hidden="true"></f7-icon>
                    <input type="text" autocomplete="off" enterkeyhint="done" :aria-label="tt('Description')"
                           :placeholder="tt('Description (optional)')" :value="transaction.comment"
                           @input="transaction.comment = ($event.target as HTMLInputElement).value"
                           @focus="descriptionFocused = true" @blur="descriptionFocused = false"
                           @keydown.enter="($event.target as HTMLInputElement).blur()" />
                </label>
                <slot name="note" />
            </div>
            <a href="#" class="quick-entry-suggestion" v-if="suggestion" @click.prevent="emit('suggestion')">
                {{ tt('format.misc.useSuggestedCategory', { name: suggestion }) }}
            </a>

            <div class="quick-entry-buttons">
                <f7-button round class="quick-entry-button" icon-f7="calendar" :text="dateText" @click="emit('date')"></f7-button>
                <f7-button round class="quick-entry-button quick-entry-tags" icon-f7="number" :text="tagsText" @click="emit('tags')"></f7-button>
                <f7-button round class="quick-entry-button" icon-f7="chevron_down" :text="tt('Details')" @click="emit('details')"></f7-button>
            </div>
        </div>

        <!-- Save keeps the focus, so the keyboard does not close under the finger, and stays above it. -->
        <div class="quick-entry-bottom" :style="keyboardInset ? { marginBottom: `${keyboardInset}px` } : undefined"
             @pointerdown="keepKeyboard" @mousedown="keepKeyboard">
            <amount-pad ref="pad" v-model="transaction.sourceAmount" :currency="currency"
                        :min-value="TRANSACTION_MIN_AMOUNT" :max-value="TRANSACTION_MAX_AMOUNT"
                        @display="padDisplay = $event" v-if="padOpen && !deviceKeyboard" />
            <f7-button large fill round class="quick-entry-save" :class="{ 'quick-entry-save-empty': !transaction.sourceAmount && !padDisplay }"
                       :disabled="saving" :text="tt('Save')" @click="trySave"></f7-button>
        </div>
    </div>
</template>

<script setup lang="ts">
import AmountPad from './AmountPad.vue';

import { ref, computed, watch, nextTick, useTemplateRef, onMounted, onUnmounted } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import { useSettingsStore } from '@/stores/setting.ts';
import { useAccountsStore } from '@/stores/account.ts';
import { useTransactionCategoriesStore } from '@/stores/transactionCategory.ts';
import { useFinanceLimitStatusStore } from '@/stores/financeLimitStatus.ts';

import { CategoryType } from '@/core/category.ts';
import { TransactionType } from '@/core/transaction.ts';
import { TRANSACTION_MAX_AMOUNT, TRANSACTION_MIN_AMOUNT } from '@/consts/transaction.ts';
import { ALL_CURRENCIES } from '@/consts/currency.ts';
import type { Account } from '@/models/account.ts';
import type { Transaction } from '@/models/transaction.ts';
import type { TransactionCategory } from '@/models/transaction_category.ts';

import { getCategoryIconType, getIconType } from '@/lib/icon.ts';
import { getItemBadgeClass } from '@/lib/tone.ts';
import { getEntryAccountLabel } from '@/lib/finance_entry_account.ts';
import { parseBigDecimal } from '@/lib/numeral.ts';
import { getTypedAmount, getTypedAmountDigits } from '@/lib/finance_typed_amount.ts';
import { isiOS } from '@/lib/ui/mobile.ts';
import { parseDateTimeFromUnixTimeWithTimezoneOffset } from '@/lib/datetime.ts';
import { getLimitEffect } from '@/lib/finance_limit_effect.ts';
import type { FrequentEntry } from '@/lib/finance_frequent_entries.ts';

const props = defineProps<{
    isAdd: boolean;
    saving: boolean;
    frequentEntries: FrequentEntry[];
    suggestion?: string;
    sourceAccountName: string;
    destinationAccountName: string;
    dateText: string;
    tagsText: string;
    accountBalanceText: (account: Account) => string;
}>();

const emit = defineEmits<{
    (e: 'save'): void;
    (e: 'frequent', entry: FrequentEntry): void;
    (e: 'suggestion'): void;
    (e: 'categories'): void;
    (e: 'source-account'): void;
    (e: 'destination-account'): void;
    (e: 'destination-amount'): void;
    (e: 'date'): void;
    (e: 'tags'): void;
    (e: 'details'): void;
}>();

const transaction = defineModel<Transaction>({ required: true });

const { tt, formatAmountToLocalizedNumeralsWithCurrency } = useI18n();

const accountsStore = useAccountsStore();
const categoriesStore = useTransactionCategoriesStore();
const limitStatusStore = useFinanceLimitStatusStore();

const pad = useTemplateRef<InstanceType<typeof AmountPad>>('pad');

const types = [
    { type: TransactionType.Expense, name: 'Expense' },
    { type: TransactionType.Income, name: 'Income' },
    { type: TransactionType.Transfer, name: 'Transfer' }
];

// A new entry is typed right away; an existing one opens with the pad closed.
const padOpen = ref<boolean>(props.isAdd);
// the sum being typed, such as "10 + 5"
const padDisplay = ref<string>('');
const descriptionFocused = ref<boolean>(false);
// The fields only fade in after a change of type, not when the screen opens.
const typeChanged = ref<boolean>(false);
const triedWithoutCategory = ref<boolean>(false);
const pickedCategoryId = ref<string>('');

// What the month already counts of the expense being edited.
const originalAmount = props.isAdd ? 0 : transaction.value.sourceAmount;
const originalCategoryId = props.isAdd ? '' : transaction.value.expenseCategoryId;

const currency = computed<string>(() => accountsStore.allAccountsMap[transaction.value.sourceAccountId]?.currency ?? '');
const destinationCurrency = computed<string>(() => accountsStore.allAccountsMap[transaction.value.destinationAccountId]?.currency ?? '');

function format(amount: number, currencyCode: string): string {
    return formatAmountToLocalizedNumeralsWithCurrency(parseBigDecimal(amount), currencyCode || undefined);
}

const amountText = computed<string>(() => padDisplay.value || format(transaction.value.sourceAmount, currency.value));
const amountTitle = computed<string>(() => transaction.value.type === TransactionType.Income ? 'Income Amount' : (transaction.value.type === TransactionType.Transfer ? 'Transfer Out Amount' : 'Expense Amount'));
const amountClass = computed<string>(() => transaction.value.type === TransactionType.Expense ? 'text-expense' : (transaction.value.type === TransactionType.Income ? 'text-income' : ''));
const secondAmountTitle = 'Transfer In Amount';
const secondAmountText = computed<string>(() => transaction.value.type === TransactionType.Transfer && currency.value && destinationCurrency.value && destinationCurrency.value !== currency.value
    ? format(transaction.value.destinationAmount, destinationCurrency.value) : '');

const accountFields = computed(() => {
    const isTransfer = transaction.value.type === TransactionType.Transfer;
    const roles: { role: 'source' | 'destination', id: string, name: string }[] = [
        { role: 'source', id: transaction.value.sourceAccountId, name: props.sourceAccountName }
    ];

    if (isTransfer) {
        roles.push({ role: 'destination', id: transaction.value.destinationAccountId, name: props.destinationAccountName });
    }

    return roles.map(({ role, id, name }) => {
        const account = accountsStore.allAccountsMap[id];

        return {
            role,
            account,
            name,
            label: getEntryAccountLabel(transaction.value.type, role === 'destination', account),
            note: account ? props.accountBalanceText(account) : ''
        };
    });
});

const categoryType = computed<CategoryType>(() => transaction.value.type === TransactionType.Income ? CategoryType.Income : CategoryType.Expense);

const selectedCategoryId = computed<string>(() => transaction.value.type === TransactionType.Income ? transaction.value.incomeCategoryId : transaction.value.expenseCategoryId);

// Entries are saved in subcategories.
const pickableCategories = computed<TransactionCategory[]>(() => (categoriesStore.allTransactionCategories[categoryType.value] ?? [])
    .filter(primary => !primary.hidden)
    .flatMap(primary => (primary.subCategories ?? []).filter(sub => !sub.hidden)));

// Seven tiles: the categories of the frequent entries first, then the person's own order. One chosen
// in "All" takes the first place; tapping a tile does not move it.
const tiles = computed<TransactionCategory[]>(() => {
    const byId = new Map(pickableCategories.value.map(category => [category.id, category]));
    const ordered = new Set<TransactionCategory>();

    for (const id of [...props.frequentEntries.map(entry => entry.categoryId), ...byId.keys()]) {
        const category = byId.get(id);

        if (category) {
            ordered.add(category);
        }
    }

    let result = [...ordered].slice(0, 7);
    const chosen = byId.get(pickedCategoryId.value) ?? byId.get(selectedCategoryId.value);

    if (chosen && !result.includes(chosen)) {
        result = [chosen, ...result.slice(0, 6)];
    }

    return result;
});

const categoryMissing = computed<boolean>(() => triedWithoutCategory.value && !selectedCategoryId.value && transaction.value.type !== TransactionType.Transfer);

const effect = computed<{ level: string, text: string } | null>(() => {
    if (transaction.value.type !== TransactionType.Expense || !selectedCategoryId.value || !transaction.value.sourceAmount) {
        return null;
    }

    const date = parseDateTimeFromUnixTimeWithTimezoneOffset(transaction.value.time, transaction.value.utcOffset);
    const now = new Date();

    // The limit status is the one of the current month.
    if (date.getGregorianCalendarYear() !== now.getFullYear() || date.getGregorianCalendarMonth() !== now.getMonth() + 1) {
        return null;
    }

    const categories = categoriesStore.allTransactionCategoriesMap;
    const result = getLimitEffect(limitStatusStore.currentMonthItems, selectedCategoryId.value,
        categories[selectedCategoryId.value]?.parentId, transaction.value.sourceAmount,
        selectedCategoryId.value === originalCategoryId ? originalAmount : 0);

    if (!result) {
        return null;
    }

    const category = categories[result.categoryId]?.name ?? '';
    const amount = format(result.amount, currency.value);

    return {
        level: result.level,
        text: tt(result.level === 'over' ? 'format.misc.entryPassesLimit' : 'format.misc.entryLeavesInLimit', { category, amount })
    };
});

function selectCategory(id: string): void {
    if (transaction.value.type === TransactionType.Income) {
        transaction.value.incomeCategoryId = id;
    } else {
        transaction.value.expenseCategoryId = id;
    }
}

function openPad(): void {
    padOpen.value = true;
}

const deviceKeyboard = computed<boolean>(() => useSettingsStore().appSettings.useDeviceKeyboardForAmount);
const deviceInput = useTemplateRef<HTMLInputElement>('deviceInput');
const keyboardInset = ref<number>(0);
const fraction = computed<number>(() => ALL_CURRENCIES[currency.value]?.fraction ?? 2);

function syncDeviceInput(): void {
    const input = deviceInput.value;
    const digits = getTypedAmountDigits(transaction.value.sourceAmount, fraction.value);

    if (input && input.value !== digits) {
        input.value = digits;
    }
}

function typeAmount(text: string): void {
    const amount = getTypedAmount(text, fraction.value, TRANSACTION_MAX_AMOUNT, transaction.value.sourceAmount);

    if (amount !== undefined) {
        transaction.value.sourceAmount = amount;
    }

    // puts back the digits that count, such as without leading zeros
    if (deviceInput.value) {
        deviceInput.value.value = getTypedAmountDigits(transaction.value.sourceAmount, fraction.value);
    }
}

function typeTwoZeros(): void {
    typeAmount(`${getTypedAmountDigits(transaction.value.sourceAmount, fraction.value)}00`);
}

function keepCaretAtEnd(): void {
    const input = deviceInput.value;
    input?.setSelectionRange(input.value.length, input.value.length);
}

function keepKeyboard(event: Event): void {
    if (deviceKeyboard.value) {
        event.preventDefault();
    }
}

// The part of the window that the keyboard covers.
function measureKeyboard(): void {
    const viewport = window.visualViewport;
    const covered = viewport && deviceKeyboard.value ? window.innerHeight - viewport.height - viewport.offsetTop : 0;
    // smaller differences are the browser's own bars
    keyboardInset.value = covered > 120 ? Math.round(covered) : 0;
}

let focusTimer: number | undefined;

onMounted(() => {
    window.visualViewport?.addEventListener('resize', measureKeyboard);
    window.visualViewport?.addEventListener('scroll', measureKeyboard);
    syncDeviceInput();

    // iOS only opens the keyboard on a tap, and focusing without one gets in the way of that tap.
    if (props.isAdd && deviceKeyboard.value && !isiOS()) {
        focusTimer = window.setTimeout(() => deviceInput.value?.focus(), 300);
    }
});

onUnmounted(() => {
    window.visualViewport?.removeEventListener('resize', measureKeyboard);
    window.visualViewport?.removeEventListener('scroll', measureKeyboard);
    window.clearTimeout(focusTimer);
});

watch([() => transaction.value.sourceAmount, fraction], syncDeviceInput, { flush: 'post' });

function useFrequentEntry(entry: FrequentEntry): void {
    emit('frequent', entry);
    nextTick(() => pad.value?.reset());
}

function trySave(): void {
    if (pad.value && !pad.value.finish()) {
        return;
    }

    if (!transaction.value.sourceAmount) {
        padOpen.value = true;
        deviceInput.value?.focus();
        return;
    }

    if (transaction.value.type !== TransactionType.Transfer && !selectedCategoryId.value) {
        triedWithoutCategory.value = true;
        return;
    }

    nextTick(() => emit('save'));
}

watch(() => transaction.value.type, () => {
    typeChanged.value = true;
});

// A category picked in the full list takes the first tile.
watch(selectedCategoryId, id => {
    if (id && !tiles.value.some(tile => tile.id === id)) {
        pickedCategoryId.value = id;
    }
}, { flush: 'pre' });

limitStatusStore.loadCurrentMonthStatus();
</script>

<style>
.quick-entry {
    display: flex;
    flex: 1;
    flex-direction: column;
    min-height: 0;
}

.quick-entry-top {
    display: flex;
    flex: 1;
    flex-direction: column;
    gap: 8px;
    min-height: 0;
    overflow-y: auto;
    padding: 4px calc(16px + var(--f7-safe-area-right)) 8px calc(16px + var(--f7-safe-area-left));
}

.quick-entry-top > * {
    flex: 0 0 auto;
}

.quick-entry-amount {
    display: block;
    text-align: center;
    font-size: 44px;
    line-height: 52px;
    font-weight: 700;
    white-space: nowrap;
    color: var(--f7-text-color);
}

.quick-entry-second-amount {
    text-align: center;
}

.quick-entry-device {
    display: flex;
    align-items: center;
    gap: 8px;
}

.quick-entry-device .quick-entry-amount {
    position: relative;
    flex: 1;
    min-width: 0;
    overflow: hidden;
}

.quick-entry-device input {
    position: absolute;
    inset: 0;
    width: 100%;
    font-size: 16px; /* smaller makes iOS zoom in */
    opacity: 0;
}

.quick-entry-device:focus-within .quick-entry-amount {
    border-bottom: 2px solid var(--f7-theme-color);
}

.quick-entry-key {
    flex: 0 0 48px;
    width: 48px;
    height: 36px;
    border: 0;
    border-radius: 18px;
    background: var(--f7-list-strong-bg-color);
    color: var(--f7-theme-color);
    font: inherit;
    font-weight: 700;
    touch-action: manipulation;
}

.quick-entry-line {
    display: flex;
    align-items: center;
    justify-content: center;
    height: 36px;
}

.quick-entry-frequent {
    display: flex;
    gap: 8px;
    width: 100%;
    overflow-x: auto;
    scrollbar-width: none;
}

.quick-entry-frequent .chip {
    flex: 0 0 auto;
    height: 32px;
    background: var(--f7-list-strong-bg-color);
}

.quick-entry-effect {
    display: flex;
    align-items: center;
    gap: 6px;
    min-width: 0;
    font-size: 13px;
    font-weight: 600;
    color: var(--f7-list-item-footer-text-color);
}

.quick-entry-effect i {
    font-size: 16px;
}

.quick-entry-effect span {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
}

.quick-entry-effect-over {
    color: var(--f7-color-red);
}

.quick-entry-effect-warning {
    color: #8a5a00;
}

.dark .quick-entry-effect-warning {
    color: #f2b134;
}

.quick-entry-categories {
    display: grid;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    gap: 4px;
}

.quick-entry-category {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 4px;
    padding: 6px 0;
    border: 2px solid transparent;
    border-radius: 14px;
    color: var(--f7-text-color);
    font-size: 12px;
}

.quick-entry-categories-missing .quick-entry-category {
    border-color: #f2b134;
}

.quick-entry-category-selected {
    border-color: var(--f7-theme-color);
    background: rgba(var(--f7-theme-color-rgb), 0.12);
    font-weight: 700;
}

.quick-entry-badge {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 40px;
    height: 40px;
    border-radius: 12px;
}

.quick-entry-all .quick-entry-badge {
    background: rgba(var(--f7-theme-color-rgb), 0.12);
    color: var(--f7-theme-color);
}

.quick-entry-category-name {
    max-width: 100%;
    overflow: hidden;
    display: -webkit-box;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    line-height: 15px;
    text-align: center;
    overflow-wrap: anywhere;
}

.quick-entry-accounts {
    display: flex;
    flex-direction: column;
    gap: 6px;
}

.quick-entry-field {
    display: flex;
    gap: 10px;
    align-items: center;
    min-height: 48px;
    padding: 0 12px;
    border-radius: 14px;
    background: var(--f7-list-strong-bg-color);
    color: var(--f7-text-color);
}

.quick-entry-field > :first-child {
    display: flex;
    flex: 0 0 32px;
    align-items: center;
    justify-content: center;
    height: 32px;
    border-radius: 10px;
}

.quick-entry-field-text {
    display: flex;
    flex: 1;
    flex-direction: column;
    min-width: 0;
    line-height: 18px;
}

.quick-entry-field-label,
.quick-entry-field-note {
    font-size: 13px;
    color: var(--f7-list-item-footer-text-color);
}

.quick-entry-field-note {
    white-space: nowrap;
}

.quick-entry-field-value {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-weight: 600;
}

.quick-entry-field .quick-entry-field-more {
    font-size: 14px;
    opacity: 0.5;
}

/* The slot sits beside the description and takes its own line when it needs more room. */
.quick-entry-note {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
}

.quick-entry-description {
    flex: 1;
    min-width: 0;
    display: flex;
    align-items: center;
    gap: 10px;
    min-height: 44px;
    padding: 0 16px;
    border-radius: 14px;
    background: var(--f7-list-strong-bg-color);
}

.quick-entry-description i {
    font-size: 18px;
    opacity: 0.6;
}

.quick-entry-description input {
    flex: 1;
    min-width: 0;
    font-size: 16px;
    color: var(--f7-text-color);
}

.quick-entry-suggestion {
    font-size: 13px;
}

.quick-entry-buttons {
    display: flex;
    gap: 8px;
}

.quick-entry-top .quick-entry-type {
    align-self: stretch;
}

.quick-entry-type .button {
    padding: 0 6px;
}

.quick-entry-buttons .quick-entry-button {
    flex: 0 0 auto;
    width: auto;
    min-width: 0;
    height: 36px;
    padding: 0 10px;
    background: var(--f7-list-strong-bg-color);
    color: var(--f7-text-color);
    text-transform: none;
}

.quick-entry-buttons .quick-entry-tags {
    flex: 0 1 auto;
}

.quick-entry-button i {
    font-size: 16px;
}

.quick-entry-button span {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
}

.quick-entry-bottom {
    padding: 0 calc(16px + var(--f7-safe-area-right)) calc(8px + var(--f7-safe-area-bottom)) calc(16px + var(--f7-safe-area-left));
}

.quick-entry-bottom .quick-entry-save {
    height: 50px;
    margin-top: 6px;
}

.quick-entry-save-empty {
    opacity: 0.4;
}

/* The phone keyboard covers the number pad while the description is typed. */
.quick-entry-typing-text .amount-pad {
    display: none;
}

/* Phones without height to spare: tighter spacing, so the account field costs no category. */
@media (max-height: 800px) {
    .quick-entry-top {
        gap: 5px;
        padding-top: 0;
        padding-bottom: 4px;
    }

    .quick-entry-amount {
        font-size: 38px;
        line-height: 42px;
    }

    .quick-entry-line {
        height: 24px;
    }

    .quick-entry-category {
        gap: 2px;
        padding: 2px 0;
    }

    .quick-entry-badge {
        width: 36px;
        height: 36px;
    }

    .quick-entry-field {
        min-height: 44px;
    }

    .quick-entry-description {
        min-height: 40px;
    }

    .quick-entry-buttons .quick-entry-button {
        height: 32px;
    }

    .quick-entry .amount-pad .amount-pad-key {
        height: 40px;
    }

    .quick-entry-bottom .quick-entry-save {
        height: 46px;
    }
}

@media (max-height: 720px) {
    .quick-entry-category:nth-child(n+4):not(.quick-entry-all) {
        display: none;
    }

}

.quick-entry-frequent .chip {
    max-width: 80%;
}

.quick-entry-frequent .chip-label {
    overflow: hidden;
    text-overflow: ellipsis;
}

/* Another type: only what changed fades in. The amount and the pad stay still. */
@media (prefers-reduced-motion: no-preference) {
    :root:not(.ebk-still) .quick-entry-swapped {
        animation: quick-entry-swap 160ms ease-out;
    }
}

@keyframes quick-entry-swap {
    from {
        opacity: 0.2;
    }
}
</style>
