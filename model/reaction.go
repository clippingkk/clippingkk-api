package model

import (
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Reaction is a reaction for clipping, book, profile
type Reaction struct {
	ID      int
	Symbol  string
	Creator int

	// 0: clipping
	// 1: book
	// 2: user
	Target    int
	TargetID  int        `gorm:"column:target_id"`
	CreatedAt time.Time  `gorm:"column:created_at"`
	UpdatedAt time.Time  `gorm:"column:updated_at"`
	DeletedAt *time.Time `gorm:"column:deleted_at"`
}

const (
	ReactionTargetClipping = iota
	ReactionTargetBook
	ReactionTargetUser
)

func (r *Reaction) Create() error {
	// 首先查询有没有这条记录，没有的话塞入，有的话更新
	return conn.Transaction(func(tx *gorm.DB) error {
		temp := new(Reaction)
		err := tx.Where("target = ?", r.Target).
			Where("target_id = ?", r.TargetID).
			Where("symbol = ?", r.Symbol).
			Where("creator = ?", r.Creator).
			Where("deleted_at IS NOT NULL").
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Find(temp).
			Error

			// 找到了这条记录，去掉删除时间
		if temp.ID != 0 {
			return tx.Model(temp).Where("id = ?", temp.ID).Update("deleted_at", nil).Error
		}

		// 没有记录则创建
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		return tx.Create(r).Error
	})
}

func (r *Reaction) FetchReactions(cid int, target int) ([]Reaction, error) {
	result := make([]Reaction, 0)
	err := conn.
		Where("target = ?", target).
		Where("target_id = ?", cid).
		Where("deleted_at IS NULL").
		Order("id DESC").
		Limit(200).
		Find(&result).
		Error

	return result, err
}

func (r *Reaction) Dismiss(id, uid int) error {
	return conn.
		Model(r).
		Where("id = ?", id).
		Where("creator = ?", uid).
		Update("deleted_at", time.Now()).
		Error
}
