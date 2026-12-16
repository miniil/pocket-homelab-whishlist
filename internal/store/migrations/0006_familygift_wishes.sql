CREATE TABLE familygift_wish_links (
    user_id INTEGER NOT NULL
        REFERENCES users(id) ON DELETE CASCADE,

    familygift_user_id INTEGER NOT NULL,

    familygift_gift_id INTEGER NOT NULL,

    wish_id INTEGER NOT NULL UNIQUE
        REFERENCES wishes(id) ON DELETE CASCADE,

    created_at TEXT NOT NULL,

    PRIMARY KEY (
        user_id,
        familygift_user_id,
        familygift_gift_id
    )
);
