<template>
    <!-- Menu > Organize -->
    <f7-page>
        <f7-navbar>
            <f7-nav-left :back-link="tt('Back')"></f7-nav-left>
            <f7-nav-title :title="tt('Organize')"></f7-nav-title>
            <f7-nav-right>
                <explain-tip :title="tt('Organize')" :text="tt('explain.screen.menuOrganize')" />
            </f7-nav-right>
        </f7-navbar>

        <template #fixed>
            <main-tab-bar active="menu" />
        </template>

        <f7-list strong inset dividers class="menu-list margin-top">
            <f7-list-item :title="tt('Categories')" link="/category/all">
                <template #media><menu-badge icon="shapeOutline" /></template>
            </f7-list-item>
            <f7-list-item :title="tt('Tags')" link="/tag/list">
                <template #media><menu-badge icon="tagOutline" /></template>
            </f7-list-item>
            <f7-list-item :title="tt('Templates')" link="/template/list">
                <template #media><menu-badge icon="fileDocumentOutline" /></template>
            </f7-list-item>
            <f7-list-item :title="tt('Scheduled Transactions')" link="/schedule/list" v-if="isUserScheduledTransactionEnabled()">
                <template #media><menu-badge icon="clockOutline" /></template>
            </f7-list-item>
        </f7-list>
    </f7-page>
</template>

<script setup lang="ts">
import MainTabBar from '@/components/mobile/MainTabBar.vue';
import ExplainTip from '@/components/mobile/ExplainTip.vue';
import MenuBadge from '@/components/mobile/MenuBadge.vue';

import { useI18n } from '@/locales/helpers.ts';

import { isUserScheduledTransactionEnabled } from '@/lib/server_settings.ts';

const { tt } = useI18n();
</script>
