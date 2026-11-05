import { api } from "./api.js";

export const ALLOW_OFFLINE_MESSAGING = false; // only online users can be messaged
const HISTORY_PAGE_SIZE = 10;
const OLDER_MESSAGES_THROTTLE_MS = 120;

// one socket for the whole app, opened at login and closed at logout
let socket = null;
let me = null;
let reconnecting = false;
let reconnectDelay = 1000;
let reconnectTimer;
let chatView = null; // the open Chat page, or null on any other page
const unread = new Map(); // user id -> number of unread messages from them

const isConnected = () => socket?.readyState === WebSocket.OPEN;

const updateNavBadge = () => {
    document.querySelector("[data-chat-unread]").hidden = unread.size === 0;
};

// loads the people list and updates the unread counts
const syncUsers = async () => {
    const user = me;
    const users = await api("/api/users");
    if (!Array.isArray(users)) throw new Error("Invalid people list.");
    if (me !== user) return users;
    unread.clear();
    users.forEach((person) => {
        if (person.unread) unread.set(person.id, person.unread);
    });
    updateNavBadge();
    return users;
};

const markRead = (userID) => {
    unread.delete(userID);
    updateNavBadge();
    api("/api/messages/read", { method: "POST", body: { with: userID } }).catch(() => {});
};

const handleMessage = (message) => {
    const otherID = message.from === me.id ? message.to : message.from;
    if (message.from === otherID) {
        if (chatView?.isOpen(otherID)) {
            markRead(otherID);
        } else {
            unread.set(otherID, (unread.get(otherID) || 0) + 1);
            updateNavBadge();
        }
    }
    chatView?.onMessage(message, otherID);
};

const connect = () => {
    const scheme = window.location.protocol === "https:" ? "wss:" : "ws:";
    const ws = new WebSocket(`${scheme}//${window.location.host}/ws`);
    socket = ws;
    ws.addEventListener("open", () => {
        reconnectDelay = 1000;
        chatView?.onConnection();
        // messages may have arrived while the socket was down
        if (!chatView) syncUsers().catch(() => {});
        else if (reconnecting) chatView.reload();
        reconnecting = false;
    });
    ws.addEventListener("message", (event) => {
        let payload;
        try { payload = JSON.parse(event.data); } catch { return; }
        if (!me) return;
        if (payload.type === "message") handleMessage(payload);
        else if (payload.type === "presence") chatView?.onPresence(payload.userId, payload.online);
        else if (payload.type === "read") chatView?.onRead(payload.by, payload.lastReadId);
        else if (payload.type === "error") chatView?.onError(payload.error);
    });
    ws.addEventListener("close", () => {
        if (socket !== ws) return; // this socket was already replaced by stopChat()
        chatView?.onConnection();
        reconnecting = true;
        reconnectTimer = setTimeout(connect, reconnectDelay);
        reconnectDelay = Math.min(reconnectDelay * 2, 10000);
    });
    ws.addEventListener("error", () => ws.close());
};

export function startChat(user) {
    stopChat();
    me = user;
    connect();
}

export function stopChat() {
    clearTimeout(reconnectTimer);
    const ws = socket;
    socket = null;
    me = null;
    reconnecting = false;
    reconnectDelay = 1000;
    if (ws && ws.readyState < WebSocket.CLOSING) ws.close();
    unread.clear();
    updateNavBadge();
}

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
    let disposed = false;
    let oldestMessageID = null;
    let hasMoreHistory = false;
    let loadingOlder = false;
    let olderLoadTimer = null;

    const findButton = (userID) => list.querySelector(`[data-user-id="${CSS.escape(userID)}"]`);

    const showStatus = (text) => {
        messages.replaceChildren();
        const paragraph = document.createElement("p");
        paragraph.className = "chat-empty-state";
        paragraph.textContent = text;
        messages.append(paragraph);
    };

    const updateComposer = () => {
        const recipientAvailable = selectedUser && (selectedUser.online || ALLOW_OFFLINE_MESSAGING);
        const canSend = Boolean(recipientAvailable && isConnected());
        input.disabled = !canSend;
        send.disabled = !canSend;
        input.placeholder = selectedUser && !selectedUser.online && !ALLOW_OFFLINE_MESSAGING
            ? "This person must be online to message"
            : "Write a message...";
    };

    const showConnection = () => {
        if (!isConnected()) {
            connection.textContent = "Connection lost. Reconnecting...";
        } else if (selectedUser && !selectedUser.online && !ALLOW_OFFLINE_MESSAGING) {
            connection.textContent = "This person is offline. Sending is disabled.";
        } else {
            connection.textContent = "Connected. Messages send live.";
        }
        connection.classList.toggle("is-connected", isConnected());
        updateComposer();
    };

    const formatDate = (value) => {
        const date = new Date(value);
        return Number.isNaN(date.getTime()) ? "" : new Intl.DateTimeFormat(undefined, {
            month: "short", day: "numeric", hour: "numeric", minute: "2-digit",
        }).format(date);
    };

    const createMessageElement = (message) => {
        const id = String(message.id);
        const item = document.createElement("article");
        item.className = "chat-message" + (message.from === currentUser.id ? " is-mine" : "");
        item.dataset.messageId = id;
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
        return item;
    };

    const appendMessage = (message) => {
        const id = String(message.id);
        if (renderedIds.has(id)) return;
        renderedIds.add(id);
        if (messages.firstElementChild?.classList.contains("chat-empty-state")) messages.replaceChildren();
        const wasNearBottom = messages.scrollHeight - messages.scrollTop - messages.clientHeight < 80;
        const item = createMessageElement(message);
        messages.append(item);
        if (wasNearBottom) messages.scrollTop = messages.scrollHeight;
    };

    // shows "Seen" under my last message that the other user has read
    const showSeen = () => {
        messages.querySelector(".chat-seen")?.remove();
        const seenId = selectedUser?.seenId || 0;
        const seen = [...messages.querySelectorAll(".chat-message.is-mine")]
            .filter((item) => Number(item.dataset.messageId) <= seenId);
        if (!seen.length) return;
        const label = document.createElement("p");
        label.className = "chat-seen";
        label.textContent = "Seen";
        seen[seen.length - 1].after(label);
    };

    const updatePresence = (userID, online) => {
        const user = usersById.get(userID);
        if (!user) {
            loadUsers(); // new user that is not in the list yet
            return;
        }
        user.online = online;
        const status = findButton(userID)?.querySelector(".chat-person-status");
        status?.querySelector(".chat-status-dot")?.classList.toggle("is-online", online);
        if (status?.lastChild) status.lastChild.textContent = online ? "Online" : "Offline";
        if (selectedUser?.id === userID) {
            presence.textContent = online ? "Online now" : "Offline";
            showConnection();
        }
    };

    const loadHistory = async (user) => {
        const requestID = ++historyRequest;
        clearTimeout(olderLoadTimer);
        olderLoadTimer = null;
        renderedIds.clear();
        oldestMessageID = null;
        hasMoreHistory = false;
        loadingOlder = false;
        showStatus("Loading conversation...");
        try {
            const history = await api(`/api/messages?with=${encodeURIComponent(user.id)}`);
            if (disposed || requestID !== historyRequest) return;
            if (!Array.isArray(history)) throw new Error("Invalid conversation history.");
            messages.replaceChildren();
            if (!history.length) {
                showStatus("No messages yet. Start the conversation below.");
                return;
            }
            oldestMessageID = history[0].id;
            hasMoreHistory = history.length === HISTORY_PAGE_SIZE;
            history.forEach(appendMessage);
            showSeen();
            messages.scrollTop = messages.scrollHeight;
        } catch (error) {
            if (!disposed && requestID === historyRequest) showStatus(error.message);
        }
    };

    const loadOlderHistory = async () => {
        if (loadingOlder || !hasMoreHistory || !selectedUser || oldestMessageID === null) return;
        loadingOlder = true;
        const userID = selectedUser.id;
        const requestID = historyRequest;
        try {
            const older = await api(`/api/messages?with=${encodeURIComponent(userID)}&before=${encodeURIComponent(oldestMessageID)}`);
            if (disposed || requestID !== historyRequest || selectedUser?.id !== userID) return;
            if (!Array.isArray(older)) throw new Error("Invalid conversation history.");
            hasMoreHistory = older.length === HISTORY_PAGE_SIZE;
            if (!older.length) return;

            const previousHeight = messages.scrollHeight;
            const previousTop = messages.scrollTop;
            const fragment = document.createDocumentFragment();
            older.forEach((message) => {
                const id = String(message.id);
                if (renderedIds.has(id)) return;
                renderedIds.add(id);
                fragment.append(createMessageElement(message));
            });
            const firstMessage = messages.firstElementChild;
            messages.insertBefore(fragment, firstMessage);
            oldestMessageID = older[0].id;
            showSeen();
            messages.scrollTop = previousTop + messages.scrollHeight - previousHeight;
        } catch (error) {
            if (!disposed && requestID === historyRequest) connection.textContent = error.message;
        } finally {
            if (requestID === historyRequest && selectedUser?.id === userID) loadingOlder = false;
        }
    };

    const markSelected = (user, button) => {
        selectedUser = user;
        selectedButton?.classList.remove("is-selected");
        selectedButton?.setAttribute("aria-pressed", "false");
        selectedButton = button;
        button.classList.add("is-selected");
        button.setAttribute("aria-pressed", "true");
        button.querySelector(".chat-unread-dot").hidden = true;
        if (unread.has(user.id)) markRead(user.id);
        showConnection();
    };

    const selectUser = (user, button) => {
        markSelected(user, button);
        name.textContent = user.username;
        avatar.textContent = user.username.slice(0, 1).toUpperCase();
        presence.textContent = user.online ? "Online now" : "Offline";
        showConnection();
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
            const users = await syncUsers();
            if (disposed) return;
            count.textContent = String(users.length);
            peopleStatus.textContent = users.length ? "Choose someone to open a conversation." : "No other users yet.";
            list.replaceChildren();
            usersById.clear();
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
                const unreadDot = document.createElement("span");
                unreadDot.className = "chat-unread-dot";
                unreadDot.title = "Unread messages";
                unreadDot.hidden = !user.unread;
                button.append(initials, details, unreadDot);
                button.addEventListener("click", () => selectUser(user, button));
                list.append(button);
                // keep the open conversation selected after a reload
                if (selectedUser?.id === user.id) {
                    markSelected(user, button);
                    if (user.unread) loadHistory(user);
                }
            });
            filterUsers();
            if (!selectedUser && users.length) selectUser(users[0], list.firstElementChild);
        } catch (error) {
            if (!disposed) peopleStatus.textContent = error.message;
        }
    };

    const handlers = {
        isOpen: (userID) => selectedUser?.id === userID,
        onConnection: showConnection,
        onPresence: updatePresence,
        onError: (text) => { connection.textContent = text || "Message could not be sent."; },
        onRead: (userID, lastReadId) => {
            const user = usersById.get(userID);
            if (user) user.seenId = lastReadId;
            if (selectedUser?.id === userID) showSeen();
        },
        onMessage: (message, otherID) => {
            const button = findButton(otherID);
            if (!button) {
                loadUsers(); // new user that is not in the list yet
                return;
            }
            list.prepend(button); // move this conversation to the top
            if (selectedUser?.id === otherID) appendMessage(message);
            else if (message.from === otherID) button.querySelector(".chat-unread-dot").hidden = false;
        },
        reload: loadUsers,
    };
    chatView = handlers;

    compose.addEventListener("submit", (event) => {
        event.preventDefault();
        const content = input.value.trim();
        if (!content || !selectedUser || !isConnected() || (!selectedUser.online && !ALLOW_OFFLINE_MESSAGING)) return;
        socket.send(JSON.stringify({ type: "message", to: selectedUser.id, content }));
        input.value = "";
        input.focus();
    });
    messages.addEventListener("scroll", () => {
        if (messages.scrollTop > 40 || loadingOlder || !hasMoreHistory || olderLoadTimer !== null) return;
        olderLoadTimer = setTimeout(() => {
            olderLoadTimer = null;
            if (messages.scrollTop <= 40) loadOlderHistory();
        }, OLDER_MESSAGES_THROTTLE_MS);
    });
    search.addEventListener("input", filterUsers);
    if (isConnected()) showConnection();
    loadUsers();

    return () => {
        disposed = true;
        clearTimeout(olderLoadTimer);
        if (chatView === handlers) chatView = null;
    };
}
