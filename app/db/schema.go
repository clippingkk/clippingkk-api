package db

// Schema is database create tables query
const Schema = `
	CREATE TABLE IF NOT EXIST users (
		id SERIAL PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		email VARCHAR(255) UNIQUE NOT NULL,
		pwd VARCHAR(255) NOT NULL,
		avatar VARCHAR(255) NOT NULL DEFAULT '',
		created_at DATE NOT NULL DEFAULT NOW(),
		updated_at DATE NOT NULL DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXIST clippings (
		id SERIAL PRIMARY KEY,
		content VARCHAR(255) NOT NULL DEFAULT '',
		book_id VARCHAR(255) NOT NULL DEFAULT '',
		page_at VARCHAR(255) NOT NULL DEFAULT '',
		# user_id
		created_by int NOT NULL DEFAULT 0,
		created_at DATE NOT NULL DEFAULT NOW(),
		updated_at DATE NOT NULL DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXIST comments (
		id SERIAL PRIMARY KEY,
		# clip_id
		belongs_to INT NOT NULL DEFAULT 0,
		# user_id
		created_by INT NOT NULL DEFAULT 0,
		content VARCHAR(255) NOT NULL DEFAULT '',
		enabled BOOLEAN NOT NULL DEFAULT TRUE,
		created_at DATE NOT NULL DEFAULT NOW(),
		updated_at DATE NOT NULL DEFAULT NOW()
	);

	 CREATE TABLE IF NOT EXIST collections (
		id SERIAL PRIMARY KEY,
		clip_id INT NOT NULL DEFAULT 0,
		user_id INT NOT NULL DEFAULT 0,
		created_at DATE NOT NULL DEFAULT NOW(),
		updated_at DATE NOT NULL DEFAULT NOW()
	 );

`
