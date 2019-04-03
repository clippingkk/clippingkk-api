package db

// Schema is database create tables query
const Schema = `
	CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		email VARCHAR(255) UNIQUE NOT NULL,
		pwd VARCHAR(255) NOT NULL,
		avatar VARCHAR(255) NOT NULL DEFAULT '',
		checked BOOLEAN NOT NULL DEFAULT FALSE,
		created_at TIMESTAMP NOT NULL DEFAULT NOW(),
		updated_at TIMESTAMP NOT NULL DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS clippings (
		id SERIAL PRIMARY KEY,
		title VARCHAR(255) NOT NULL DEFAULT '',
		content TEXT NOT NULL DEFAULT '',
		book_id VARCHAR(255) NOT NULL DEFAULT '',
		page_at VARCHAR(255) NOT NULL DEFAULT '',
		data_id VARCHAR(255) NOT NULL DEFAULT '',
		seq INT NOT NULL DEFAULT 0,
		-- user_id
		created_by int NOT NULL DEFAULT 0,
		created_at TIMESTAMP NOT NULL DEFAULT NOW(),
		updated_at TIMESTAMP NOT NULL DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS comments (
		id SERIAL PRIMARY KEY,
		-- clip_id
		belongs_to INT NOT NULL DEFAULT 0,
		-- user_id
		created_by INT NOT NULL DEFAULT 0,
		content VARCHAR(255) NOT NULL DEFAULT '',
		enabled BOOLEAN NOT NULL DEFAULT TRUE,
		created_at TIMESTAMP NOT NULL DEFAULT NOW(),
		updated_at TIMESTAMP NOT NULL DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS collections (
		id SERIAL PRIMARY KEY,
		clip_id INT NOT NULL DEFAULT 0,
		user_id INT NOT NULL DEFAULT 0,
		created_at TIMESTAMP NOT NULL DEFAULT NOW(),
		updated_at TIMESTAMP NOT NULL DEFAULT NOW()
	);

	-- 2018-11-21	
	CREATE TABLE IF NOT EXISTS versions (
		id SERIAL PRIMARY KEY,
		platform VARCHAR(36) NOT NULL DEFAULT 'Android', -- Android, iOS, WindowsUWP, web
		version VARCHAR(36) NOT NULL DEFAULT '0.0.0',
		info TEXT NOT NULL DEFAULT '',
		url VARCHAR(255) NOT NULL DEFAULT 'https://kindle.annatarhe.com',
		created_at TIMESTAMP NOT NULL DEFAULT NOW(),
		updated_at TIMESTAMP NOT NULL DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS books (
		id SERIAL PRIMARY KEY,
		rating decimal(4, 2) NOT NULL DEFAULT 0.0,
		author VARCHAR(255) DEFAULT '',
		pubdate DATE NOT NULL DEFAULT NOW(),
		origin_title VARCHAR(255) NOT NULL DEFAULT '',
		image VARCHAR(255) NOT NULL DEFAULT '',
		douban_id VARCHAR(255) NOT NULL DEFAULT '',
		title VARCHAR(255) NOT NULL DEFAULT '',
		url VARCHAR(255) NOT NULL DEFAULT '',
		author_intro TEXT NOT NULL DEFAULT '',
		summary TEXT NOT NULL DEFAULT '',
		raw JSON
	);

	CREATE TABLE IF NOT EXISTS external_accounts (
		id SERIAL PRIMARY KEY,
		user_id INT NOT NULL DEFAULT 0,
		wechat_openid VARCHAR(32) NOT NULL DEFAULT '',
		wechat_unionid VARCHAR(32) NOT NULL DEFAULT '',
		github_access_token VARCHAR NOT NULL DEFAULT '',
		github_user JSON,
		wechat_user JSON
	)
`

// ----- 2019.03.16 新增 user 目录下的微信认证
// ALTER TABLE users ADD COLUMN wechat_openid VAQRCHAR(255) NOT NULL DEFAULT ''
