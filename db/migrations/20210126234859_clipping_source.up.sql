
-- 1: kindle
-- 2: 微信读书
ALTER TABLE clippings ADD COLUMN source SMALLINT DEFAULT 1;
