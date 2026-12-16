CREATE TABLE familygift_accounts (
    user_id INTEGER PRIMARY KEY
        REFERENCES users(id) ON DELETE CASCADE,
    familygift_user_id INTEGER NOT NULL UNIQUE,
    username TEXT NOT NULL DEFAULT '',
    access_token_encrypted BLOB NOT NULL,
    refresh_token_encrypted BLOB NOT NULL,
    token_expires_at TEXT NOT NULL,
    refresh_expires_at TEXT NOT NULL,
    product_lookup_enabled INTEGER NOT NULL DEFAULT 0,
    last_refresh_at TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL DEFAULT (
        strftime('%Y-%m-%dT%H:%M:%fZ','now')
    ),
    updated_at TEXT NOT NULL DEFAULT (
        strftime('%Y-%m-%dT%H:%M:%fZ','now')
    )
);
