// What the cards and dialogs of the Fiado screen share on the computer.
import type { ShallowRef } from 'vue';

import type ConfirmDialog from '@/components/desktop/ConfirmDialog.vue';
import { useDesktopSaveUi } from '../save/ui.ts';
import { type LoanUi, useLoanUiFrom } from '@/views/base/finance/loans/ui.ts';

export function useLoanUi(confirmDialog?: Readonly<ShallowRef<InstanceType<typeof ConfirmDialog> | null>>): LoanUi {
    return useLoanUiFrom(useDesktopSaveUi(confirmDialog));
}
