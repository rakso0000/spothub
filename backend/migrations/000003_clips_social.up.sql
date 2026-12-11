-- Клипы
CREATE TABLE IF NOT EXISTS clips (
    id SERIAL PRIMARY KEY,
    video_url TEXT NOT NULL,
    title TEXT,
    spot_id INTEGER REFERENCES spots(id) ON DELETE SET NULL,
    shot_date DATE,
    user_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
    status VARCHAR(20) DEFAULT 'pending',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Лайки
CREATE TABLE IF NOT EXISTS clip_likes (
    user_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
    clip_id INTEGER REFERENCES clips(id) ON DELETE CASCADE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, clip_id)
);

-- Комментарии
CREATE TABLE IF NOT EXISTS clip_comments (
    id SERIAL PRIMARY KEY,
    clip_id INTEGER REFERENCES clips(id) ON DELETE CASCADE,
    user_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
    text TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_likes_clip ON clip_likes(clip_id);
CREATE INDEX IF NOT EXISTS idx_comments_clip ON clip_comments(clip_id);
