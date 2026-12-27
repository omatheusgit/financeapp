// Celebration after something was saved (docs/design/ux-vida.md, "Comemoração"). Call it only
// after the server confirmed. With a negative safe to spend, a late bill or a limit over, call it
// short and with confetti false. It is drawn on top of the page and nothing waits for it.
import { createApp, type App, type Component } from 'vue';

import FinanceCelebration from '@/components/common/FinanceCelebration.vue';

import { isEnableAnimate } from '@/lib/settings.ts';

export interface CelebrationOptions {
    full?: boolean; // covers the screen; see takeFirstCelebrationOfDay
    title: string; // already translated, as every text here
    text?: string;
    hint?: string; // small line of the full screen, such as "tap to close"
    actionText?: string;
    onAction?: () => void;
    confetti?: boolean; // false for a warning, such as going over a limit
    illustration?: Component; // the assistant, drawn above or beside the title
    illustrationProps?: Record<string, unknown>;
}

let app: App | null = null;
let container: HTMLElement | null = null;

export function dismissCelebration(): void {
    app?.unmount();
    container?.remove();
    app = null;
    container = null;
}

export function celebrate(options: CelebrationOptions): void {
    dismissCelebration();

    const animate = isEnableAnimate() && !window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    const full = !!options.full && animate;

    container = document.createElement('div');
    document.body.appendChild(container);

    app = createApp(FinanceCelebration, {
        ...options,
        full: full,
        // the assistant is big on the full screen and small on the card that may follow it
        illustrationProps: { ...options.illustrationProps, size: full ? 190 : 66 },
        confetti: animate && (options.confetti ?? true),
        still: !animate,
        // Vuetify marks the dark theme below <body>, Framework7 on <html>.
        dark: !!document.querySelector('html.dark, .v-theme--dark'),
        // the action of the full screen is offered by the short card that follows it
        actionText: full ? '' : options.actionText,
        onClose: (byAction: boolean) => {
            dismissCelebration();

            if (byAction) {
                options.onAction?.();
            } else if (full && options.actionText) {
                celebrate({ ...options, full: false, confetti: false });
            }
        },
        onAction: undefined
    });
    app.mount(container);
}
