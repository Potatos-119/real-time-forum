# Real-time forum

A forum where users register, write posts and comments, and send each other private messages that arrive live. It is a single-page application: the server sends one HTML page, and JavaScript switches between the views without reloading.

## Features

- Register with username, age, gender, first name, last name, email and password
- Log in with either the username or the email; sessions last 24 hours
- Create posts with categories, and browse them in a feed with search, category filter and sorting
- Comment on posts, and like or dislike posts and comments
- Delete your own posts
- Profile page with your posts, the posts you liked, and username and password settings
- Private chat over WebSockets, with online and offline status and message history

## Built with

- **Backend:** Go, using the standard `net/http` package
- **Database:** SQLite, through `github.com/mattn/go-sqlite3`
- **WebSockets:** `github.com/gorilla/websocket`
- **Passwords:** bcrypt, from `golang.org/x/crypto`
- **Frontend:** plain HTML, CSS and JavaScript, with no frameworks

## Run locally

You need Go 1.26 or newer and a C compiler (`gcc` or `clang`), which the SQLite driver uses.

```bash
go run .
```

Then open `http://localhost:8080`.

The first run downloads the dependencies and creates the database file `test.db` in the project folder. Delete that file to start again with an empty database.

## Run with Docker

```bash
docker build -t forum .
docker run -p 8080:8080 forum
```

Then open `http://localhost:8080`.

## Trying the chat

The chat needs two users logged in at the same time. Tabs in one browser share the same login, so use a normal window for the first user and a private (incognito) window for the second. Open the Chat page in both: each user sees the other as online, and messages appear without refreshing.

## Project layout

```
main.go             starts the database, the chat hub and the server
routes/             all URL routes
middleware/         login check for protected routes
api/                JSON handlers: register, login, posts, comments, reactions, profile, users, messages
ws/                 WebSocket hub and clients for the chat
database/           SQL schema and queries
static/index.html   the only HTML page
static/js/          the single-page app: router, views and chat
static/style.css    styles
```

The JavaScript calls the JSON API under `/api/...` for everything except live messages and online status, which arrive over the WebSocket at `/ws`.

## Authors

- Nasser Alnooh
- Yousif Salman
