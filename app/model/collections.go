package model

// Collection is a N-N mapping that map clipping to users collection
type Collection struct {
	ID     int64 `json:"id"`
	ClipID int64 `json:"clipId"`
	UserID int64 `json:"userId"`
}
