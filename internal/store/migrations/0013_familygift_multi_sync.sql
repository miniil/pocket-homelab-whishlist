ALTER TABLE familygift_sync_settings
ADD COLUMN after_id INTEGER NOT NULL DEFAULT 0;

UPDATE familygift_sync_settings
SET after_id = COALESCE((
    SELECT MAX(w.id)
    FROM wishes w
    WHERE w.list_id = familygift_sync_settings.list_id
      AND w.user_id = familygift_sync_settings.user_id
), 0);
