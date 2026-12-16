CREATE TABLE familygift_deleted_links (
    user_id INTEGER NOT NULL
        REFERENCES users(id) ON DELETE CASCADE,

    familygift_user_id INTEGER NOT NULL,
    familygift_gift_id INTEGER NOT NULL,
    former_wish_id INTEGER NOT NULL,
    deleted_at TEXT NOT NULL,

    PRIMARY KEY (
        user_id,
        familygift_user_id,
        familygift_gift_id
    )
);

CREATE TRIGGER familygift_remember_deleted_link
AFTER DELETE ON familygift_wish_links
BEGIN
    INSERT OR IGNORE INTO familygift_deleted_links (
        user_id,
        familygift_user_id,
        familygift_gift_id,
        former_wish_id,
        deleted_at
    )
    SELECT
        OLD.user_id,
        OLD.familygift_user_id,
        OLD.familygift_gift_id,
        OLD.wish_id,
        strftime('%Y-%m-%dT%H:%M:%fZ','now')
    WHERE EXISTS (
        SELECT 1 FROM users
        WHERE id = OLD.user_id
    );
END;
