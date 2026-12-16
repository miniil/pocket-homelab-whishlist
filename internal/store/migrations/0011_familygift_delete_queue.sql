CREATE TABLE familygift_delete_queue (
    user_id INTEGER NOT NULL
        REFERENCES users(id) ON DELETE CASCADE,

    familygift_user_id INTEGER NOT NULL,
    familygift_gift_id INTEGER NOT NULL,
    list_id INTEGER NOT NULL,
    snapshot TEXT NOT NULL,
    created_at TEXT NOT NULL,

    PRIMARY KEY (
        user_id,
        familygift_user_id,
        familygift_gift_id
    )
);
