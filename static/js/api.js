export async function api(path, options = {}) {
    const headers = new Headers(options.headers || {});
    headers.set("Accept", "application/json");
    let body = options.body;
    if (body !== undefined && typeof body !== "string") {
        headers.set("Content-Type", "application/json");
        body = JSON.stringify(body);
    }

    const response = await fetch(path, {
        ...options,
        body,
        headers,
        credentials: "same-origin",
    });
    const payload = await response.json().catch(() => null);
    if (!response.ok) {
        if (response.status === 401 && path !== "/api/login") {
            window.setTimeout(() => window.dispatchEvent(new CustomEvent("auth:expired")), 0);
        }
        const error = new Error(payload?.error || `Request failed (${response.status}).`);
        error.status = response.status;
        throw error;
    }
    return payload;
}