// What the assistant does on the phone when it is played with (prototype chosen by the owner).
// The same reactions for the five: only transform and opacity of the parts every drawing has.

export type Reaction =
    'hop' | 'jelly' | 'wink' | 'tickle' | 'accessory' | 'look' | 'startle' | 'dance' | 'nap' | 'somersault' | 'coins' |
    'pet' | 'enough' | 'land' | 'bounce' | 'phew' | 'dizzy' | 'held';

export const TAP_REACTIONS: Reaction[] = ['hop', 'jelly', 'wink', 'tickle', 'accessory', 'look', 'startle', 'dance', 'nap', 'somersault', 'coins'];
export const DROP_REACTIONS: Reaction[] = ['land', 'bounce', 'phew'];

// no party while there is a problem on the screen (ADR-0014); the nap would also hide the "!"
const NOT_WITH_PROBLEM: Reaction[] = ['dance', 'somersault', 'coins', 'nap'];

export function drawReaction(set: Reaction[], last: Reaction | undefined, problem: boolean, random: () => number = Math.random): Reaction {
    const names = set.filter(name => name !== last && !(problem && NOT_WITH_PROBLEM.includes(name)));
    return names[Math.floor(random() * names.length)] as Reaction;
}

export interface ReactionStage {
    readonly host: HTMLElement; // holds the drawing and receives the particles
    readonly size: number;
}

export function playReaction(name: Reaction, { host, size }: ReactionStage): Animation[] {
    const running: Animation[] = [];

    function anim(part: string, frames: string[], duration: number, options: KeyframeAnimationOptions = {}): void {
        const element = host.querySelector(part ? `svg .${part}` : 'svg');

        if (element) {
            running.push(element.animate(frames.map(transform => ({ transform })), { duration, easing: 'cubic-bezier(.3,.7,.3,1)', ...options }));
        }
    }

    function bits(char: string, color: string, count: number, fall = false): void {
        for (let i = 0; i < count; i++) {
            const bit = document.createElement('span');
            bit.className = 'finance-companion__bit';
            bit.textContent = char;
            bit.style.color = color;
            bit.style.top = fall ? `${-size * .5}px` : `${size * .25}px`;
            host.appendChild(bit);

            const dx = (i - (count - 1) / 2) * size / 5 * (fall ? .35 : 1);
            const dy = fall ? size * .8 : -size * (.35 + Math.random() * .35);
            const animation = bit.animate([
                { transform: 'translate(0, 0) scale(.5)', opacity: 0 },
                { opacity: 1, offset: .2 },
                { transform: `translate(${dx}px, ${dy}px) scale(1.1)`, opacity: 0 }
            ], { duration: 900, delay: i * 70, easing: 'ease-out', fill: 'both' });
            animation.onfinish = animation.oncancel = () => bit.remove();
            running.push(animation);
        }
    }

    const reactions: Record<Reaction, () => void> = {
        hop: () => anim('', ['translateY(0) scale(1)', 'translateY(0) scale(1.15,.82)', 'translateY(-30%) scale(.92,1.1)', 'translateY(0) scale(1.12,.86)', 'translateY(0) scale(1)'], 650),
        jelly: () => anim('', ['scale(1)', 'scale(1.28,.74)', 'scale(.8,1.22)', 'scale(1.12,.9)', 'scale(.96,1.04)', 'scale(1)'], 700),
        wink: () => {
            anim('eyes', ['scaleY(1)', 'scaleY(.1)', 'scaleY(1)', 'scaleY(.1)', 'scaleY(1)'], 600);
            anim('', ['rotate(0)', 'rotate(12deg)', 'rotate(12deg)', 'rotate(0)'], 700);
        },
        tickle: () => {
            anim('', ['rotate(0)', 'rotate(-9deg)', 'rotate(9deg)', 'rotate(-9deg)', 'rotate(9deg)', 'rotate(-5deg)', 'rotate(0)'], 600);
            anim('mouth', ['scale(1)', 'scale(1.35,1.9)', 'scale(1.35,1.9)', 'scale(1)'], 600);
            bits('ha', '#8a8a99', 3);
        },
        accessory: () => {
            anim('acc', ['translateY(0) rotate(0)', 'translateY(-14px) rotate(-10deg)', 'translateY(-12px) rotate(8deg)', 'translateY(2px)', 'translateY(0)'], 800);
            anim('eyes', ['translateY(0)', 'translateY(-3px)', 'translateY(-3px)', 'translateY(0)'], 800);
        },
        look: () => {
            anim('eyes', ['translateX(0)', 'translateX(-7px)', 'translateX(-7px)', 'translateX(7px)', 'translateX(7px)', 'translateX(0)'], 1300);
            anim('mouth', ['translateX(0)', 'translateX(-3px)', 'translateX(3px)', 'translateX(0)'], 1300);
        },
        startle: () => {
            anim('', ['translateY(0) scale(1)', 'translateY(-18%) scale(1.18)', 'translateY(-18%) scale(1.18)', 'translateY(0) scale(1)'], 750);
            anim('eyes', ['scale(1)', 'scale(1.5)', 'scale(1.5)', 'scale(1)'], 750);
            anim('mouth', ['scale(1)', 'scale(.5,2.6)', 'scale(.5,2.6)', 'scale(1)'], 750);
            bits('!', '#e5a92c', 2);
        },
        dance: () => anim('', ['translateX(0) rotate(0)', 'translateX(-14%) rotate(-14deg)', 'translateX(14%) rotate(14deg)', 'translateX(-14%) rotate(-14deg)', 'translateX(14%) rotate(14deg)', 'translateX(0) rotate(0)'], 1200),
        // the sleeping drawing is the caller's part
        nap: () => bits('z', '#5b7cfa', 3),
        somersault: () => anim('', ['translateY(0) rotate(0)', 'translateY(-35%) rotate(180deg)', 'translateY(-35%) rotate(270deg)', 'translateY(0) rotate(360deg)'], 900),
        coins: () => {
            bits('●', '#e5a92c', 5, true);
            anim('', ['scale(1)', 'scale(1)', 'scale(1.18,.86)', 'scale(.95,1.05)', 'scale(1.14,.9)', 'scale(1)'], 1200);
        },
        pet: () => {
            anim('eyes', ['scaleY(1)', 'scaleY(.15)', 'scaleY(.15)', 'scaleY(.15)', 'scaleY(1)'], 1400);
            anim('', ['rotate(0)', 'rotate(-8deg)', 'rotate(8deg)', 'rotate(0)'], 1400);
            bits('♥', '#e05a7a', 5);
        },
        enough: () => {
            anim('', ['translateX(0)', 'translateX(-8%)', 'translateX(8%)', 'translateX(-8%)', 'translateX(8%)', 'translateX(0)'], 500, { iterations: 2 });
            anim('eyes', ['scaleY(.35)', 'scaleY(.35)'], 1000);
            anim('mouth', ['rotate(180deg)', 'rotate(180deg)'], 1000);
            bits('#', '#d9534f', 4);
        },
        land: () => anim('', ['scale(1.15,1.15)', 'scale(1.3,.7)', 'scale(.9,1.12)', 'scale(1)'], 500),
        bounce: () => anim('', ['translateY(0)', 'translateY(-24%)', 'translateY(0)', 'translateY(-10%)', 'translateY(0)'], 700),
        phew: () => {
            anim('', ['rotate(0)', 'rotate(10deg)', 'rotate(-6deg)', 'rotate(0)'], 700);
            anim('mouth', ['scale(1)', 'scale(.6,2)', 'scale(1)'], 700);
            bits('~', '#8a8a99', 3);
        },
        dizzy: () => {
            anim('', ['rotate(0)', 'rotate(720deg)', 'rotate(700deg)', 'rotate(725deg)', 'rotate(720deg)'], 1300);
            anim('eyes', ['rotate(0)', 'rotate(1080deg)'], 1300);
            bits('★', '#e5a92c', 5);
        },
        held: () => {
            anim('', ['rotate(-10deg) scale(1.12)', 'rotate(10deg) scale(1.12)'], 420, { iterations: Infinity, direction: 'alternate' });
            anim('eyes', ['scale(1.35)', 'scale(1.35)'], 420, { iterations: Infinity });
        }
    };

    reactions[name]();

    return running;
}
