// Enter in a one-line field presses the button marked with `data-enter-submit` in the same dialog or card,
// so the button's own disabled state still decides whether anything happens.
const TEXT_INPUT_TYPES = ['text', 'number', 'password', 'email', 'tel', 'search', 'url'];
// In a picker, Enter opens the list or chooses from it.
const PICKERS = '.v-select, .v-autocomplete, .v-combobox';

function isSubmittingKey(event: KeyboardEvent, target: HTMLElement): boolean {
    // Amount fields cancel every non-digit key, Enter included. Their formula mode has no such class.
    const cancelled = event.defaultPrevented && !target.closest('.amount-input');

    if (event.key !== 'Enter' || cancelled || event.isComposing || event.shiftKey || event.altKey) {
        return false;
    }

    // In a multi-line field Enter breaks the line, so only Ctrl or Command + Enter saves.
    if (target instanceof HTMLTextAreaElement) {
        return event.ctrlKey || event.metaKey;
    }

    return target instanceof HTMLInputElement && TEXT_INPUT_TYPES.includes(target.type) && !target.closest(PICKERS);
}

function onKeydown(event: KeyboardEvent): void {
    const target = event.target;

    if (!(target instanceof HTMLElement) || !isSubmittingKey(event, target)) {
        return;
    }

    const scope = target.closest('.v-overlay__content') ?? target.closest('.v-card');
    const button = scope?.querySelector<HTMLButtonElement>('[data-enter-submit]');

    if (!button) {
        return;
    }

    event.preventDefault();

    // A key held down must not save twice.
    if (!event.repeat && !button.disabled) {
        button.click();
    }
}

export function installEnterSubmit(): void {
    document.addEventListener('keydown', onKeydown);
}
