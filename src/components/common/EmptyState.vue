<template>
    <div class="ebk-empty-state" role="status">
        <svg class="ebk-empty-state__art" viewBox="0 0 120 96" width="120" height="96" aria-hidden="true" focusable="false">
            <ellipse cx="60" cy="86" rx="38" ry="5" class="ebk-es-shadow" />
            <circle cx="22" cy="24" r="4" class="ebk-es-soft" />
            <circle cx="101" cy="18" r="3" class="ebk-es-mid" />
            <path d="M96 52l2.2 4.6 4.8 2.2-4.8 2.2L96 66l-2.2-4.6-4.8-2.2 4.8-2.2z" class="ebk-es-mid" />

            <g v-if="illustration === 'wallet'">
                <rect x="24" y="26" width="72" height="52" rx="12" class="ebk-es-soft" />
                <path d="M34 26l44-10a6 6 0 0 1 7.4 5.8V26H34z" class="ebk-es-mid" />
                <rect x="24" y="34" width="72" height="44" rx="12" class="ebk-es-main" />
                <rect x="70" y="47" width="30" height="18" rx="9" class="ebk-es-light" />
                <circle cx="80" cy="56" r="3.5" class="ebk-es-main" />
            </g>

            <g v-else-if="illustration === 'calendar'">
                <rect x="26" y="20" width="68" height="60" rx="12" class="ebk-es-main" />
                <path d="M26 40h68V32a12 12 0 0 0-12-12H38a12 12 0 0 0-12 12z" class="ebk-es-mid" />
                <rect x="42" y="13" width="7" height="16" rx="3.5" class="ebk-es-light" />
                <rect x="71" y="13" width="7" height="16" rx="3.5" class="ebk-es-light" />
                <circle cx="44" cy="52" r="4" class="ebk-es-light" />
                <circle cx="60" cy="52" r="4" class="ebk-es-light" />
                <circle cx="76" cy="52" r="4" class="ebk-es-soft" />
                <circle cx="44" cy="67" r="4" class="ebk-es-light" />
                <circle cx="60" cy="67" r="4" class="ebk-es-soft" />
            </g>

            <g v-else-if="illustration === 'target'">
                <circle cx="58" cy="48" r="32" class="ebk-es-soft" />
                <circle cx="58" cy="48" r="23" class="ebk-es-mid" />
                <circle cx="58" cy="48" r="14" class="ebk-es-light" />
                <circle cx="58" cy="48" r="6" class="ebk-es-main" />
                <path d="M58 48L88 18" class="ebk-es-stroke" />
                <path d="M80 14l8 0 0 8z" class="ebk-es-main" />
                <path d="M86 12l9-3-3 9-4-2z" class="ebk-es-main" />
            </g>

            <g v-else-if="illustration === 'piggy'">
                <path d="M30 40a30 24 0 0 1 60 6c0 12-6 20-14 24v6a4 4 0 0 1-4 4h-6a4 4 0 0 1-4-4v-2H58v2a4 4 0 0 1-4 4h-6a4 4 0 0 1-4-4v-6c-8-4-14-12-14-20z" class="ebk-es-main" />
                <path d="M92 40l10-6 0 16-10-4z" class="ebk-es-mid" />
                <path d="M44 24l6-9 8 8z" class="ebk-es-mid" />
                <rect x="56" y="28" width="22" height="5" rx="2.5" class="ebk-es-shadow-dark" />
                <circle cx="76" cy="46" r="3" class="ebk-es-shadow-dark" />
                <circle cx="62" cy="14" r="7" class="ebk-es-light" />
                <path d="M62 11v6M59.5 14h5" class="ebk-es-stroke-dark" />
            </g>

            <g v-else-if="illustration === 'gauge'">
                <path d="M20 70a40 40 0 0 1 80 0z" class="ebk-es-soft" />
                <path d="M30 70a30 30 0 0 1 60 0z" class="ebk-es-main" />
                <path d="M30 70a30 30 0 0 1 12-24l9 12z" class="ebk-es-mid" />
                <path d="M60 70L78 44" class="ebk-es-stroke-dark" />
                <circle cx="60" cy="70" r="7" class="ebk-es-light" />
                <circle cx="60" cy="70" r="3" class="ebk-es-main" />
            </g>

            <g v-else>
                <path d="M32 14h56v62l-9-6-9 6-10-6-10 6-9-6-9 6z" class="ebk-es-main" />
                <rect x="42" y="28" width="36" height="5" rx="2.5" class="ebk-es-light" />
                <rect x="42" y="40" width="26" height="5" rx="2.5" class="ebk-es-mid" />
                <rect x="42" y="52" width="32" height="5" rx="2.5" class="ebk-es-mid" />
            </g>
        </svg>
        <div class="ebk-empty-state__title">{{ title }}</div>
        <div class="ebk-empty-state__hint" v-if="hint">{{ hint }}</div>
        <div class="ebk-empty-state__actions">
            <slot></slot>
        </div>
    </div>
</template>

<script setup lang="ts">
export type EmptyStateIllustration = 'wallet' | 'calendar' | 'target' | 'piggy' | 'gauge' | 'receipt';

defineProps<{
    illustration: EmptyStateIllustration;
    title: string;
    hint?: string;
}>();
</script>

<style>
.ebk-empty-state {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 6px;
    padding: 28px 16px;
    text-align: center;
    animation: ebk-rise 260ms var(--ebk-spring, cubic-bezier(0.34, 1.56, 0.64, 1)) both;
}

.ebk-empty-state__art {
    margin-bottom: 8px;
    --es-main: rgb(47, 76, 192);
    --es-mid: rgba(47, 76, 192, 0.45);
    --es-soft: rgba(47, 76, 192, 0.16);
    --es-light: #fff;
    --es-dark: #0a4d5c;
}

.v-theme--dark .ebk-empty-state__art,
:root.dark .ebk-empty-state__art {
    --es-main: rgb(var(--ebk-dark-brand-rgb));
    --es-mid: rgba(var(--ebk-dark-brand-rgb), 0.5);
    --es-soft: rgba(var(--ebk-dark-brand-rgb), 0.18);
    --es-light: var(--ebk-dark-card-inner);
    --es-dark: var(--ebk-dark-background);
}

.ebk-es-main { fill: var(--es-main); }
.ebk-es-mid { fill: var(--es-mid); }
.ebk-es-soft { fill: var(--es-soft); }
.ebk-es-light { fill: var(--es-light); }
.ebk-es-shadow { fill: var(--es-soft); }
.ebk-es-shadow-dark { fill: var(--es-dark); }
.ebk-es-stroke { stroke: var(--es-dark); stroke-width: 3; stroke-linecap: round; fill: none; }
.ebk-es-stroke-dark { stroke: var(--es-dark); stroke-width: 2.5; stroke-linecap: round; fill: none; }

.ebk-empty-state__title {
    font-size: 1rem;
    font-weight: 700;
    opacity: 0.92;
}

.ebk-empty-state__hint {
    max-width: 32ch;
    font-size: 0.8125rem;
    line-height: 1.45;
    opacity: 0.68;
}

.ebk-empty-state__actions:not(:empty) {
    margin-top: 10px;
}
</style>
