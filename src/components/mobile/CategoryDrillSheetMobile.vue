<template>
    <f7-sheet swipe-to-close swipe-handler=".swipe-handler" style="height:auto"
              :opened="show" @sheet:closed="show = false">
        <div class="swipe-handler"></div>
        <f7-page-content class="margin-top no-padding-top">
            <div class="padding-horizontal padding-bottom">
                <category-drill-sheet :view="view" :loading="loading" @view-all="goToList" />
                <div class="margin-top text-align-center">
                    <f7-link @click="show = false" :text="tt('Close')"></f7-link>
                </div>
            </div>
        </f7-page-content>
    </f7-sheet>
</template>

<script setup lang="ts">
import CategoryDrillSheet from '@/components/common/CategoryDrillSheet.vue';

import { ref } from 'vue';
import { f7 } from 'framework7-vue';

import { useI18n } from '@/locales/helpers.ts';
import {
    type CategoryDrillRequest,
    type CategoryDrillView,
    useCategoryDrillBase
} from '@/views/base/finance/CategoryDrillBase.ts';

const { tt } = useI18n();
const { loading, getListRoute, load } = useCategoryDrillBase();

const show = ref<boolean>(false);
const view = ref<CategoryDrillView | null>(null);

function navigate(route: string): void {
    f7.views.main?.router.navigate(route);
}

function goToList(route: string): void {
    show.value = false;
    navigate(route);
}

/** Opens the breakdown; when it cannot be loaded the transaction list opens instead. */
function open(request: CategoryDrillRequest): void {
    view.value = null;
    show.value = true;

    load(request).then(result => {
        if (result) {
            view.value = result;
        } else if (!loading.value) {
            show.value = false;
            navigate(getListRoute(request));
        }
    });
}

defineExpose({ open });
</script>
