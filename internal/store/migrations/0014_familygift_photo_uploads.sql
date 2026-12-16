CREATE TABLE familygift_photo_uploads (
    wish_id INTEGER NOT NULL
        REFERENCES wishes(id) ON DELETE CASCADE,
    photo_path TEXT NOT NULL,
    attempted_at TEXT NOT NULL,
    PRIMARY KEY (wish_id, photo_path)
);
