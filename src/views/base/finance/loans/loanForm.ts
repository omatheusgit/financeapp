// The form of a new or edited loan.
import { computed, ref } from 'vue';

import type { LoanUi } from './ui.ts';

import {
    LOAN_MAX_COUNT, formatRateBp, getInstallmentAmount, getLoanInterest, getNextMonth, getUnlinkedValue, parseMonth,
    parseRateToBp, refreshUnlinkedPrincipal
} from '@/lib/finance/loans.ts';
import { centsToText } from '@/lib/finance/save.ts';
import { parseAmountTextToCents } from '@/lib/finance_amount_text.ts';
import { generateRandomUUID } from '@/lib/misc.ts';
import services from '@/lib/services.ts';
import type { Loan, LoanInterestMode, LoanKind, LoanTerms, UnlinkedExpense } from '@/models/finance_loans.ts';

export function useLoanForm(ui: LoanUi, props: { readonly unlinked: UnlinkedExpense[] }, emit: (event: 'changed') => void) {
    const { tt, formatCents, formatDate } = ui;

    const opened = ref<boolean>(false);
    const submitting = ref<boolean>(false);
    const editing = ref<Loan | null>(null);
    const kind = ref<LoanKind>('loan');
    const person = ref<string>('');
    const description = ref<string>('');
    const source = ref<'account' | 'entry' | 'none'>('account');
    const accountId = ref<string | null>(null);
    const entryId = ref<string | null>(null);
    const principalText = ref<string>('');
    const interestMode = ref<LoanInterestMode>('none');
    const rateText = ref<string>('');
    const comesBackText = ref<string>('');
    const countText = ref<string>('1');
    const dueDayText = ref<string>('');
    const firstMonth = ref<string>('');
    const plans = ref<{ id: string, totalAmount: number }[]>([]);
    const loadingPlans = ref<boolean>(false);
    // the value the chosen expense filled in; a typed one differs from it and is kept
    let filledPrincipal = 0;
    let requestKey = '';

    const accounts = computed(() => ui.getAccounts(false));
    const principal = computed<number>(() => parseAmountTextToCents(principalText.value) ?? 0);
    const comesBack = computed<number>(() => parseAmountTextToCents(comesBackText.value) ?? 0);
    const writtenOff = computed<boolean>(() => editing.value?.status === 'written_off');
    // the ledger already holds the value, or payments were split on it
    const principalLocked = computed<boolean>(() => !!editing.value && (writtenOff.value
        || editing.value.sourceTransactionId !== '0' || editing.value.sourcePlanId !== '0' || editing.value.receivedAmount > 0));
    const count = computed<number>(() => Number(countText.value || '1'));
    const dueDay = computed<number>(() => Number(dueDayText.value || '0'));
    const rateBp = computed<number | undefined>(() => parseRateToBp(rateText.value || '0'));
    const sourceOptions = computed(() => [
        { value: 'account' as const, title: tt('loan.fromAccount') },
        { value: 'entry' as const, title: tt('loan.fromEntry') },
        { value: 'none' as const, title: tt('loan.fromNowhere') }
    ]);
    const interestOptions = computed(() => [
        { value: 'none' as const, title: tt('loan.noInterest') },
        { value: 'monthly' as const, title: tt('loan.monthly') },
        { value: 'yearly' as const, title: tt('loan.yearly') },
        { value: 'total' as const, title: tt('loan.comesBack') }
    ]);
    const entryOptions = computed(() => props.unlinked.map(entry => ({
        value: entry.transactionId,
        title: [formatDate(entry.time), entry.comment || tt('loan.expense'), formatCents(entry.amount)].join(' · ')
    })));

    const validTerms = computed<boolean>(() => Number.isInteger(count.value) && count.value >= 1 && count.value <= LOAN_MAX_COUNT
        && Number.isInteger(dueDay.value) && dueDay.value >= 0 && dueDay.value <= 31
        && (dueDay.value === 0 || !!parseMonth(firstMonth.value))
        && ((interestMode.value !== 'monthly' && interestMode.value !== 'yearly') || rateBp.value !== undefined)
        && (interestMode.value !== 'total' || comesBack.value >= principal.value));
    const interest = computed<number>(() => getLoanInterest(interestMode.value, principal.value, rateBp.value ?? 0, comesBack.value, count.value));
    const total = computed<number>(() => principal.value + interest.value + (editing.value?.extraInterestAmount ?? 0));
    const preview = computed<string>(() => {
        if (principal.value <= 0 || !validTerms.value) {
            return '';
        }

        return tt('format.misc.loanPreview', {
            total: formatCents(total.value),
            interest: formatCents(total.value - principal.value),
            count: count.value,
            amount: formatCents(getInstallmentAmount(total.value, count.value))
        });
    });
    // an installment stands for its purchase, which is only known once the plans arrive
    const waitingPlan = computed<boolean>(() => loadingPlans.value && source.value === 'entry'
        && props.unlinked.some(entry => entry.transactionId === entryId.value && entry.planId !== '0'));
    const canSubmit = computed<boolean>(() => !submitting.value && !waitingPlan.value && principal.value > 0 && validTerms.value
        && (!!editing.value || kind.value === 'sale'
            || source.value === 'none' || (source.value === 'account' ? !!accountId.value : !!entryId.value)));

    function reset(loan: Loan | null): void {
        editing.value = loan;
        kind.value = loan?.kind ?? 'loan';
        person.value = loan?.person ?? '';
        description.value = loan?.description ?? '';
        source.value = 'account';
        accountId.value = accounts.value[0]?.id ?? null;
        entryId.value = null;
        principalText.value = centsToText(loan?.principalAmount ?? 0);
        interestMode.value = loan?.interestMode ?? 'none';
        rateText.value = formatRateBp(loan?.interestRateBp ?? 0);
        comesBackText.value = centsToText(loan?.interestMode === 'total' ? loan.principalAmount + loan.interestAmount : 0);
        countText.value = String(loan?.count ?? 1);
        dueDayText.value = loan?.dueDay ? String(loan.dueDay) : '';
        firstMonth.value = loan?.dueDay ? `${loan.firstDueYear}-${String(loan.firstDueMonth).padStart(2, '0')}` : getNextMonth(new Date());
        filledPrincipal = 0;
        requestKey = generateRandomUUID();
        opened.value = true;
    }

    // entry: the expense to turn into a loan
    function open(loan?: Loan, entry?: UnlinkedExpense): void {
        reset(loan ?? null);
        loadingPlans.value = true;

        services.getAllInstallmentPlans().then(response => {
            plans.value = response.data?.result ?? [];

            const selected = props.unlinked.find(item => item.transactionId === entryId.value);

            if (selected && !editing.value) {
                const value = refreshUnlinkedPrincipal(principal.value, filledPrincipal, selected, plans.value);

                if (value !== principal.value) {
                    filledPrincipal = value;
                    principalText.value = centsToText(value);
                }
            }
        }).catch(() => {
            plans.value = [];
        }).finally(() => {
            loadingPlans.value = false;
        });

        if (entry) {
            source.value = 'entry';
            selectEntry(entry.transactionId);
        }
    }

    function selectEntry(id: string | null): void {
        entryId.value = id;
        const entry = props.unlinked.find(item => item.transactionId === id);

        if (entry) {
            filledPrincipal = getUnlinkedValue(entry, plans.value);
            principalText.value = centsToText(filledPrincipal);
            description.value ||= entry.comment.slice(0, 200);
        }
    }

    function getTerms(): LoanTerms {
        const month = dueDay.value > 0 ? parseMonth(firstMonth.value) : undefined;

        return {
            person: person.value.trim(),
            description: description.value.trim(),
            interestMode: interestMode.value,
            interestRateBp: rateBp.value ?? 0,
            totalAmount: interestMode.value === 'total' ? comesBack.value : 0,
            count: count.value,
            dueDay: dueDay.value,
            firstDueYear: month?.year ?? 0,
            firstDueMonth: month?.month ?? 0
        };
    }

    function done(): void {
        opened.value = false;
        ui.invalidateLedger();
        emit('changed');
    }

    function submit(): void {
        if (!canSubmit.value) {
            return;
        }

        const fromAccount = kind.value === 'loan' && source.value === 'account';
        const fromEntry = kind.value === 'loan' && source.value === 'entry';
        const request = editing.value
            ? services.modifyLoan({ ...getTerms(), id: editing.value.id, principalAmount: principalLocked.value ? 0 : principal.value })
            : services.addLoan({
                ...getTerms(),
                kind: kind.value,
                principalAmount: principal.value,
                sourceAccountId: fromAccount ? accountId.value ?? undefined : undefined,
                sourceTransactionId: fromEntry ? entryId.value ?? undefined : undefined
            }, requestKey);

        submitting.value = true;
        request.then(done).catch(error => {
            ui.handleError(error, 'Unable to save the loan');
        }).finally(() => {
            submitting.value = false;
        });
    }

    function remove(): void {
        const loan = editing.value;

        if (!loan) {
            return;
        }

        ui.showConfirm('loan.deleteConfirm', () => {
            submitting.value = true;
            services.deleteLoan(loan.id).then(done).catch(error => {
                ui.handleError(error, 'Unable to save the loan');
            }).finally(() => {
                submitting.value = false;
            });
        });
    }

    return {
        opened, submitting, editing, kind, person, description, source, accountId, entryId, principalText, interestMode,
        rateText, comesBackText, countText, dueDayText, firstMonth, accounts, writtenOff, principalLocked, dueDay,
        sourceOptions, interestOptions, entryOptions, preview, canSubmit, open, selectEntry, submit, remove
    };
}
