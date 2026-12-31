<template>
    <f7-popup push swipe-to-close :opened="opened" @popup:closed="opened = false">
        <f7-page>
            <f7-navbar>
                <f7-nav-left><f7-link popup-close :text="tt('Cancel')"></f7-link></f7-nav-left>
                <f7-nav-title :title="tt('reserve.dialogTitle')"></f7-nav-title>
                <f7-nav-right>
                    <f7-link :class="{ disabled: !settings || submitting }" :text="tt('Save')" @click="save"></f7-link>
                </f7-nav-right>
            </f7-navbar>
            <f7-block class="text-color-gray">{{ tt('reserve.costHint') }} <template v-if="suggestion">{{ suggestion }}</template></f7-block>
            <f7-list strong inset dividers>
                <f7-list-input type="text" inputmode="decimal" :label="tt('reserve.costLabel')"
                               :value="form.costText" @input="form.costText = $event.target.value" />
                <f7-list-input type="text" inputmode="numeric" :label="tt('reserve.greenLabel')"
                               :value="form.greenText" @input="form.greenText = $event.target.value" />
                <f7-list-input type="text" inputmode="numeric" :label="tt('reserve.fullLabel')"
                               :value="form.fullText" @input="form.fullText = $event.target.value" />
            </f7-list>
            <f7-block class="finance-text-over" v-if="!settings">{{ tt('reserve.invalid') }}</f7-block>
        </f7-page>
    </f7-popup>
</template>

<script setup lang="ts">
import { useReserveSettings } from '@/views/base/finance/save/reserveSettings.ts';
import { useMobileSaveUi } from './financePageHelpers.ts';

const emit = defineEmits<{ changed: [] }>();
const ui = useMobileSaveUi();
const { tt } = ui;
const { opened, submitting, form, settings, suggestion, open, save } = useReserveSettings(ui, emit);

defineExpose({ open });
</script>
