import { api } from "./api.js";
import { navigate } from "./router.js";

export function renderLogin(view, onLogin) {
    view.innerHTML = `
        <section class="auth-shell">
            <div class="auth-card">
                <p class="chat-eyebrow">WELCOME BACK</p>
                <h1>Log in</h1>
                <p class="auth-subtitle">Sign in to join the conversation.</p>
                <form class="auth-form" data-login-form>
                    <label for="login-identifier">Username or email</label>
                    <input id="login-identifier" name="identifier" autocomplete="username" required>
                    <label for="login-password">Password</label>
                    <input id="login-password" name="password" type="password" autocomplete="current-password" required>
                    <p class="alert alert-error" data-form-error hidden></p>
                    <button class="btn btn-accent" type="submit">Log in</button>
                </form>
                <a class="auth-link" href="#/register">Create an account</a>
            </div>
        </section>`;

    const form = view.querySelector("[data-login-form]");
    const error = form.querySelector("[data-form-error]");
    form.addEventListener("submit", async (event) => {
        event.preventDefault();
        const button = form.querySelector("button[type=submit]");
        button.disabled = true;
        error.hidden = true;
        try {
            const user = await api("/api/login", {
                method: "POST",
                body: {
                    identifier: form.elements.identifier.value,
                    password: form.elements.password.value,
                },
            });
            onLogin(user);
            navigate("/");
        } catch (requestError) {
            error.textContent = requestError.message;
            error.hidden = false;
        } finally {
            button.disabled = false;
        }
    });
}

export function renderRegister(view) {
    view.innerHTML = `
        <section class="auth-shell">
            <div class="auth-card">
                <p class="chat-eyebrow">JOIN THE COMMUNITY</p>
                <h1>Create account</h1>
                <p class="auth-subtitle">A few details, then you're in.</p>
                <form class="auth-form register-form" data-register-form>
                    <label for="register-username">Username</label>
                    <input id="register-username" name="username" minlength="3" maxlength="30" autocomplete="username" required>
                    <div class="register-fields">
                        <div><label for="register-first">First name</label><input id="register-first" name="firstName" minlength="2" maxlength="40" autocomplete="given-name" required></div>
                        <div><label for="register-last">Last name</label><input id="register-last" name="lastName" minlength="2" maxlength="40" autocomplete="family-name" required></div>
                    </div>
                    <div class="register-fields">
                        <div><label for="register-age">Age</label><input id="register-age" name="age" type="number" min="1" max="120" required></div>
                        <div><label for="register-gender">Gender</label><select id="register-gender" name="gender" required><option value="">Choose...</option><option value="male">Male</option><option value="female">Female</option></select></div>
                    </div>
                    <label for="register-email">Email</label>
                    <input id="register-email" name="email" type="email" autocomplete="email" required>
                    <label for="register-password">Password</label>
                    <input id="register-password" name="password" type="password" minlength="8" maxlength="72" autocomplete="new-password" required>
                    <p class="alert alert-error" data-form-error hidden></p>
                    <button class="btn btn-accent" type="submit">Create account</button>
                </form>
                <a class="auth-link" href="#/login">Already registered? Log in</a>
            </div>
        </section>`;

    const form = view.querySelector("[data-register-form]");
    const error = form.querySelector("[data-form-error]");
    form.addEventListener("submit", async (event) => {
        event.preventDefault();
        const button = form.querySelector("button[type=submit]");
        button.disabled = true;
        error.hidden = true;
        const values = new FormData(form);
        try {
            await api("/api/register", {
                method: "POST",
                body: {
                    username: values.get("username"),
                    age: Number(values.get("age")),
                    gender: values.get("gender"),
                    firstName: values.get("firstName"),
                    lastName: values.get("lastName"),
                    email: values.get("email"),
                    password: values.get("password"),
                },
            });
            navigate("/login");
        } catch (requestError) {
            error.textContent = requestError.message;
            error.hidden = false;
        } finally {
            button.disabled = false;
        }
    });
}