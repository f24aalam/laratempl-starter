import htmx from 'htmx.org';

// The forms in this application send values as fields. They do not use
// hx-vals, hx-vars, or event filters, which are the paths that evaluate script.
htmx.config.allowEval = false;

// Each `code` is a RegExp matched against the status (see htmx defaults). Wildcards
// like `4**` are invalid regex and throw "nothing to repeat".
htmx.config.responseHandling = [
    { code: '204', swap: false },
    { code: '[23]..', swap: true },
    { code: '422', swap: true },
    { code: '[45]..', swap: false, error: true },
];

document.body.addEventListener('htmx:configRequest', (event) => {
    const token = document.querySelector('meta[name="csrf-token"]')?.getAttribute('content');
    if (token) {
        event.detail.headers['X-CSRF-TOKEN'] = token;
    }
});
document.addEventListener('click', (event) => {
    const toggle = event.target.closest('[data-sidebar-toggle]');
    if (!toggle) return;

    const shell = toggle.closest('[data-app-shell]');
    const collapsed = shell.toggleAttribute('data-sidebar-collapsed');
    const label = collapsed ? 'Expand sidebar' : 'Collapse sidebar';
    toggle.setAttribute('aria-expanded', String(!collapsed));
    toggle.setAttribute('aria-label', label);
    toggle.title = label;
});

const requestError = document.querySelector('[data-request-error]');
if (requestError) {
    document.addEventListener('htmx:beforeRequest', () => {
        requestError.hidden = true;
    });
    for (const eventName of ['htmx:responseError', 'htmx:sendError', 'htmx:timeout', 'htmx:swapError']) {
        document.addEventListener(eventName, () => {
            requestError.hidden = false;
        });
    }
}

document.addEventListener('click', (event) => {
    const button = event.target.closest('[data-password-toggle]');
    if (!button) return;

    const input = document.getElementById(button.getAttribute('aria-controls'));
    if (!input) return;
    const visible = input.type === 'password';
    input.type = visible ? 'text' : 'password';
    button.setAttribute('aria-pressed', String(visible));
    button.setAttribute('aria-label', visible ? 'Hide password' : 'Show password');
});

document.addEventListener('htmx:afterSettle', (event) => {
    if (event.detail.xhr?.status !== 422) return;
    const target = event.detail.elt;
    if (target.matches('[data-focus-validation]')) {
        target.querySelector('[aria-invalid="true"]')?.focus();
    }
});
