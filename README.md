# Real-time Forum

Forum website made with HTML, CSS and JavaScript for the frontend and plain Go for the backend. It does not use any frontend framework like React, Angular or Vue. The whole site is one HTML page, and JavaScript changes what you see without reloading.

## What you can do

- Register and log in with your username or your email
- Write posts with categories, comment on them, like and dislike
- See your own posts and the posts you liked in the profile page
- Send private messages to other users. The messages arrive live with WebSockets, you can see who is online, and you get an orange dot when there is a message you did not read yet

## How to run

You need Go 1.26 and gcc, because the sqlite package needs a C compiler.

```bash
go run .
```

Then open http://localhost:8080

The database file `test.db` is created the first time you run the project. If you want an empty database again, delete that file.

### Using Docker

Build the image and run the container:

```bash
docker build -t forum .
docker run -p 8080:8080 forum
```

Then open http://localhost:8080

## How to try the chat

You need two users logged in at the same time. Two tabs in the same browser share one login, so open a normal window for the first user and a private window for the second user. Send a message from one and it shows in the other without refreshing.

## Technologies and packages used

Tech stack:

- HTML
- CSS
- JavaScript
- Go version 1.26
- SQLite
- Gorilla WebSockets

Go packages:

- github.com/gofrs/uuid
- github.com/mattn/go-sqlite3
- github.com/gorilla/websocket
- golang.org/x/crypto

## Authors

- Nasser Alnooh
- Yousif Salman
