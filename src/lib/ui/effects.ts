// Full screen moments: the opening screen and the celebration after an entry or a payment.
// They never take clicks, so nothing waits for them. Texts are drawn by CSS from data
// attributes, so they do not show up as page text next to the screen underneath.
import { MASCOT_IMAGE_PATH } from '@/consts/asset.ts';
import { isEnableAnimate } from '@/lib/settings.ts';

import './effects.css';

const SPLASH_DURATION = 1600;
const CELEBRATION_DURATION = 2200;
const CONFETTI_PIECES = 36;
const CONFETTI_COLORS = ['#d6f34c', '#ffffff', '#8fa2ee'];

function canAnimate(): boolean {
    return isEnableAnimate() && !window.matchMedia('(prefers-reduced-motion: reduce)').matches;
}

function createOverlay(className: string, mascots: string[], title: string, text: string, duration: number): HTMLElement {
    const overlay = document.createElement('div');
    overlay.className = `ebk-overlay ${className}`;
    overlay.setAttribute('aria-hidden', 'true');

    const crew = document.createElement('div');
    crew.className = 'ebk-overlay__crew';

    mascots.forEach((mascot, index) => {
        const image = document.createElement('img');
        image.className = 'ebk-overlay__mascot';
        image.alt = '';
        image.src = `${MASCOT_IMAGE_PATH}/${mascot}.svg`;
        image.style.animationDelay = `${index * 0.12}s`;
        crew.appendChild(image);
    });

    const heading = document.createElement('div');
    heading.className = 'ebk-overlay__title';
    heading.dataset['text'] = title;

    const description = document.createElement('div');
    description.className = 'ebk-overlay__text';
    description.dataset['text'] = text;

    overlay.append(crew, heading, description);
    document.body.appendChild(overlay);
    window.setTimeout(() => overlay.remove(), duration);

    return overlay;
}

export function showSplash(title: string): void {
    if (!canAnimate()) {
        return;
    }

    createOverlay('ebk-overlay--splash', ['note', 'piggy', 'coin', 'card', 'box'], title, '', SPLASH_DURATION);
}

export function celebrate(character: 'coin' | 'card', title: string, text: string): void {
    if (!canAnimate()) {
        return;
    }

    document.querySelectorAll('.ebk-overlay--celebration').forEach(element => element.remove());

    const overlay = createOverlay('ebk-overlay--celebration', [character], title, text, CELEBRATION_DURATION);

    for (let i = 0; i < CONFETTI_PIECES; i++) {
        const piece = document.createElement('span');
        piece.className = 'ebk-overlay__confetti';
        piece.style.left = `${(i * 37) % 100}%`;
        piece.style.background = CONFETTI_COLORS[i % CONFETTI_COLORS.length] as string;
        piece.style.animationDelay = `${(i % 9) * 0.07}s`;
        overlay.appendChild(piece);
    }
}
