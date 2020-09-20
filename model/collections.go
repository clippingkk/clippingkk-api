package model

// Collection is a N-N mapping that map clipping to users collection
type Collection struct {
	ID     int `json:"id"`
	ClipID int `json:"clipId"`
	UserID int `json:"userId"`
}
