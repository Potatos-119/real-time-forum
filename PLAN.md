# Real-time forum plan

One HTML page, and JavaScript handles every page change. Users register and log in, write posts and comments, and send each other private messages that arrive live through WebSockets.

- Nasser: auth, posts, comments and the SPA shell
- Yousif: WebSockets and private messages

Tick a box (`- [☑️]`) when a task is done.

---

## Phase 0: setup

One person does this on `main` and pushes. The other runs `git pull` before starting their branch.

- [x] Add `.gitignore` with `*.db` and remove the committed `test.db` files from git
- [x] After the pull, each person creates their branch: `nasser/auth-posts` and `yousif/chat`
- [x] Switch SQLite driver from `modernc.org/sqlite` to `github.com/mattn/go-sqlite3` (`sql.Open("sqlite3", ...)`)
- [x] Install gcc on both PCs (needed by mattn)
- [x] Update Dockerfile: `CGO_ENABLED=1` + `apk add gcc musl-dev`
- [x] `users` table: `username`, `age`, `gender`, `firstName`, `lastName`, `email UNIQUE`
- [x] Add `messages` table: `id, senderId, receiverId, content, createdAt` + index on `(senderId, receiverId, id)`
- [x] Delete the old db file once (schema changed)
- [x] Raise session length from 15 min to 24h (`database/session.go` + cookie `MaxAge`)
- [ ] Both read the folder layout, API list and WebSocket messages below, and say if something should change

### Folder layout
```
main.go, database/, middleware/
api/        JSON handlers (Nasser: register.go, login.go, logout.go, me.go, posts.go, comments.go | Yousif: users.go, messages.go)
ws/         hub.go, client.go (Yousif)
static/index.html             (the only HTML file, Nasser)
static/style.css              (shared, each person owns their section)
static/js/app.js, router.js, api.js, auth.js, posts.js, profile.js
static/js/chat.js             (WebSocket connection and chat UI)
```
The old `templates/` and `pages/` have been removed. Legacy page URLs redirect into the SPA.

### API list
Everything returns JSON. The server checks the `session_token` cookie and answers `401` if you're not logged in.

| Owner | Method + path | Body / result |
|---|---|---|
| Nasser | `POST /api/register` | username, age, gender, firstName, lastName, email, password |
| Nasser | `POST /api/login` | `{identifier, password}` (identifier = username or email) |
| Nasser | `POST /api/logout` | clears the session + cookie |
| Nasser | `GET /api/me` | `{id, username}` or 401 |
| Nasser | `GET /api/categories`, `GET /api/posts`, `POST /api/posts` | feed / create with categoryIds |
| Nasser | `GET /api/posts/{id}` | post + its comments |
| Nasser | `POST /api/posts/{id}/comments` | `{content}` |
| Nasser | `POST /api/posts/{id}/reactions`, `POST /api/comments/{id}/reactions` | `{reaction: 1 or -1}` |
| Nasser | `DELETE /api/posts/{id}` | delete own post |
| Nasser | `GET /api/profile`, `POST /api/profile/username`, `POST /api/profile/password` | profile + account updates |
| Yousif | `GET /api/users` | `[{id, username, online, lastMessageAt, unread, seenId}]`, sorted |
| Yousif | `GET /api/messages?with={id}&before={msgId}` | 10 messages |
| Yousif | `POST /api/messages/read` | `{with}` marks that user's messages as read and sends them `{type:"read"}` |
| Yousif | `GET /ws` | WebSocket upgrade (cookie auth) |

### WebSocket messages
- client → server: `{type:"message", to, content}`
- server → client: `{type:"message", id, from, fromUsername, to, content, createdAt}`
- server → client: `{type:"presence", userId, online}`
- server → client: `{type:"read", by, lastReadId}` (the other user has seen your messages up to that id)

### Where our two parts meet
- `app.js` calls `startChat(user)` after login (or on page load when `/api/me` is valid) and `stopChat()` on logout, so the WebSocket stays open on every page; the chat UI mounts on `#/chat`
- `index.html` has the shared navigation and `<main id="view">`; chat markup is mounted into that view
- Logout calls `ws.DisconnectUser(id)` to close that user's sockets

---

## Nasser: auth, posts, comments, SPA shell

### Backend
- [x] `database/user.go`: update `CreateUser` and `CheckUser` for the new fields
- [x] `database/user.go`: add `GetUserByIdentifier(identifier)` (`WHERE username = ? OR email = ?`)
- [x] `middleware/auth.go`: add `RequireAuthAPI` that returns `401 {"error":...}` instead of redirecting
- [x] `api/register.go`: register (validate all fields, email regex, age is a number, bcrypt hash)
- [x] `api/login.go`: login with username or email
- [x] `api/logout.go`: logout
- [x] `api/me.go`: `GET /api/me`
- [x] `api/posts.go`: list posts, create post with categories, get one post (reuse `database/post.go`, `categories.go`)
- [x] `api/comments.go`: add comment (reuse `database/comment.go`)
- [x] Routes: serve `static/index.html` on `/` and mount `/api/...`

### Frontend
- [x] `static/index.html`: SPA shell with shared navigation, logout button and `#view`; chat UI mounts on its route
- [x] `router.js`: routes `#/login`, `#/register`, `#/`, `#/post/{id}`, `#/new`, `#/chat`, `#/profile`
- [x] `router.js`: guard: not logged in means only login/register
- [x] `api.js`: JSON fetch wrapper; expired sessions return to login
- [x] `auth.js`: register form with all fields + error messages
- [x] `auth.js`: login form + logout
- [x] `posts.js`: feed list
- [x] `posts.js`: create post with category checkboxes
- [x] `posts.js`: post page with comments, reactions, owner delete + comment form
- [x] `profile.js`: profile tabs, liked posts, username/password settings
- [x] `style.css`: SPA layout, forms, feed, post and chat views
- [x] Use `textContent` for user text (no `innerHTML` with user data)

The SPA handles auth, feed, post creation/detail/comments/reactions/deletion, profile and chat from `/`. Only `static/index.html` is served as an application page; legacy page URLs redirect into it.

---

## Yousif: WebSockets and private messages

### Backend
- [x] `go get github.com/gorilla/websocket`
- [x] `database/message.go`: `SaveMessage`
- [x] `database/message.go`: `GetMessages(userA, userB, beforeID, limit=10)`
- [x] `database/message.go`: `GetChatUsers(me)`, sorted by last message, then alphabetical by username
- [x] `ws/hub.go`: hub goroutine with `register` / `unregister` / `broadcast` channels
- [x] `ws/hub.go`: `map[userID]map[*Client]bool` (supports several tabs)
- [x] `ws/hub.go`: send `presence` when a user's first connection opens / last connection closes
- [x] `ws/hub.go`: `DisconnectUser(id)` for logout
- [x] `ws/client.go`: `readPump` / `writePump`, `send chan []byte`, ping/pong
- [x] `ws/client.go`: on `message`, validate → `SaveMessage` → send to receiver and sender
- [x] `/ws` handler: check the session cookie before upgrading
- [x] `api/users.go`: chat user list with `online` from the hub
- [x] `api/messages.go`: message history endpoint

### Frontend
- [x] `chat.js`: connect/reconnect WebSocket and handle message, presence and error events
- [x] `chat.js`: one socket for the whole app (`startChat` / `stopChat`); the chat page only attaches its UI to it
- [x] `chat.js`: people sidebar with online/offline dots and username search
- [x] `chat.js`: re-sort the sidebar when a new message arrives
- [x] `chat.js`: click a user → open chat window and load the last 10 messages
- [x] `chat.js`: send and receive messages over WebSocket
- [x] `chat.js`: scroll up → load 10 more with a throttle, a `loading` flag, and stop when fewer than 10 come back (keep the scroll position)
- [x] `chat.js`: each message shows the date and the sender's username
- [x] `chat.js`: notification / unread dot for messages from a closed chat (nav link + person row, read state saved in `message_reads`)
- [x] `chat.js`: only allow sending to online users by default (`ALLOW_OFFLINE_MESSAGING` developer toggle)
- [x] `style.css`: chat sidebar + chat window

---

## Milestones
- [x] 1. Phase 0 pushed to `main` and pulled by both
- [x] 2. Nasser: auth API + SPA shell + login/register | Yousif: messages table + hub + `/ws`
- [x] 3. Chat mounted and cleaned up with SPA route changes
- [x] 4. Nasser: posts/comments | Yousif: history pagination + throttle + sorting
- [x] 5. Remove old `templates/` and `pages/`, update README + Dockerfile
- [ ] 6. Full test pass (below)
- [x] 7. Optional: JS UI for likes and profile

---

## Testing before the audit
- [x] `go build ./... && go vet ./...` pass, `go run .` → `http://localhost:8080`
- [x] Register a user with all fields
- [x] Log in with the username, then with the email
- [x] Refresh the page and stay logged in
- [x] Log out from the feed, post and chat pages
- [x] Not logged in: only login/register reachable, `/api/posts` returns 401
- [x] Create a post with 2 categories; it shows in the feed
- [x] Comments appear only after clicking a post
- [x] Two browsers (normal + incognito): user B shows online for A, offline after closing the tab
- [x] Messages arrive instantly both ways without refreshing
- [x] Sidebar sorts by last message; users with no messages are alphabetical
- [x] 35 messages: scrolling up loads 10 → 20 → 30 → 35, no duplicate requests when scrolling fast (browser check: cursors 26, 16, 6)

To look inside the database, use the VS Code extension SQLite Viewer (by Florian Klampfer) or the desktop app DB Browser for SQLite.
