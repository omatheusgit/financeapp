<template>
    <v-dialog max-width="480" v-model="show">
        <v-card>
            <v-card-text class="pb-2">
                <category-drill-sheet :view="view" :loading="loading" @view-all="goToList" />
            </v-card-text>
            <v-card-actions>
                <v-spacer />
                <v-btn variant="text" class="text-none" @click="show = false">{{ tt('Close') }}</v-btn>
            </v-card-actions>
        </v-card>
    </v-dialog>
</template>

<script setup lang="ts">
import CategoryDrillSheet from '@/components/common/CategoryDrillSheet.vue';

import { ref } from 'vue';
import { useRouter } from 'vue-router';

import { useI18n } from '@/locales/helpers.ts';
import {
    type CategoryDrillRequest,
    type CategoryDrillView,
    useCategoryDrillBase
} from '@/views/base/finance/CategoryDrillBase.ts';

const router = useRouter();
const { tt } = useI18n();
const { loading, getListRoute, load } = useCategoryDrillBase();

const show = ref<boolean>(false);
const view = ref<CategoryDrillView | null>(null);

function goToList(route: string): void {
    show.value = false;
    router.push(route);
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
            router.push(getListRoute(request));
        }
    });
}

defineExpose({ open });
</script>
