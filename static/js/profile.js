import { api } from "./api.js";
import { addPostCard } from "./posts.js";

function showFormError(form, message) {
    const error = form.querySelector("[data-form-error]");
    error.textContent = message;
    error.hidden = false;
}

export async function renderProfile(view, onUsernameUpdated) {
    view.innerHTML = `
        <section class="container spa-profile">
            <header class="spa-page-heading"><div><p class="chat-eyebrow">YOUR ACCOUNT</p><h1 data-profile-name>Profile</h1></div></header>
            <div class="tabs" role="tablist" aria-label="Profile sections">
                <button class="tab-label is-current" type="button" role="tab" aria-selected="true" data-profile-tab="posts">My posts</button>
                <button class="tab-label" type="button" role="tab" aria-selected="false" data-profile-tab="liked">Liked posts</button>
                <button class="tab-label" type="button" role="tab" aria-selected="false" data-profile-tab="settings">Settings</button>
            </div>
            <section class="tab-panel" data-profile-panel="posts"><div data-my-posts><p class="chat-muted">Loading posts...</p></div></section>
            <section class="tab-panel" data-profile-panel="liked" hidden><div data-liked-posts></div></section>
            <section class="tab-panel" data-profile-panel="settings" hidden>
                <article class="card profile-setting">
                    <h2>Change username</h2>
                    <form class="auth-form" data-username-form>
                        <label for="profile-username">New username</label><input id="profile-username" name="username" minlength="3" maxlength="30" required>
                        <p class="alert alert-error" data-form-error hidden></p>
                        <p class="alert alert-success" data-form-success hidden></p>
                        <button class="btn btn-accent" type="submit">Update username</button>
                    </form>
                </article>
                <article class="card profile-setting">
                    <h2>Change password</h2>
                    <form class="auth-form" data-password-form>
                        <label for="profile-current-password">Current password</label><input id="profile-current-password" type="password" name="currentPassword" autocomplete="current-password" required>
                        <label for="profile-new-password">New password</label><input id="profile-new-password" type="password" name="newPassword" minlength="8" maxlength="72" autocomplete="new-password" required>
                        <p class="alert alert-error" data-form-error hidden></p>
                        <p class="alert alert-success" data-form-success hidden></p>
                        <button class="btn btn-accent" type="submit">Update password</button>
                    </form>
                </article>
            </section>
        </section>`;

    const panels = [...view.querySelectorAll("[data-profile-panel]")];
    view.querySelectorAll("[data-profile-tab]").forEach((tab) => {
        tab.addEventListener("click", () => {
            const selected = tab.dataset.profileTab;
            view.querySelectorAll("[data-profile-tab]").forEach((item) => {
                const active = item === tab;
                item.classList.toggle("is-current", active);
                item.setAttribute("aria-selected", String(active));
            });
            panels.forEach((panel) => { panel.hidden = panel.dataset.profilePanel !== selected; });
        });
    });

    try {
        const profile = await api("/api/profile");
        view.querySelector("[data-profile-name]").textContent = profile.username;
        const myPosts = view.querySelector("[data-my-posts]");
        const likedPosts = view.querySelector("[data-liked-posts]");
        myPosts.replaceChildren();
        likedPosts.replaceChildren();
        if (profile.posts?.length) profile.posts.forEach((post) => addPostCard(myPosts, post));
        else myPosts.textContent = "You have not posted anything yet.";
        if (profile.likedPosts?.length) profile.likedPosts.forEach((post) => addPostCard(likedPosts, post));
        else likedPosts.textContent = "You have not liked any posts yet.";
    } catch (error) {
        const alert = document.createElement("p");
        alert.className = "alert alert-error";
        alert.textContent = error.message;
        view.querySelector("[data-profile-panel=posts]").prepend(alert);
    }

    const usernameForm = view.querySelector("[data-username-form]");
    usernameForm.addEventListener("submit", async (event) => {
        event.preventDefault();
        usernameForm.querySelector("[data-form-error]").hidden = true;
        usernameForm.querySelector("[data-form-success]").hidden = true;
        try {
            const result = await api("/api/profile/username", { method: "POST", body: { username: usernameForm.elements.username.value } });
            view.querySelector("[data-profile-name]").textContent = result.username;
            usernameForm.querySelector("[data-form-success]").textContent = "Username updated.";
            usernameForm.querySelector("[data-form-success]").hidden = false;
            onUsernameUpdated(result.username);
        } catch (error) {
            showFormError(usernameForm, error.message);
        }
    });

    const passwordForm = view.querySelector("[data-password-form]");
    passwordForm.addEventListener("submit", async (event) => {
        event.preventDefault();
        passwordForm.querySelector("[data-form-error]").hidden = true;
        passwordForm.querySelector("[data-form-success]").hidden = true;
        try {
            await api("/api/profile/password", { method: "POST", body: {
                currentPassword: passwordForm.elements.currentPassword.value,
                newPassword: passwordForm.elements.newPassword.value,
            } });
            passwordForm.reset();
            passwordForm.querySelector("[data-form-success]").textContent = "Password updated.";
            passwordForm.querySelector("[data-form-success]").hidden = false;
        } catch (error) {
            showFormError(passwordForm, error.message);
        }
    });
}