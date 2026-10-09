CREATE TABLE IF NOT EXISTS users (
        UUID TEXT NOT NULL PRIMARY KEY,
        username TEXT UNIQUE,
        age INTEGER,
        gender TEXT,
        firstName TEXT,
        lastName TEXT,
        email TEXT UNIQUE,
        password TEXT
    );


CREATE TABLE IF NOT EXISTS sessions (
        id  NOT NULL PRIMARY KEY,
        UUID TEXT REFERENCES users(UUID),
        expiresAt DATETIME NOT NULL
    );

CREATE TABLE IF NOT EXISTS messages (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    senderId TEXT NOT NULL REFERENCES users(UUID),
    receiverId TEXT NOT NULL REFERENCES users(UUID),
    content TEXT NOT NULL,
    createdAt DATETIME NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_messages_sender_receiver_id
    ON messages (senderId, receiverId, id);

-- lastReadId = id of the last message from otherId that userId has seen
CREATE TABLE IF NOT EXISTS message_reads (
    userId TEXT NOT NULL REFERENCES users(UUID),
    otherId TEXT NOT NULL REFERENCES users(UUID),
    lastReadId INTEGER NOT NULL,
    PRIMARY KEY (userId, otherId)
);

CREATE TABLE IF NOT EXISTS posts (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    UUID TEXT NOT NULL REFERENCES users(UUID),
    title TEXT NOT NULL,
    content TEXT NOT NULL,
    createdAt DATETIME NOT NULL
);

CREATE TABLE IF NOT EXISTS comments (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    postId INTEGER NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
    UUID TEXT NOT NULL REFERENCES users(UUID),
    content TEXT NOT NULL,
    createdAt DATETIME NOT NULL
);

CREATE TABLE IF NOT EXISTS categories (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE
);

INSERT OR IGNORE INTO categories (name) VALUES 
    ('General'),
    ('Technology'),
    ('Sport'),
    ('News'),
    ('Gaming'),
    ('Other');

CREATE TABLE IF NOT EXISTS post_categories (
    postId INTEGER NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
    categoryId INTEGER NOT NULL REFERENCES categories(id) ON DELETE CASCADE,
    PRIMARY KEY (postId, categoryId)
);

CREATE TABLE IF NOT EXISTS post_reactions (
    postId INTEGER NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
    UUID TEXT NOT NULL REFERENCES users(UUID),
    reaction INTEGER NOT NULL CHECK (reaction IN (-1, 1)),
    createdAt DATETIME NOT NULL,
    PRIMARY KEY (postId, UUID)
);

CREATE TABLE IF NOT EXISTS comment_reactions (
    commentId INTEGER NOT NULL REFERENCES comments(id) ON DELETE CASCADE,
    UUID TEXT NOT NULL REFERENCES users(UUID),
    reaction INTEGER NOT NULL CHECK (reaction IN (-1, 1)),
    createdAt DATETIME NOT NULL,
    PRIMARY KEY (commentId, UUID)
);
