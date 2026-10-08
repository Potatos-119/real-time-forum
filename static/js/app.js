import { api } from "./api.js";
import { renderLogin, renderRegister } from "./auth.js";
import { mountChat } from "./chat.js";
import { currentRoute, navigate } from "./router.js";
import { renderFeed, renderNewPost, renderPost } from "./posts.js";

const view = document.querySelector("#view");
const status = document.querySelector("#app-status");
const state = { user: null, cleanupView: null };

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

function showRouteError(error) {
    if (error.status === 401) {
        state.user = null;
        updateNavigation();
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

    try {
        switch (route.name) {
            case "login":
                renderLogin(view, (user) => {
                    state.user = user;
                    updateNavigation();
                });
                break;
            case "register":
                renderRegister(view);
                break;
            case "feed":
                await renderFeed(view);
                break;
            case "new-post":
                await renderNewPost(view);
                break;
            case "post":
                await renderPost(view, route.id);
                break;
            case "chat":
                state.cleanupView = mountChat(view, state.user);
                break;
            case "profile":
                renderProfileFallback();
                break;
            default:
                renderNotFound();
        }
    } catch (error) {
        showRouteError(error);
    }
}

function renderProfileFallback() {
    view.innerHTML = `
        <section class="auth-shell"><div class="auth-card">
            <p class="chat-eyebrow">YOUR ACCOUNT</p><h1>Profile settings</h1>
            <p class="auth-subtitle">Profile settings are still on the existing account page during migration.</p>
            <a class="btn btn-accent" href="/profile">Open account settings</a>
        </div></section>`;
}

function renderNotFound() {
    view.innerHTML = `<section class="auth-shell"><div class="auth-card"><h1>Page not found</h1><a class="auth-link" href="#/">Return to the feed</a></div></section>`;
}

document.querySelector("[data-logout]").addEventListener("click", async () => {
    try {
        await api("/api/logout", { method: "POST" });
    } catch (error) {
        status.textContent = error.message;
        status.hidden = false;
    }
    if (state.cleanupView) state.cleanupView();
    state.cleanupView = null;
    state.user = null;
    updateNavigation();
    navigate("/login");
});

window.addEventListener("hashchange", renderRoute);
window.addEventListener("auth:expired", () => {
    state.user = null;
    updateNavigation();
    const route = currentRoute();
    if (route.name !== "login" && route.name !== "register") navigate("/login", true);
});

try {
    state.user = await api("/api/me");
} catch {
    state.user = null;
}
updateNavigation();
if (!window.location.hash) {
    navigate(state.user ? "/" : "/login", true);
} else {
    await renderRoute();
}