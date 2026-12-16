CREATE TABLE familygift_list_links (
    user_id INTEGER NOT NULL
        REFERENCES familygift_accounts(user_id)
        ON DELETE CASCADE,

    familygift_user_id INTEGER NOT NULL,

    familygift_house_id INTEGER NOT NULL,

    list_id INTEGER NOT NULL
        REFERENCES lists(id) ON DELETE CASCADE,

    created_at TEXT NOT NULL,

    PRIMARY KEY (
        user_id,
        familygift_user_id,
        familygift_house_id
    )
);

CREATE INDEX familygift_list_links_list
    ON familygift_list_links(user_id, list_id);
