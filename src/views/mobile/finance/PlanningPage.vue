<template>
    <f7-page>
        <f7-navbar>
            <f7-nav-left :back-link="tt('Back')"><f7-link icon-f7="house" href="/" reload-all :aria-label="tt('Home')" class="margin-left-half"></f7-link></f7-nav-left>
            <f7-nav-title :title="tt('Planning')"></f7-nav-title>
        </f7-navbar>

        <f7-block-title>{{ tt('Review') }}</f7-block-title>
        <f7-list strong inset dividers class="margin-vertical-half">
            <f7-list-item link="/finance/review" :title="tt('Review')">
                <template #media><f7-icon f7="rectangle_stack"></f7-icon></template>
            </f7-list-item>
        </f7-list>

        <f7-block-title>{{ tt('Planning') }}</f7-block-title>
        <f7-list strong inset dividers class="margin-vertical-half">
            <f7-list-item link="/finance/installments" :title="tt('Installments')">
                <template #media><f7-icon f7="calendar_badge_plus"></f7-icon></template>
            </f7-list-item>
            <f7-list-item link="/finance/bills" :title="tt('Bills and statements')">
                <template #media><f7-icon f7="doc_text"></f7-icon></template>
            </f7-list-item>
            <f7-list-item link="/finance/subscriptions" :title="tt('Subscriptions')">
                <template #media><f7-icon f7="arrow_2_circlepath"></f7-icon></template>
            </f7-list-item>
            <f7-list-item link="/finance/third-party" :title="tt('To receive back')">
                <template #media><f7-icon f7="arrow_down_left_circle"></f7-icon></template>
            </f7-list-item>
            <f7-list-item link="/finance/limits" :title="tt('Limits')">
                <template #media><f7-icon f7="gauge"></f7-icon></template>
            </f7-list-item>
            <f7-list-item link="/finance/trips" :title="tt('Trips')">
                <template #media><f7-icon f7="airplane"></f7-icon></template>
            </f7-list-item>
            <f7-list-item link="/finance/goals" :title="tt('Goals')">
                <template #media><f7-icon f7="flag"></f7-icon></template>
            </f7-list-item>
            <f7-list-item link="/finance/savings" :title="tt('Savings boxes')">
                <template #media><f7-icon f7="lock_shield"></f7-icon></template>
            </f7-list-item>
        </f7-list>

        <f7-block-title>{{ tt('Accounts') }}</f7-block-title>
        <f7-list strong inset dividers class="margin-vertical-half">
            <f7-list-item link="/account/list" :title="tt('Accounts')">
                <template #media><f7-icon f7="creditcard"></f7-icon></template>
            </f7-list-item>
        </f7-list>

        <f7-block-title>{{ tt('Analysis') }}</f7-block-title>
        <f7-list strong inset dividers class="margin-vertical-half">
            <f7-list-item link="/finance/projection" :title="tt('Projection')">
                <template #media><f7-icon f7="chart_line_uptrend_xyaxis"></f7-icon></template>
            </f7-list-item>
            <f7-list-item link="/finance/net-worth" :title="tt('Net worth')">
                <template #media><f7-icon f7="scalemass"></f7-icon></template>
            </f7-list-item>
            <f7-list-item link="/finance/cash-basis" :title="tt('Cash and accrual')">
                <template #media><f7-icon f7="calendar_badge_clock"></f7-icon></template>
            </f7-list-item>
            <f7-list-item link="/finance/reports" :title="tt('Reports')">
                <template #media><f7-icon f7="chart_bar_alt_fill"></f7-icon></template>
            </f7-list-item>
            <f7-list-item link="/statistic/transaction" :title="tt('Statistics')">
                <template #media><f7-icon f7="chart_pie"></f7-icon></template>
            </f7-list-item>
        </f7-list>
    </f7-page>
</template>

<script setup lang="ts">
import { useI18n } from '@/locales/helpers.ts';

const { tt } = useI18n();
</script>
