<template>
    <!-- Menu > You: the profile, security and data of the user -->
    <f7-page>
        <f7-navbar>
            <f7-nav-left :back-link="tt('Back')"></f7-nav-left>
            <f7-nav-title :title="tt('You')"></f7-nav-title>
            <f7-nav-right>
                <explain-tip :title="tt('You')" :text="tt('explain.screen.menuAccount')" />
            </f7-nav-right>
        </f7-navbar>

        <template #fixed>
            <main-tab-bar active="menu" />
        </template>

        <f7-list strong inset dividers class="menu-list margin-top">
            <f7-list-item :title="tt('User Profile')" link="/user/profile">
                <template #media><menu-badge icon="accountCircleOutline" /></template>
            </f7-list-item>
            <f7-list-item :title="tt('Two-Factor Authentication')" link="/user/2fa">
                <template #media><menu-badge icon="shieldLockOutline" /></template>
            </f7-list-item>
            <f7-list-item :title="tt('Device & Sessions')" link="/user/sessions">
                <template #media><menu-badge icon="cellphone" /></template>
            </f7-list-item>
            <f7-list-item :title="tt('Data Management')" link="/user/data/management">
                <template #media><menu-badge icon="databaseOutline" /></template>
            </f7-list-item>
        </f7-list>
    </f7-page>
</template>

<script setup lang="ts">
import MainTabBar from '@/components/mobile/MainTabBar.vue';
import ExplainTip from '@/components/mobile/ExplainTip.vue';
import MenuBadge from '@/components/mobile/MenuBadge.vue';

import { useI18n } from '@/locales/helpers.ts';

const { tt } = useI18n();
</script>
