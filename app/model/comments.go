package model

// Comment is a sub content that belongs to a clip
type Comment struct {
	ID        int    `json:"id"`
	BelongsTo int    `json:"belongsTo"`
	CreatedBy int    `json:"createdBy"`
	Content   string `json:"content"`
}
