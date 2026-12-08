-- +goose Up
CREATE TABLE band_files (
    id SERIAL PRIMARY KEY,
    file_id TEXT NOT NULL UNIQUE,
    band_id TEXT NOT NULL REFERENCES bands(band_id) ON DELETE CASCADE,
    file_type TEXT NOT NULL CHECK (file_type IN ('stage_plot', 'input_list', 'epk_file', 'equipment_list')),
    file_url TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (band_id, file_type)
);

-- +goose Down
DROP TABLE band_files;
