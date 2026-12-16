CREATE TABLE familygift_pending_exports (
    wish_id INTEGER PRIMARY KEY
        REFERENCES wishes(id) ON DELETE CASCADE,

    user_id INTEGER NOT NULL
        REFERENCES users(id) ON DELETE CASCADE,

    familygift_user_id INTEGER NOT NULL,

    created_at TEXT NOT NULL
);
