// Shared by the computer and the phone "Guardar" screens.
import { ref } from 'vue';

import type { SaveUi } from './ui.ts';
import type { SavingsBoxDetailResponse, SavingsBoxResponse, SavingsCheckKind, SavingsLotViewResponse } from '@/models/finance_savings.ts';
import services from '@/lib/services.ts';
import { basisPointsToPercent } from '@/lib/finance/savings.ts';
import { getAssetClassOptions } from '@/lib/finance/save.ts';

export function useSaveJarDetail(ui: SaveUi) {
    const { tt, formatDateString: formatIsoDate, handleError } = ui;
    const opened = ref<boolean>(false);
    const loadingDetail = ref<boolean>(false);
    const detail = ref<SavingsBoxDetailResponse | null>(null);

    function checkKindLabel(kind: SavingsCheckKind): string {
        switch (kind) {
            case 'yield':
                return tt('It was yield');
            case 'deposit':
                return tt('It was a deposit I did not record');
            case 'withdrawal':
                return tt('It was a withdrawal I did not record');
            default:
                return tt('The value is right');
        }
    }

    function purposeLabel(box: SavingsBoxResponse): string {
        return getAssetClassOptions(tt).find(option => option.value === (box.assetClass || 'reserve'))?.title ?? '';
    }

    function iofText(lot: SavingsLotViewResponse): string {
        if (!lot.tax.iofNorm) {
            return tt('No IOF');
        }

        if (lot.tax.iofPercent) {
            return tt('format.misc.savingsIofUntil', { percent: lot.tax.iofPercent, date: formatIsoDate(lot.tax.iofFreeDate) });
        }

        return tt('IOF free');
    }

    function irText(lot: SavingsLotViewResponse): string {
        if (!lot.tax.irRateBp) {
            return tt('No income tax');
        }

        const rate = `${basisPointsToPercent(lot.tax.irRateBp)}%`;

        if (lot.tax.nextIrDate) {
            return tt('format.misc.savingsIrNext', { rate, next: `${basisPointsToPercent(lot.tax.nextIrRateBp)}%`, date: formatIsoDate(lot.tax.nextIrDate) });
        }

        return tt('format.misc.savingsIr', { rate });
    }

    function open(box: SavingsBoxResponse): void {
        detail.value = null;
        opened.value = true;
        loadingDetail.value = true;

        services.getSavingsBox({ accountId: box.accountId }).then(response => {
            detail.value = response.data?.result ?? null;
        }).catch(error => {
            handleError(error, 'Unable to retrieve deposits');
        }).finally(() => {
            loadingDetail.value = false;
        });
    }

    return {
        opened,
        loadingDetail,
        detail,
        checkKindLabel,
        purposeLabel,
        iofText,
        irText,
        open
    };
}
