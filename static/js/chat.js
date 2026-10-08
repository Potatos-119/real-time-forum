import { api } from "./api.js";

export function mountChat(view, currentUser) {
    view.innerHTML = `
        <section class="chat-page">
            <header class="chat-heading">
                <div><p class="chat-eyebrow">PRIVATE CONVERSATIONS</p><h1>Chat</h1></div>
                <span class="chat-history-label"><span></span> Live messages</span>
            </header>
            <section class="chat-layout" aria-label="Private messages">
                <aside class="chat-people">
                    <div class="chat-people-heading"><h2>People</h2><span class="chat-count" data-count>0</span></div>
                    <label class="chat-search"><span class="visually-hidden">Search people</span><input type="search" data-search placeholder="Search people" autocomplete="off"></label>
                    <p class="chat-muted" data-people-status role="status">Loading people...</p>
                    <div class="chat-people-list" data-people-list></div>
                    <p class="chat-muted" data-search-empty hidden>No people match that search.</p>
                </aside>
                <section class="chat-conversation" aria-live="polite">
                    <header class="chat-conversation-header">
                        <div class="chat-empty-avatar" data-conversation-avatar>&#8594;</div>
                        <div><h2 data-conversation-name>Choose a conversation</h2><p data-presence>Your message history will appear here</p></div>
                    </header>
                    <div class="chat-messages" data-messages><p class="chat-empty-state">Select someone to see your conversation.</p></div>
                    <form class="chat-compose" data-compose>
                        <input type="text" data-message-input aria-label="Message" placeholder="Write a message..." maxlength="4000" autocomplete="off" disabled>
                        <button class="btn btn-accent" data-send type="submit" disabled>Send</button>
                        <p data-connection role="status">Connecting to chat...</p>
                    </form>
                </section>
            </section>
        </section>`;

    const list = view.querySelector("[data-people-list]");
    const peopleStatus = view.querySelector("[data-people-status]");
    const search = view.querySelector("[data-search]");
    const searchEmpty = view.querySelector("[data-search-empty]");
    const count = view.querySelector("[data-count]");
    const messages = view.querySelector("[data-messages]");
    const name = view.querySelector("[data-conversation-name]");
    const avatar = view.querySelector("[data-conversation-avatar]");
    const presence = view.querySelector("[data-presence]");
    const compose = view.querySelector("[data-compose]");
    const input = view.querySelector("[data-message-input]");
    const send = view.querySelector("[data-send]");
    const connection = view.querySelector("[data-connection]");
    const usersById = new Map();
    const renderedIds = new Set();
    let selectedUser = null;
    let selectedButton = null;
    let historyRequest = 0;
    let socket = null;
    let disposed = false;
    let reconnectDelay = 1000;
    let reconnectTimer;

    const showStatus = (text) => {
        messages.replaceChildren();
        const paragraph = document.createElement("p");
        paragraph.className = "chat-empty-state";
        paragraph.textContent = text;
        messages.append(paragraph);
    };

    const updateComposer = () => {
        const connected = socket?.readyState === WebSocket.OPEN;
        input.disabled = !selectedUser || !connected;
        send.disabled = !selectedUser || !connected;
    };

    const formatDate = (value) => {
        const date = new Date(value);
        return Number.isNaN(date.getTime()) ? "" : new Intl.DateTimeFormat(undefined, {
            month: "short", day: "numeric", hour: "numeric", minute: "2-digit",
        }).format(date);
    };

    const appendMessage = (message) => {
        const id = String(message.id);
        if (renderedIds.has(id)) return;
        renderedIds.add(id);
        if (messages.firstElementChild?.classList.contains("chat-empty-state")) messages.replaceChildren();
        const item = document.createElement("article");
        item.className = "chat-message" + (message.fromUsername === currentUser.username ? " is-mine" : "");
        const meta = document.createElement("div");
        meta.className = "chat-message-meta";
        const sender = document.createElement("span");
        sender.textContent = message.fromUsername;
        const time = document.createElement("time");
        time.dateTime = message.createdAt;
        time.textContent = formatDate(message.createdAt);
        meta.append(sender, time);
        const text = document.createElement("p");
        text.className = "chat-message-content";
        text.textContent = message.content;
        item.append(meta, text);
        messages.append(item);
        messages.scrollTop = messages.scrollHeight;
    };

    const updatePresence = (userID, online) => {
        const user = usersById.get(userID);
        if (!user) return;
        user.online = online;
        const button = list.querySelector(`[data-user-id="${CSS.escape(userID)}"]`);
        const status = button?.querySelector(".chat-person-status");
        status?.querySelector(".chat-status-dot")?.classList.toggle("is-online", online);
        if (status?.lastChild) status.lastChild.textContent = online ? "Online" : "Offline";
        if (selectedUser?.id === userID) presence.textContent = online ? "Online now" : "Offline";
    };

    const connect = () => {
        if (disposed) return;
        const scheme = window.location.protocol === "https:" ? "wss:" : "ws:";
        socket = new WebSocket(`${scheme}//${window.location.host}/ws`);
        socket.addEventListener("open", () => {
            reconnectDelay = 1000;
            connection.textContent = "Connected. Messages send live.";
            connection.classList.add("is-connected");
            updateComposer();
        });
        socket.addEventListener("message", (event) => {
            let payload;
            try { payload = JSON.parse(event.data); } catch { return; }
            if (payload.type === "presence") {
                updatePresence(payload.userId, payload.online);
            } else if (payload.type === "error") {
                connection.textContent = payload.error || "Message could not be sent.";
            } else if (payload.type === "message" && selectedUser &&
                (payload.from === selectedUser.id || payload.to === selectedUser.id)) {
                appendMessage(payload);
            }
        });
        socket.addEventListener("close", () => {
            connection.textContent = "Connection lost. Reconnecting...";
            connection.classList.remove("is-connected");
            updateComposer();
            if (!disposed) {
                reconnectTimer = setTimeout(connect, reconnectDelay);
                reconnectDelay = Math.min(reconnectDelay * 2, 10000);
            }
        });
        socket.addEventListener("error", () => socket.close());
    };

    const loadHistory = async (user) => {
        const requestID = ++historyRequest;
        renderedIds.clear();
        showStatus("Loading conversation...");
        try {
            const history = await api(`/api/messages?with=${encodeURIComponent(user.id)}`);
            if (requestID !== historyRequest) return;
            if (!Array.isArray(history)) throw new Error("Invalid conversation history.");
            messages.replaceChildren();
            if (!history.length) {
                showStatus("No messages yet. Start the conversation below.");
                return;
            }
            history.forEach(appendMessage);
            messages.scrollTop = messages.scrollHeight;
        } catch (error) {
            if (requestID === historyRequest) showStatus(error.message);
        }
    };

    const selectUser = (user, button) => {
        selectedUser = user;
        selectedButton?.classList.remove("is-selected");
        selectedButton?.setAttribute("aria-pressed", "false");
        selectedButton = button;
        button.classList.add("is-selected");
        button.setAttribute("aria-pressed", "true");
        name.textContent = user.username;
        avatar.textContent = user.username.slice(0, 1).toUpperCase();
        presence.textContent = user.online ? "Online now" : "Offline";
        updateComposer();
        loadHistory(user);
    };

    const filterUsers = () => {
        const query = search.value.trim().toLocaleLowerCase();
        let visible = 0;
        list.querySelectorAll(".chat-person").forEach((button) => {
            button.hidden = !button.dataset.username.includes(query);
            if (!button.hidden) visible++;
        });
        searchEmpty.hidden = !query || visible > 0;
    };

    const loadUsers = async () => {
        try {
            const users = await api("/api/users");
            if (!Array.isArray(users)) throw new Error("Invalid people list.");
            count.textContent = String(users.length);
            peopleStatus.textContent = users.length ? "Choose someone to open a conversation." : "No other users yet.";
            list.replaceChildren();
            users.forEach((user) => {
                usersById.set(user.id, user);
                const button = document.createElement("button");
                button.type = "button";
                button.className = "chat-person";
                button.dataset.userId = user.id;
                button.dataset.username = user.username.toLocaleLowerCase();
                button.setAttribute("aria-pressed", "false");
                const initials = document.createElement("span");
                initials.className = "chat-person-avatar";
                initials.textContent = user.username.slice(0, 1).toUpperCase();
                const details = document.createElement("span");
                details.className = "chat-person-details";
                const username = document.createElement("span");
                username.className = "chat-person-name";
                username.textContent = user.username;
                const status = document.createElement("span");
                status.className = "chat-person-status";
                const dot = document.createElement("span");
                dot.className = "chat-status-dot" + (user.online ? " is-online" : "");
                status.append(dot, document.createTextNode(user.online ? "Online" : "Offline"));
                details.append(username, status);
                button.append(initials, details);
                button.addEventListener("click", () => selectUser(user, button));
                list.append(button);
            });
            filterUsers();
            if (users.length) selectUser(users[0], list.firstElementChild);
        } catch (error) {
            peopleStatus.textContent = error.message;
        }
    };

    compose.addEventListener("submit", (event) => {
        event.preventDefault();
        const content = input.value.trim();
        if (!content || !selectedUser || socket?.readyState !== WebSocket.OPEN) return;
        socket.send(JSON.stringify({ type: "message", to: selectedUser.id, content }));
        input.value = "";
        input.focus();
    });
    search.addEventListener("input", filterUsers);
    connect();
    loadUsers();

    return () => {
        disposed = true;
        clearTimeout(reconnectTimer);
        if (socket && socket.readyState < WebSocket.CLOSING) socket.close();
    };
}