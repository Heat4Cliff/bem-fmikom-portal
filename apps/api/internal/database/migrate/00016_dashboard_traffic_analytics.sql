-- +goose Up
CREATE TABLE daily_page_views (
    view_date DATE NOT NULL,
    path_group VARCHAR(40) NOT NULL,
    views BIGINT UNSIGNED NOT NULL DEFAULT 0,
    PRIMARY KEY (view_date, path_group)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE daily_unique_visitors (
    view_date DATE NOT NULL,
    visitor_hash CHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
    PRIMARY KEY (view_date, visitor_hash)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- +goose Down
DROP TABLE daily_unique_visitors;
DROP TABLE daily_page_views;
