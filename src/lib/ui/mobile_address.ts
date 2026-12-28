// Keeps the address bar telling the truth about the Home screen.
import type Framework7 from 'framework7';

// Framework7 replaces the address when it goes to a screen of the bar. For the Home the new
// address is empty, which the browser reads as "keep the one you have", so reloading reopened
// the previous screen. This drops what is left after "#".
export function setupHomeAddress(f7: Framework7): void {
    function clean(): void {
        // after Framework7 has written the history entry
        window.setTimeout(() => {
            if (f7.views.main?.router?.currentRoute?.path === '/' && window.location.hash) {
                window.history.replaceState(window.history.state, '', window.location.pathname + window.location.search);
            }
        }, 0);
    }

    f7.on('routeChange', clean);
    window.addEventListener('popstate', clean);
}
