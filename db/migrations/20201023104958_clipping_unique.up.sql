-- ERROR:  index row size 4064 exceeds maximum 2712 for index "clipping_uq"
-- HINT:  Values larger than 1/3 of a buffer page cannot be indexed.
-- Consider a function index of an MD5 hash of the value, or use full text indexing.

-- CREATE UNIQUE INDEX clipping_uq on clippings(title, content, page_at, created_by);
CREATE UNIQUE INDEX clipping_data_iduq on clippings(data_id);

ALTER TABLE clippings ADD COLUMN visible boolean NOT NULL DEFAULT TRUE;