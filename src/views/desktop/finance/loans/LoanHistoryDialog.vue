<template>
    <v-dialog width="640" scrollable v-model="opened">
        <v-card class="pa-2" v-if="loan">
            <template #title>{{ tt('save.history') }}</template>
            <template #subtitle>{{ loan.person || tt('loan.noName') }}</template>
            <v-card-text>
                <v-list density="compact">
                    <v-list-item :key="index" v-for="(row, index) in rows">
                        <v-list-item-title>{{ row.title }}</v-list-item-title>
                        <v-list-item-subtitle>{{ row.subtitle }}</v-list-item-subtitle>
                        <template #append><span>{{ formatCents(row.amount) }}</span></template>
                    </v-list-item>
                </v-list>
                <div class="text-title-small mt-3 mb-1">{{ tt('loan.installments') }}</div>
                <v-table density="compact">
                    <thead>
                        <tr>
                            <th>{{ tt('loan.installment') }}</th>
                            <th>{{ tt('loan.dueDate') }}</th>
                            <th class="text-end">{{ tt('Amount') }}</th>
                            <th class="text-end">{{ tt('Status') }}</th>
                        </tr>
                    </thead>
                    <tbody>
                        <tr :key="item.number" v-for="item in loan.installments">
                            <td>{{ item.number }}/{{ loan.count }}</td>
                            <td>{{ item.dueDate ? formatDateString(item.dueDate) : '-' }}</td>
                            <td class="text-end text-no-wrap">{{ formatCents(item.amount) }}</td>
                            <td class="text-end">{{ tt(`loan.installmentState.${item.state}`) }}</td>
                        </tr>
                    </tbody>
                </v-table>
            </v-card-text>
            <v-card-actions class="justify-end">
                <v-btn variant="text" @click="opened = false">{{ tt('Close') }}</v-btn>
            </v-card-actions>
        </v-card>
    </v-dialog>
</template>

<script setup lang="ts">
import { useLoanUi } from './ui.ts';
import { useLoanHistory } from '@/views/base/finance/loans/loanHistory.ts';

const ui = useLoanUi();
const { tt, formatCents, formatDateString } = ui;
const { opened, loan, rows, open } = useLoanHistory(ui);

defineExpose({ open });
</script>
