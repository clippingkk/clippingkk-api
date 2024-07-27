package model

import (
	"context"
	"sort"
	"time"
)

type top10bookWithCount struct {
	BookID string `db:"book_id"`
	Count  int    `db:"c"`
}

func FetchTopBooks(ctx context.Context, limit int) ([]string, error) {
	top10bookIDs := make([]top10bookWithCount, 0)

	result := make([]string, 0)

	err := conn.
		WithContext(ctx).
		Model(&Clipping{}).
		Where("book_id != ?", "0").
		Order("c DESC").
		Limit(limit).
		Group("book_id").
		Select("book_id", "count(*) as c").
		Scan(&top10bookIDs).
		Error

	if err != nil {
		return result, err
	}

	for _, b := range top10bookIDs {
		result = append(result, b.BookID)
	}

	return result, nil
}

func FetchBookIDBy(userID, limit, offset int) (bookIDs []string, err error) {
	err = conn.
		Model(&Clipping{}).
		Distinct("book_id").
		Where("book_id NOT IN (?)", []string{"", "0"}).
		Where("created_by = ?", userID).
		Where("deleted_at IS NULL").
		Limit(limit).
		Offset(offset).
		Pluck("book_id", &bookIDs).
		Error
	return
}

type bookIDWithLastTime struct {
	BookID string    `gorm:"column:book_id"`
	LastAt time.Time `gorm:"column:created_at"`
}

func FetchBookIDWithLastTimeBy(
	userID int,
	start, end time.Time,
) (result []bookIDWithLastTime, err error) {
	stat := conn.
		Model(&Clipping{}).
		Where("deleted_at IS NULL").
		Where("book_id NOT IN (?)", []string{"", "0"}).
		Where("created_by = ?", userID)

	if !start.IsZero() && !end.IsZero() {
		stat = stat.Where("created_at BETWEEN ? AND ?", start, end)
	}

	err = stat.
		Select("distinct on (book_id) book_id, created_at").
		Order("book_id, created_at desc").
		Find(&result).
		Error
	sort.Slice(result, func(i, j int) bool {
		return result[i].LastAt.After(result[j].LastAt)
	})
	return
}

func FetchClippingsCountByBook(ctx context.Context, userID int, doubanBookID string, visible *bool) (int, error) {
	stat := conn.
		WithContext(ctx).
		Model(&Clipping{}).
		Where("deleted_at IS NULL").
		Where("created_by = ?", userID).
		Where("book_id = ?", doubanBookID)
	if visible != nil {
		stat = stat.Where("visible = ?", *visible)
	}

	var count int64
	err := stat.Count(&count).Error
	return int(count), err
}

func FetchClippingsByBook(ctx context.Context, userID int, doubanBookID string, limit, offset int, visible *bool) ([]Clipping, error) {
	result := make([]Clipping, 0)

	stat := conn.
		WithContext(ctx).
		Where("deleted_at IS NULL").
		Where("created_by = ?", userID).
		Where("book_id = ?", doubanBookID)

	if visible != nil {
		stat = stat.Where("visible = ?", *visible)
	}

	err := stat.
		Order("id DESC").
		Limit(limit).
		Offset(offset).
		Find(&result).
		Error
	return result, err
}
