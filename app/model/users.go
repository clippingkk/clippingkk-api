package model

import (
	"errors"

	"git.annatarhe.com/kindle-viewer/api/app/db"
	"github.com/revel/revel"
)

// User is a database related model
type User struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Email  string `json:"email"`
	Pwd    string `json:"-"`
	Avatar string `json:"avatar"`
}

// Fetch a record from database and set to this
func (u *User) Fetch(id int) error {
	var name, email, pwd, avatar string
	row := db.DB.QueryRow("SELECT name, email, pwd, avatar FROM users WHERE id = $1", id)
	if row == nil {
		revel.INFO.Println("no record")
		return nil
	}

	err := row.Scan(&name, &email, &pwd, &avatar)
	if err != nil {
		return err
	}

	u.ID = id
	u.Name = name
	u.Email = email
	u.Pwd = pwd
	u.Avatar = avatar

	return nil
}

// Auth will receive email and pwd to auth this user and set data to this object
func (u *User) Auth(email, pwd string) error {
	var id int
	var name, avatar string

	row := db.DB.QueryRow("SELECT id, name, avatar FROM users WHERE email = $1 AND pwd = $2", email, pwd)
	if row == nil {
		revel.INFO.Println("no record")
		return nil
	}

	err := row.Scan(&id, &name, &avatar)
	if err != nil {
		return err
	}

	u.ID = id
	u.Name = name
	u.Email = email
	u.Pwd = pwd
	u.Avatar = avatar

	return nil
}

// Create a user
func (u *User) Create() error {
	if u.Name == "" || u.Email == "" || u.Pwd == "" || u.Avatar == "" {
		return errors.New("column should not be empty")
	}

	result, err := db.DB.Exec("INSERT INTO users(name, email, pwd, avatar) VALUES($1, $2, $3, $4) RETURNING id")

	if err != nil {
		return err
	}

	id, _ := result.LastInsertId()

	if id != 0 {
		u.ID = int(id)
	}

	return nil
}

// Clippings will take clippings that created by this user
func (u User) Clippings(take, from int) ([]*Clipping, error) {

	rows, err := db.DB.Query("SELECT id, content, book_id, page_at FROM clippings WHERE created_by = $1 LIMIT $2 OFFSET $3", u.ID, take, from)
	if err != nil {
		return nil, err
	}

	var clippings []*Clipping

	for rows.Next() {
		var id int
		var content, bookID, pageAt string
		err := rows.Scan(&id, &content, &bookID, &pageAt)
		if err != nil {
			return clippings, err
		}

		clippings = append(clippings, &Clipping{
			ID:        id,
			Content:   content,
			BookID:    bookID,
			PageAt:    pageAt,
			CreatedBy: u.ID,
		})
	}

	return clippings, nil
}
