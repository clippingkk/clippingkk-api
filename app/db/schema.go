package db

// Schema is database create tables query
const Schema = `
	CREATE TABLE IF NOT EXIST users (
		id SERIAL PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		email VARCHAR(255) UNIQUE NOT NULL,
		pwd VARCHAR(255) NOT NULL
	);

	

`
