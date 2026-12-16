CREATE TABLE familygift_sync_state (
    wish_id INTEGER PRIMARY KEY
        REFERENCES familygift_wish_links(wish_id)
        ON DELETE CASCADE,

    snapshot TEXT NOT NULL,
    synced_at TEXT NOT NULL
);
