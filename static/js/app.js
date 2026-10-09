import { api } from "./api.js";
import { renderLogin, renderRegister } from "./auth.js";
import { mountChat, startChat, stopChat } from "./chat.js";
import { currentRoute, navigate } from "./router.js";
import { renderFeed, renderNewPost, renderPost } from "./posts.js";
import { renderProfile } from "./profile.js";

const view = document.querySelector("#view");
const status = document.querySelector("#app-status");
const state = { user: null, cleanupView: null, renderID: 0 };

function updateNavigation() {
    document.querySelectorAll("[data-auth-only]").forEach((element) => {
        element.hidden = !state.user;
    });
    document.querySelectorAll("[data-guest-only]").forEach((element) => {
        element.hidden = Boolean(state.user);
    });
    document.querySelector("[data-logout]").hidden = !state.user;
    document.querySelector("[data-nav-username]").textContent = state.user?.username || "";
    document.querySelector("[data-nav-avatar]").textContent = state.user?.username?.slice(0, 1).toUpperCase() || "";
}

function clearUser() {
    stopChat();
    state.user = null;
    updateNavigation();
}

function showRouteError(error) {
    if (error.status === 401) {
        clearUser();
        navigate("/login", true);
        return;
    }
    view.replaceChildren();
    const alert = document.createElement("p");
    alert.className = "alert alert-error spa-error";
    alert.textContent = error.message;
    view.append(alert);
}

async function renderRoute() {
    const renderID = ++state.renderID;
    if (state.cleanupView) {
        state.cleanupView();
        state.cleanupView = null;
    }
    status.hidden = true;
    const route = currentRoute();
    const publicRoute = route.name === "login" || route.name === "register";
    if (!state.user && !publicRoute) {
        navigate("/login", true);
        return;
    }
    if (state.user && publicRoute) {
        navigate("/", true);
        return;
    }

    // every page gets its own container, so a slow page that finishes late
    // draws into the old one and not over the new page
    const page = document.createElement("div");
    page.className = "spa-page";
    view.replaceChildren(page);

    try {
        switch (route.name) {
            case "login":
                renderLogin(page, (user) => {
                    state.user = user;
                    updateNavigation();
                    startChat(user);
                });
                break;
            case "register":
                renderRegister(page);
                break;
            case "feed":
                await renderFeed(page);
                break;
            case "new-post":
                await renderNewPost(page);
                break;
            case "post":
                await renderPost(page, route.id);
                break;
            case "chat":
                state.cleanupView = mountChat(page, state.user);
                break;
            case "profile":
                await renderProfile(page, (username) => {
                    state.user.username = username;
                    updateNavigation();
                });
                break;
            default:
                renderNotFound(page);
        }
    } catch (error) {
        if (renderID === state.renderID) showRouteError(error);
    }
}

function renderNotFound(page) {
    page.innerHTML = `<section class="auth-shell"><div class="auth-card"><h1>Page not found</h1><a class="auth-link" href="#/">Return to the feed</a></div></section>`;
}

document.querySelector("[data-logout]").addEventListener("click", async () => {
    stopChat();
    try {
        await api("/api/logout", { method: "POST" });
    } catch (error) {
        status.textContent = error.message;
        status.hidden = false;
    }
    if (state.cleanupView) state.cleanupView();
    state.cleanupView = null;
    clearUser();
    navigate("/login");
});

window.addEventListener("hashchange", renderRoute);
window.addEventListener("auth:expired", () => {
    clearUser();
    const route = currentRoute();
    if (route.name !== "login" && route.name !== "register") navigate("/login", true);
});

try {
    state.user = await api("/api/me");
} catch {
    state.user = null;
}
updateNavigation();
if (state.user) startChat(state.user);
if (!window.location.hash) {
    navigate(state.user ? "/" : "/login", true);
} else {
    await renderRoute();
}