import { ref } from 'vue';

// The account of the last expense or income saved on this device. New entries start on it
// when the user has not chosen a default account. An id of another user or of a removed
// account is ignored by the forms.
const storageKey = 'financeapp_last_account';

function read(): string {
    try {
        return localStorage.getItem(storageKey) ?? '';
    } catch {
        return '';
    }
}

export const lastAccountId = ref<string>(read());

export function rememberLastAccount(accountId: string): void {
    lastAccountId.value = accountId;

    try {
        localStorage.setItem(storageKey, accountId);
    } catch {
        // private mode without storage: remembered until the page is closed
    }
}
