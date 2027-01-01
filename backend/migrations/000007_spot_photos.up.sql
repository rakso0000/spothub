CREATE TABLE IF NOT EXISTS spot_photos (
    id BIGSERIAL PRIMARY KEY,
    spot_id BIGINT NOT NULL REFERENCES spots(id) ON DELETE CASCADE,
    author_id BIGINT REFERENCES users(id) ON DELETE SET NULL,
    url TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS spot_photos_spot_idx ON spot_photos(spot_id);
CREATE INDEX IF NOT EXISTS spot_photos_status_idx ON spot_photos(status);
