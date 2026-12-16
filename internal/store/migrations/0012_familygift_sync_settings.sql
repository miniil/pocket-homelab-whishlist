CREATE TABLE familygift_sync_settings (
    user_id INTEGER NOT NULL
        REFERENCES users(id) ON DELETE CASCADE,

    familygift_user_id INTEGER NOT NULL,

    list_id INTEGER NOT NULL
        REFERENCES lists(id) ON DELETE CASCADE,

    auto_export INTEGER NOT NULL DEFAULT 0,
    auto_import INTEGER NOT NULL DEFAULT 0,
    auto_update INTEGER NOT NULL DEFAULT 0,
    auto_delete INTEGER NOT NULL DEFAULT 0,

    interval_seconds INTEGER NOT NULL DEFAULT 15
        CHECK (interval_seconds IN (15, 30, 60, 120, 300)),

    updated_at TEXT NOT NULL,

    PRIMARY KEY (user_id, familygift_user_id, list_id)
);
