# Real-time forum plan

One HTML page, and JavaScript handles every page change. Users register and log in, write posts and comments, and send each other private messages that arrive live through WebSockets.

- Nasser: auth, posts, comments and the SPA shell
- Yousif: WebSockets and private messages

Tick a box (`- [☑️]`) when a task is done.

---

## Phase 0: setup

One person does this on `main` and pushes. The other runs `git pull` before starting their branch.

- [ ] Add `.gitignore` with `*.db` and remove the committed `test.db` files from git
- [ ] After the pull, each person creates their branch: `nasser/auth-posts` and `yousif/chat`
- [ ] Switch SQLite driver from `modernc.org/sqlite` to `github.com/mattn/go-sqlite3` (`sql.Open("sqlite3", ...)`)
- [ ] Install gcc on both PCs (needed by mattn)
- [ ] Update Dockerfile: `CGO_ENABLED=1` + `apk add gcc musl-dev`
- [ ] `users` table: `nickname` (replaces `username`), `age`, `gender`, `firstName`, `lastName`, `email UNIQUE`
- [ ] Add `messages` table: `id, senderId, receiverId, content, createdAt` + index on `(senderId, receiverId, id)`
- [ ] Delete the old db file once (schema changed)
- [ ] Raise session length from 15 min to 24h (`database/session.go` + cookie `MaxAge`)
- [ ] Both read the folder layout, API list and WebSocket messages below, and say if something should change

### Folder layout
```
main.go, database/, middleware/
api/        JSON handlers (Nasser: auth.go, posts.go, comments.go | Yousif: users.go, messages.go)
ws/         hub.go, client.go (Yousif)
static/index.html             (the only HTML file, Nasser)
static/css/style.css          (shared, each person owns their section)
static/js/app.js, router.js, api.js, auth.js, posts.js   (Nasser)
static/js/ws.js, chat.js                                 (Yousif)
```
We delete the old `templates/` and `pages/` at the end, after the new code replaces them.

### API list
Everything returns JSON. The server checks the `session_token` cookie and answers `401` if you're not logged in.

| Owner | Method + path | Body / result |
|---|---|---|
| Nasser | `POST /api/register` | nickname, age, gender, firstName, lastName, email, password |
| Nasser | `POST /api/login` | `{identifier, password}` (identifier = nickname or email) |
| Nasser | `POST /api/logout` | clears the session + cookie |
| Nasser | `GET /api/me` | `{id, nickname}` or 401 |
| Nasser | `GET /api/categories`, `GET /api/posts`, `POST /api/posts` | feed / create with categoryIds |
| Nasser | `GET /api/posts/{id}` | post + its comments |
| Nasser | `POST /api/posts/{id}/comments` | `{content}` |
| Yousif | `GET /api/users` | `[{id, nickname, online, lastMessageAt}]`, sorted |
| Yousif | `GET /api/messages?with={id}&before={msgId}` | 10 messages |
| Yousif | `GET /ws` | WebSocket upgrade (cookie auth) |

### WebSocket messages
- client → server: `{type:"message", to, content}`
- server → client: `{type:"message", id, from, fromNickname, to, content, createdAt}`
- server → client: `{type:"presence", userId, online}`

### Where our two parts meet
- `auth.js` calls `window.startChat()` after login (or on page load when `/api/me` is valid) and `window.stopChat()` on logout
- `index.html` has `<main id="view">` (Nasser) and `<aside id="chat-sidebar">` + `<section id="chat-window">` (Yousif)
- Logout calls `ws.DisconnectUser(id)` to close that user's sockets

---

## Nasser: auth, posts, comments, SPA shell

### Backend
- [ ] `database/user.go`: update `CreateUser` and `CheckUser` for the new fields
- [ ] `database/user.go`: add `GetUserByIdentifier(identifier)` (`WHERE nickname = ? OR email = ?`)
- [ ] `middleware/auth.go`: add `RequireAuthAPI` that returns `401 {"error":...}` instead of redirecting
- [ ] `api/auth.go`: register (validate all fields, email regex, age is a number, bcrypt hash)
- [ ] `api/auth.go`: login with nickname or email
- [ ] `api/auth.go`: logout
- [ ] `api/auth.go`: `GET /api/me`
- [ ] `api/posts.go`: list posts, create post with categories, get one post (reuse `database/post.go`, `categories.go`)
- [ ] `api/comments.go`: add comment (reuse `database/comment.go`)
- [ ] Routes: serve `static/index.html` on `/` and mount `/api/...`

### Frontend
- [ ] `static/index.html`: nav with logout button (visible on every page), `#view`, chat placeholders
- [ ] `router.js`: routes `#/login`, `#/register`, `#/`, `#/post/{id}`, `#/new`
- [ ] `router.js`: guard: not logged in means only login/register
- [ ] `api.js`: `fetch` wrapper (JSON, 401 → go to login)
- [ ] `auth.js`: register form with all fields + error messages
- [ ] `auth.js`: login form + logout
- [ ] `posts.js`: feed list
- [ ] `posts.js`: create post with category checkboxes
- [ ] `posts.js`: post page with comments (comments only shown after clicking a post) + comment form
- [ ] `style.css`: base layout (header, main, right chat column), forms, feed, post
- [ ] Use `textContent` for user text (no `innerHTML` with user data)

---

## Yousif: WebSockets and private messages

### Backend
- [ ] `go get github.com/gorilla/websocket`
- [ ] `database/message.go`: `SaveMessage`
- [ ] `database/message.go`: `GetMessages(userA, userB, beforeID, limit=10)`
- [ ] `database/message.go`: `GetChatUsers(me)`, sorted by last message, then alphabetical by nickname
- [ ] `ws/hub.go`: hub goroutine with `register` / `unregister` / `broadcast` channels
- [ ] `ws/hub.go`: `map[userID]map[*Client]bool` (supports several tabs)
- [ ] `ws/hub.go`: send `presence` when a user's first connection opens / last connection closes
- [ ] `ws/hub.go`: `DisconnectUser(id)` for logout
- [ ] `ws/client.go`: `readPump` / `writePump`, `send chan []byte`, ping/pong
- [ ] `ws/client.go`: on `message`, validate → `SaveMessage` → send to receiver and sender
- [ ] `/ws` handler: check the session cookie before upgrading
- [ ] `api/users.go`: chat user list with `online` from the hub
- [ ] `api/messages.go`: message history endpoint

### Frontend
- [ ] `ws.js`: connect, reconnect on close, handle messages by `type`
- [ ] `chat.js`: `startChat()` / `stopChat()`
- [ ] `chat.js`: sidebar always visible, online/offline dots
- [ ] `chat.js`: re-sort the sidebar when a new message arrives
- [ ] `chat.js`: click a user → open chat window and load the last 10 messages
- [ ] `chat.js`: scroll up → load 10 more with a throttle, a `loading` flag, and stop when fewer than 10 come back (keep the scroll position)
- [ ] `chat.js`: each message shows the date and the sender's nickname
- [ ] `chat.js`: notification / unread badge for messages from a closed chat
- [ ] `chat.js`: only allow sending to online users
- [ ] `style.css`: chat sidebar + chat window

---

## Milestones
- [ ] 1. Phase 0 pushed to `main` and pulled by both
- [ ] 2. Nasser: auth API + SPA shell + login/register | Yousif: messages table + hub + `/ws`
- [ ] 3. Chat hooked into the SPA shell (`startChat` / `stopChat`)
- [ ] 4. Nasser: posts/comments | Yousif: history pagination + throttle + sorting
- [ ] 5. Remove old `templates/` and `pages/`, update README + Dockerfile
- [ ] 6. Full test pass (below)
- [ ] 7. Optional: JS UI for likes and profile (backend already exists)

---

## Testing before the audit
- [ ] `go build ./... && go vet ./...` pass, `go run .` → `http://localhost:8080`
- [ ] Register a user with all fields
- [ ] Log in with the nickname, then with the email
- [ ] Refresh the page and stay logged in
- [ ] Log out from the feed, post and chat pages
- [ ] Not logged in: only login/register reachable, `/api/posts` returns 401
- [ ] Create a post with 2 categories; it shows in the feed
- [ ] Comments appear only after clicking a post
- [ ] Two browsers (normal + incognito): user B shows online for A, offline after closing the tab
- [ ] Messages arrive instantly both ways without refreshing
- [ ] Sidebar sorts by last message; users with no messages are alphabetical
- [ ] 35 messages: scrolling up loads 10 → 20 → 30 → 35, no duplicate requests when scrolling fast (Network tab)

To look inside the database, use the VS Code extension SQLite Viewer (by Florian Klampfer) or the desktop app DB Browser for SQLite.
