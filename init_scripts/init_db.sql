CREATE TABLE IF NOT EXISTS short_urls (
    short_url TEXT PRIMARY KEY,
    full_url TEXT UNIQUE NOT NULL
);