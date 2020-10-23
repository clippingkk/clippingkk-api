CREATE UNIQUE INDEX clipping_uq on clippings(title, content, page_at, created_by);

ALTER TABLE clippings ADD COLUMN visible boolean NOT NULL DEFAULT TRUE;