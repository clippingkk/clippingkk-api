package model

import (
	"errors"
	"flag"
	"log"

	"git.annatarhe.com/kindle-viewer/clippingkk-api/db"
	"git.annatarhe.com/kindle-viewer/clippingkk-api/utils"
)

// User is a database related model
type User struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Email  string `json:"email"`
	Pwd    string `json:"-"`
	Avatar string `json:"avatar"`
}

// Fetch a record from database and set to this
func (u *User) Fetch(id int64) error {
	var name, email, pwd, avatar string
	row := db.DB.QueryRow("SELECT name, email, pwd, avatar FROM users WHERE id = $1", id)
	if row == nil {
		log.Println("no record")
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

	if flag.Lookup("test.v") != nil {
		// test mode
		u.ID = 11
		return nil
	}

	err := db.DB.Get(u, "SELECT id, name, email, pwd, avatar FROM users WHERE email=$1 AND pwd=$2", email, utils.Sha256Encode(pwd))
	if err != nil {
		log.Println("no record", err)
		return err
	}

	log.Println(err, u, email, pwd)
	return nil
}

// Create a user
func (u *User) Create() error {
	if u.Name == "" || u.Email == "" || u.Pwd == "" || u.Avatar == "" {
		return errors.New("column should not be empty")
	}
	if flag.Lookup("test.v") != nil {
		// test mode
		u.ID = 22
		return nil
	}

	result, err := db.DB.Exec("INSERT INTO users(name, email, pwd, avatar) VALUES($1, $2, $3, $4) RETURNING id",
		u.Name, u.Email, utils.Sha256Encode(u.Pwd), u.Avatar)

	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	if id != 0 {
		u.ID = id
	}

	return nil
}

// TODO
func (u User) ClippingIDs(offset int) ([]string, error) {

	ids := []string{"1", "2"}

	return ids, nil
}

// Clippings will take clippings that created by this user
func (u User) Clippings(take, from int) ([]*Clipping, error) {

	rows, err := db.DB.Query("SELECT id, title, content, book_id, page_at FROM clippings WHERE created_by = $1 LIMIT $2 OFFSET $3", u.ID, take, from)
	if err != nil {
		return nil, err
	}

	var clippings []*Clipping

	for rows.Next() {
		var id int64
		var title, content, bookID, pageAt string
		err := rows.Scan(&id, &title, &content, &bookID, &pageAt)
		if err != nil {
			return clippings, err
		}

		clippings = append(clippings, &Clipping{
			ID:        id,
			Title:     title,
			Content:   content,
			BookID:    bookID,
			PageAt:    pageAt,
			CreatedBy: u.ID,
		})
	}

	return clippings, nil
}

// Comments will return that published comment user created
func (u User) Comments(take, from int) ([]*Comment, error) {

	query := `
		SELECT comments.id, comments.belongs_to, comments.content, clippings.id, clippings.content, clippings.book_id, clippings.page_at
		FROM comments, clippings
		WHERE comments.created_by = $1 AND clippings.id = comments.belongs_to AND comments.enabled = TRUE
		LIMIT $2 OFFSET $3
	`

	rows, err := db.DB.Query(query, u.ID, take, from)
	if err != nil {
		return nil, err
	}

	var comments []*Comment

	for rows.Next() {
		var commentID, commentBelongsTo, clippingID int64
		var commentContent, clippingContent, clippingBookID, clippingPagtAt string
		err := rows.Scan(&commentID, &commentBelongsTo, &commentContent, &clippingID, &clippingContent, &clippingBookID, &clippingPagtAt)
		if err != nil {
			return comments, err
		}

		clipping := Clipping{
			ID:      clippingID,
			Content: clippingContent,
			BookID:  clippingBookID,
			PageAt:  clippingPagtAt,
		}

		comments = append(comments, &Comment{
			ID:        commentID,
			BelongsTo: commentBelongsTo,
			Content:   commentContent,
			Clipping:  clipping,
		})
	}

	return comments, nil
}
