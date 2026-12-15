(() => {
    const key = 'laratempl.appearance';
    const modes = ['light', 'dark', 'system'];
    const root = document.documentElement;
    const system = window.matchMedia('(prefers-color-scheme: dark)');
    let preference = 'system';

    try {
        const saved = localStorage.getItem(key);
        if (modes.includes(saved)) preference = saved;
    } catch {
        // The OS setting is still available when browser storage is blocked.
    }

    function syncControls() {
        for (const control of document.querySelectorAll('[data-appearance]')) {
            if (control instanceof HTMLSelectElement) {
                control.value = preference;
            } else if (control instanceof HTMLInputElement && control.type === 'radio') {
                control.checked = control.value === preference;
            }
        }
    }

    function apply() {
        const dark = preference === 'dark' || (preference === 'system' && system.matches);
        root.classList.toggle('dark', dark);
        syncControls();
    }

    apply();
    root.classList.add('js');
    system.addEventListener('change', apply);
    document.addEventListener('DOMContentLoaded', syncControls);
    document.addEventListener('htmx:afterSwap', syncControls);
    document.addEventListener('change', (event) => {
        const control = event.target;
        const selectable = control instanceof HTMLSelectElement || (control instanceof HTMLInputElement && control.type === 'radio');
        if (!selectable || !control.matches('[data-appearance]')) return;
        if (control instanceof HTMLInputElement && !control.checked) return;
        if (!modes.includes(control.value)) return;

        preference = control.value;
        try {
            localStorage.setItem(key, preference);
        } catch {
            // The preference still applies to the current page.
        }
        apply();
    });
    window.addEventListener('storage', (event) => {
        if (event.key !== key && event.key !== null) return;
        preference = modes.includes(event.newValue) ? event.newValue : 'system';
        apply();
    });
})();
