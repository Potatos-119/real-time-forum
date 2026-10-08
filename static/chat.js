document.addEventListener("DOMContentLoaded", () => {
    const page = document.querySelector(".chat-page");
    const list = document.querySelector("#chat-people-list");
    const listStatus = document.querySelector("#chat-people-status");
    const searchInput = document.querySelector("#chat-people-search");
    const searchEmpty = document.querySelector("#chat-search-empty");
    const peopleCount = document.querySelector("#chat-people-count");
    const conversationName = document.querySelector("#chat-conversation-name");
    const conversationPresence = document.querySelector("#chat-conversation-presence");
    const messages = document.querySelector("#chat-messages");
    const composeForm = document.querySelector("#chat-compose-form");
    const messageInput = document.querySelector("#chat-message-input");
    const sendButton = document.querySelector("#chat-send-button");
    const connectionStatus = document.querySelector("#chat-connection-status");
    const currentUsername = page.dataset.currentUser;
    const usersById = new Map();
    const renderedMessageIds = new Set();
    let selectedButton = null;
    let selectedUser = null;
    let historyRequest = 0;
    let socket = null;
    let reconnectDelay = 1000;
    let reconnectTimer = null;

    const showMessageStatus = (text) => {
        messages.replaceChildren();
        const status = document.createElement("p");
        status.className = "chat-empty-state";
        status.textContent = text;
        messages.append(status);
    };

    const requestJson = async (url) => {
        const response = await fetch(url, { headers: { Accept: "application/json" } });
        const payload = await response.json().catch(() => null);
        if (response.status === 401) {
            window.location.assign("/login");
            throw new Error("Your session expired. Please log in again.");
        }
        if (!response.ok) {
            throw new Error(payload?.error || `Request failed (${response.status}).`);
        }
        return payload;
    };

    const formatTime = (value) => {
        const date = new Date(value);
        if (Number.isNaN(date.getTime())) return "";
        return new Intl.DateTimeFormat(undefined, {
            month: "short",
            day: "numeric",
            hour: "numeric",
            minute: "2-digit",
        }).format(date);
    };

    const appendMessage = (message) => {
        if (renderedMessageIds.has(String(message.id))) return;
        renderedMessageIds.add(String(message.id));

        const item = document.createElement("article");
        item.className = "chat-message" + (message.fromUsername === currentUsername ? " is-mine" : "");

        const meta = document.createElement("div");
        meta.className = "chat-message-meta";
        const sender = document.createElement("span");
        sender.textContent = message.fromUsername;
        const timestamp = document.createElement("time");
        timestamp.dateTime = message.createdAt;
        timestamp.textContent = formatTime(message.createdAt);
        meta.append(sender, timestamp);

        const content = document.createElement("p");
        content.className = "chat-message-content";
        content.textContent = message.content;
        item.append(meta, content);
        messages.append(item);
        messages.scrollTop = messages.scrollHeight;
    };

    const updateComposer = () => {
        const connected = socket && socket.readyState === WebSocket.OPEN;
        messageInput.disabled = !selectedUser || !connected;
        sendButton.disabled = !selectedUser || !connected;
    };

    const connectSocket = () => {
        const scheme = window.location.protocol === "https:" ? "wss:" : "ws:";
        socket = new WebSocket(`${scheme}//${window.location.host}/ws`);

        socket.addEventListener("open", () => {
            reconnectDelay = 1000;
            connectionStatus.textContent = "Connected. Messages send live.";
            connectionStatus.classList.add("is-connected");
            updateComposer();
        });

        socket.addEventListener("message", (event) => {
            let payload;
            try {
                payload = JSON.parse(event.data);
            } catch {
                return;
            }

            if (payload.type === "presence") {
                const user = usersById.get(payload.userId);
                if (user) {
                    user.online = payload.online;
                    const button = list.querySelector(`[data-user-id="${CSS.escape(user.id)}"]`);
                    const status = button?.querySelector(".chat-person-status");
                    if (status) {
                        status.lastChild.textContent = payload.online ? "Online" : "Offline";
                        status.querySelector(".chat-status-dot").classList.toggle("is-online", payload.online);
                    }
                }
                if (selectedUser?.id === payload.userId) {
                    conversationPresence.textContent = payload.online ? "Online now" : "Offline";
                }
                return;
            }

            if (payload.type === "error") {
                connectionStatus.textContent = payload.error || "The message could not be sent.";
                return;
            }

            if (payload.type === "message" && selectedUser &&
                (payload.from === selectedUser.id || payload.to === selectedUser.id)) {
                appendMessage(payload);
            }
        });

        socket.addEventListener("close", () => {
            connectionStatus.textContent = "Connection lost. Reconnecting...";
            connectionStatus.classList.remove("is-connected");
            updateComposer();
            clearTimeout(reconnectTimer);
            reconnectTimer = setTimeout(connectSocket, reconnectDelay);
            reconnectDelay = Math.min(reconnectDelay * 2, 10000);
        });

        socket.addEventListener("error", () => socket.close());
    };

    const loadMessages = async (user) => {
        conversationName.textContent = user.username;
        conversationPresence.textContent = user.online ? "Online now" : "Offline";
        showMessageStatus("Loading conversation...");
        renderedMessageIds.clear();
        const requestNumber = ++historyRequest;

        try {
            const history = await requestJson(`/api/messages?with=${encodeURIComponent(user.id)}`);
            if (requestNumber !== historyRequest) return;
            if (!Array.isArray(history)) throw new Error("The server returned invalid message history.");
            messages.replaceChildren();

            if (!history.length) {
                showMessageStatus("No messages yet. Your conversation starts here.");
                return;
            }

            history.forEach(appendMessage);
            messages.scrollTop = messages.scrollHeight;
        } catch (error) {
            if (requestNumber === historyRequest) showMessageStatus(error.message);
        }
    };

    const selectUser = (user, button) => {
        selectedUser = user;
        if (selectedButton) {
            selectedButton.classList.remove("is-selected");
            selectedButton.setAttribute("aria-pressed", "false");
        }
        selectedButton = button;
        button.classList.add("is-selected");
        button.setAttribute("aria-pressed", "true");
        updateComposer();
        loadMessages(user);
    };

    const filterPeople = () => {
        const query = searchInput.value.trim().toLocaleLowerCase();
        let visibleCount = 0;
        list.querySelectorAll(".chat-person").forEach((button) => {
            const matches = button.dataset.username.includes(query);
            button.hidden = !matches;
            if (matches) visibleCount++;
        });
        searchEmpty.hidden = !query || visibleCount > 0;
    };

    const loadUsers = async () => {
        try {
            const users = await requestJson("/api/users");
            if (!Array.isArray(users)) throw new Error("The server returned an invalid people list.");
            listStatus.textContent = users.length ? "Select someone to open your history." : "No other users yet.";
            peopleCount.textContent = users.length;
            list.replaceChildren();

            users.forEach((user) => {
                usersById.set(user.id, user);
                const button = document.createElement("button");
                button.type = "button";
                button.className = "chat-person";
                button.dataset.userId = user.id;
                button.dataset.username = user.username.toLocaleLowerCase();
                button.setAttribute("aria-pressed", "false");

                const avatar = document.createElement("span");
                avatar.className = "chat-person-avatar";
                avatar.textContent = user.username.slice(0, 1).toUpperCase();
                const details = document.createElement("span");
                details.className = "chat-person-details";
                const name = document.createElement("span");
                name.className = "chat-person-name";
                name.textContent = user.username;
                const status = document.createElement("span");
                status.className = "chat-person-status";
                const dot = document.createElement("span");
                dot.className = "chat-status-dot" + (user.online ? " is-online" : "");
                status.append(dot, document.createTextNode(user.online ? "Online" : "Offline"));
                details.append(name, status);
                button.append(avatar, details);
                button.addEventListener("click", () => selectUser(user, button));
                list.append(button);
            });

            filterPeople();
            if (users.length) selectUser(users[0], list.firstElementChild);
        } catch (error) {
            listStatus.textContent = error.message;
            peopleCount.textContent = "0";
        }
    };

    composeForm.addEventListener("submit", (event) => {
        event.preventDefault();
        const content = messageInput.value.trim();
        if (!content || !selectedUser || !socket || socket.readyState !== WebSocket.OPEN) return;
        socket.send(JSON.stringify({ type: "message", to: selectedUser.id, content }));
        messageInput.value = "";
        messageInput.focus();
    });

    searchInput.addEventListener("input", filterPeople);
    connectSocket();
    loadUsers();
});