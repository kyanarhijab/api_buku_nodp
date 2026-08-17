CREATE TABLE IF NOT EXISTS users (
    id          SERIAL PRIMARY KEY,
    username    VARCHAR(100) UNIQUE NOT NULL,
    password    VARCHAR(255) NOT NULL,
    created_at  TIMESTAMP NOT NULL DEFAULT NOW(),
    created_by  VARCHAR(100),
    modified_at TIMESTAMP,
    modified_by VARCHAR(100)
);

CREATE TABLE IF NOT EXISTS categories (
    id          SERIAL PRIMARY KEY,
    name        VARCHAR(100) NOT NULL,
    created_at  TIMESTAMP NOT NULL DEFAULT NOW(),
    created_by  VARCHAR(100),
    modified_at TIMESTAMP,
    modified_by VARCHAR(100)
);

CREATE TABLE IF NOT EXISTS books (
    id            SERIAL PRIMARY KEY,
    title         VARCHAR(255) NOT NULL,
    category_id   INT NOT NULL REFERENCES categories(id),
    description   TEXT,
    image_url     VARCHAR(255),
    release_year  INT,
    price         NUMERIC(12,2),
    total_page    INT,
    thickness     VARCHAR(10),
    created_at    TIMESTAMP NOT NULL DEFAULT NOW(),
    created_by    VARCHAR(100),
    modified_at   TIMESTAMP,
    modified_by   VARCHAR(100),
    CONSTRAINT chk_release_year CHECK (release_year IS NULL OR (release_year >= 1980 AND release_year <= 2024))
);