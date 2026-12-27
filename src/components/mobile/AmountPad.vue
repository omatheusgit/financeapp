<template>
    <div class="amount-pad">
        <button type="button" class="amount-pad-key" :class="key.class" :aria-label="key.label"
                :key="key.text" v-for="key in keys" @click="press(key.text)">
            <f7-icon f7="delete_left" aria-hidden="true" v-if="key.text === 'delete'"></f7-icon>
            <template v-else>{{ key.text }}</template>
        </button>
    </div>
</template>

<script setup lang="ts">
import { computed, watch } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import { useAmountInput } from './amountInput.ts';

const props = defineProps<{
    modelValue: number;
    minValue?: number;
    maxValue?: number;
    currency?: string;
}>();

const emit = defineEmits<{
    (e: 'update:modelValue', value: number): void;
    // the pending operation as text, empty when there is none
    (e: 'display', value: string): void;
}>();

const { tt } = useI18n();

const {
    previousValue,
    currentSymbol,
    currentValue,
    digits,
    decimalSeparator,
    supportDecimalSeparator,
    currentDisplay,
    inputNum,
    inputDoubleNum,
    inputDecimalSeparator,
    setSymbol,
    backspace,
    resolve,
    getValue,
    reset
} = useAmountInput(props);

interface Key {
    text: string;
    label?: string;
    class?: string;
}

const keys = computed<Key[]>(() => {
    const d = digits.value;
    const num = (value: number): Key => ({ text: d[value] as string });
    const operator = (text: string): Key => ({ text, class: 'amount-pad-operator' });

    return [
        num(1), num(2), num(3), { text: 'delete', label: tt('Delete'), class: 'amount-pad-operator' },
        num(4), num(5), num(6), operator('×'),
        num(7), num(8), num(9), operator('−'),
        { text: supportDecimalSeparator.value ? decimalSeparator.value : '00' }, num(0), operator('='), operator('+')
    ];
});

function press(text: string): void {
    const digit = digits.value.indexOf(text);

    if (digit >= 0) {
        inputNum(digit);
    } else if (text === 'delete') {
        backspace();
    } else if (text === '00') {
        inputDoubleNum(0);
    } else if (text === decimalSeparator.value) {
        inputDecimalSeparator();
    } else if (text === '=') {
        resolve();
    } else {
        setSymbol(text);
    }
}

// Solves what is pending, before saving.
function finish(): boolean {
    return currentSymbol.value ? resolve() : true;
}

watch([currentValue, currentSymbol, previousValue], () => {
    if (currentSymbol.value) {
        emit('display', currentDisplay.value);
        return;
    }

    emit('display', '');
    const value = currentValue.value ? getValue() : 0;

    if (value !== props.modelValue) {
        emit('update:modelValue', value);
    }
});

// The amount set from outside, such as a paste.
watch(() => props.modelValue, value => {
    if (!currentSymbol.value && value !== (currentValue.value ? getValue() : 0)) {
        reset();
    }
});

defineExpose({
    finish,
    reset
});
</script>

<style>
.amount-pad {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr)) minmax(0, 0.7fr);
    gap: 6px;
}

.amount-pad .amount-pad-key {
    height: 44px;
    border: 0;
    border-radius: 10px;
    background: var(--f7-list-strong-bg-color);
    color: var(--f7-text-color);
    font-size: 24px;
    font-weight: 600;
    text-align: center;
    user-select: none;
    touch-action: manipulation;
}

.amount-pad .amount-pad-operator {
    background: transparent;
    font-weight: 400;
    color: var(--f7-list-item-footer-text-color);
}

.amount-pad .amount-pad-key:active {
    background: rgba(var(--f7-theme-color-rgb), 0.2);
}

@media (prefers-reduced-motion: no-preference) {
    .amount-pad .amount-pad-key {
        transition: transform 120ms ease-out;
    }

    .amount-pad .amount-pad-key:active {
        transform: scale(0.94);
    }
}

@media (min-width: 400px) and (min-height: 720px) {
    .amount-pad .amount-pad-key {
        height: 54px;
    }
}
</style>
