package model

import (
	"errors"

	"github.com/revel/revel"

	"git.annatarhe.com/kindle-viewer/api/app/db"
	"git.annatarhe.com/kindle-viewer/api/app/utils"
)

// Clipping is a book clipping item
type Clipping struct {
	ID      int64  `json:"id"`
	Title   string `json:"title"`
	Content string `json:"content"`
	BookID  string `json:"bookId"`
	PageAt  string `json:"pageAt"`
	// user id
	CreatedBy int64 `json:"createdBy"`
}

type existClipping struct {
	ID int64 `json:"id"`
}

// Create a clipping
func (c *Clipping) Create(userID int64) error {
	if c.Content == "" || c.BookID == "" || c.PageAt == "" || c.CreatedBy == 0 {
		return errors.New("column should not be empty")
	}

	dataID := utils.Sha256Encode(c.Content + c.PageAt)

	var exist existClipping

	db.DB.Get(&exist, "SELECT id FROM clippings WHERE data_id=$1 AND created_by=$2", dataID, userID)

	if exist.ID != 0 {
		revel.INFO.Println("already exist", dataID, exist.ID)
		return nil
	}

	_, err := db.DB.Exec(
		"INSERT INTO clippings(title, content, book_id, page_at, created_by, data_id) VALUES($1, $2, $3, $4, $5, $6) RETURNING id",
		c.Title, c.Content, c.BookID, c.PageAt, c.CreatedBy, dataID,
	)
	if err != nil {
		return err
	}
	return nil
}

// Comments will return a set of comment that belongs to this clipping
func (c *Clipping) Comments(take, from int) ([]*Comment, error) {

	query := `
		SELECT comments.id, comments.created_by, comments.content, users.id, users.name, users.avatar
		FROM comments, users
		WHERE comments.belongs_to = $1 AND users.id = comments.created_by AND comments.enabled = TRUE
		LIMIT $2 OFFSET $3
	`

	rows, err := db.DB.Query(query, c.ID, take, from)
	if err != nil {
		return nil, err
	}

	var comments []*Comment

	for rows.Next() {
		var commentID, userID, commentCreatedBy int64
		var commentContent, userName, userAvatar string
		err := rows.Scan(&commentID, &commentCreatedBy, &commentContent, &userID, &userName, &userAvatar)
		if err != nil {
			return comments, err
		}
		user := User{
			ID:     userID,
			Name:   userName,
			Avatar: userAvatar,
		}

		comments = append(comments, &Comment{
			ID:        commentID,
			CreatedBy: commentCreatedBy,
			Content:   commentContent,
			Author:    user,
		})
	}

	return comments, nil
}
