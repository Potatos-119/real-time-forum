export function currentRoute() {
    const path = window.location.hash.replace(/^#/, "") || "/";
    if (path === "/") return { name: "feed" };
    if (path === "/login") return { name: "login" };
    if (path === "/register") return { name: "register" };
    if (path === "/new") return { name: "new-post" };
    if (path === "/chat") return { name: "chat" };
    if (path === "/profile") return { name: "profile" };
    const postMatch = path.match(/^\/post\/(\d+)$/);
    if (postMatch) return { name: "post", id: Number(postMatch[1]) };
    return { name: "not-found" };
}

export function navigate(path, replace = false) {
    const hash = `#${path}`;
    if (replace) {
        window.history.replaceState(null, "", hash);
        window.dispatchEvent(new HashChangeEvent("hashchange"));
    } else if (window.location.hash === hash) {
        window.dispatchEvent(new HashChangeEvent("hashchange"));
    } else {
        window.location.hash = hash;
    }
}