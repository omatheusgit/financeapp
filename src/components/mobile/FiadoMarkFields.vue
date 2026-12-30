<template>
    <div class="fiado-mark">
        <label class="fiado-mark-row">
            <span>{{ tt('fiadoMark.switch') }}</span>
            <f7-toggle :checked="marked" @toggle:change="marked = $event" />
        </label>
        <template v-if="marked">
            <input type="text" class="fiado-mark-person" autocomplete="off" enterkeyhint="done" maxlength="64"
                   :aria-label="tt('fiadoMark.person')" :placeholder="tt('fiadoMark.person')"
                   v-model="person" @keydown.enter="($event.target as HTMLInputElement).blur()" />
            <div class="fiado-mark-hint">{{ tt('fiadoMark.hint') }}</div>
        </template>
    </div>
</template>

<script setup lang="ts">
import { useI18n } from '@/locales/helpers.ts';

const marked = defineModel<boolean>({ required: true });
const person = defineModel<string>('person', { required: true });

const { tt } = useI18n();
</script>

<style>
.fiado-mark {
    box-sizing: border-box;
    padding: 0 16px;
    border-radius: 14px;
    background: var(--f7-list-strong-bg-color);
}

/* Beside the description of the quick entry: no extra line, so the buttons below stay in view. */
.quick-entry-note .fiado-mark {
    flex: 0 0 auto;
    padding: 0 10px;
}

/* the placeholder of the description still fits on a 360px screen */
.quick-entry-note:has(.fiado-mark) .quick-entry-description input::placeholder {
    font-size: 14px;
}

.quick-entry-note:has(.fiado-mark) .quick-entry-description {
    gap: 6px;
    padding: 0 10px;
}

.quick-entry-note .fiado-mark:has(.fiado-mark-person) {
    flex-basis: 100%;
}

.fiado-mark-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    min-height: 40px;
}

.fiado-mark-person {
    width: 100%;
    min-height: 40px;
    border-top: 1px solid var(--f7-list-item-border-color);
    font-size: 16px; /* smaller makes iOS zoom in */
    color: var(--f7-text-color);
}

.fiado-mark-hint {
    padding-bottom: 8px;
    font-size: 13px;
    color: var(--f7-list-item-footer-text-color);
}

/* As with the description: the phone keyboard covers the number pad while the name is typed. */
.quick-entry:has(.fiado-mark-person:focus) .amount-pad {
    display: none;
}
</style>
