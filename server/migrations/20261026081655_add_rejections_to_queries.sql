-- +goose Up
-- Every rejection with its suggestion; rejection_code and rejection_field keep the first one for filtering.
ALTER TABLE queries ADD COLUMN rejections jsonb NOT NULL DEFAULT '[]';

-- +goose Down
ALTER TABLE queries DROP COLUMN rejections;
