package model

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/ent"
	"github.com/clippingkk/clippingkk-api/utils"
	"gorm.io/datatypes"
	"gorm.io/gorm/clause"
)

// Clipping is a book clipping item
type Clipping struct {
	ID      int    `json:"id" db:"id"`
	Title   string `json:"title" db:"title"`
	Content string `json:"content" db:"content"`
	BookID  string `json:"bookId" gorm:"column:book_id"`
	PageAt  string `json:"pageAt" gorm:"column:page_at"`
	DataID  string `json:"dataId" gorm:"column:data_id"`
	Visible bool   `json:"visible" gorm:"column:visible"`
	// user id
	CreatedBy int                      `json:"createdBy" gorm:"column:created_by"`
	CreatedAt time.Time                `json:"createdAt" gorm:"column:created_at"`
	UpdatedAt time.Time                `json:"updatedAt" gorm:"column:updated_at"`
	Sequence  int                      `json:"seq" gorm:"column:seq" db:"seq"`
	Source    int                      `json:"source" gorm:"column:source" db:"source"`
	DeletedAt *time.Time               `json:"deletedAt" gorm:"column:deleted_at" db:"deleted_at"`
	Nouns     datatypes.JSONSlice[int] `json:"nouns" gorm:"type:jsonb;default'[]';column:nouns" db:"nouns"`
}

func (Clipping) TableName() string {
	return "clippings"
}

type ClippingID = int

type ClippingService interface {
	Create(ctx context.Context, clippings ...*Clipping) error
	HasCount(ctx context.Context, uid int) (int, error)
	Load(ctx context.Context, c *Clipping) error
	// 根据书名，获取对应的 clippings
	ClippingsByBook(ctx context.Context, doubanID string, uid int, take, from int) ([]*Clipping, error)
	AssocClippingsWithBook(ctx context.Context, doubanID string, clippingTitle string, uid int) error
	HomelessBooks(ctx context.Context, limit, offset int) ([]string, error)
}

type clippingService struct {
	lockKey string
}

func NewClippingService() ClippingService {
	return &clippingService{
		lockKey: "lock.createClippings",
	}
}

type existClipping struct {
	ID int `json:"id"`
}

func (s *clippingService) HasCount(ctx context.Context, uid int) (int, error) {
	var count int

	if err := db.DB.Get(&count, "SELECT count(*) FROM clippings WHERE created_by=$1", uid); err != nil {
		return 0, err
	}

	return count, nil
}

func (s *clippingService) HomelessBooks(ctx context.Context, limit, offset int) (result []string, err error) {
	err = conn.
		WithContext(ctx).
		Model(&Clipping{}).
		Where("book_id = ?", "0").
		Limit(limit).
		Offset(offset).
		Distinct("title").
		Pluck("title", &result).
		Error

	return
}

// Create a clipping
func (s *clippingService) Create(ctx context.Context, cs ...*Clipping) error {
	for _, c := range cs {
		if c.Content == "" || c.BookID == "" || c.PageAt == "" || c.CreatedBy == 0 {
			return errors.New("column should not be empty")
		}
		dataID := utils.Sha256Encode(c.Content + c.PageAt + strconv.Itoa(c.CreatedBy))
		c.DataID = dataID
		c.Sequence = -1
	}

	return conn.
		WithContext(ctx).
		Clauses(clause.OnConflict{DoNothing: true}).
		Create(&cs).
		Error
}

func (s *clippingService) Load(ctx context.Context, c *Clipping) error {
	return conn.
		WithContext(ctx).
		First(c, c.ID).Error
}

func (s *clippingService) ClippingsByBook(ctx context.Context, doubanID string, uid int, take, from int) ([]*Clipping, error) {
	clippings := make([]*Clipping, 0)

	err := conn.
		WithContext(ctx).
		Where("created_by = ?", uid).
		Where("book_id = ?", doubanID).
		Where("deleted_at IS NULL").
		Order("id DESC").
		Limit(take).
		Offset(from).
		Find(&clippings).
		Error

	if err != nil {
		return clippings, err
	}

	return clippings, nil
}

// AssocClippingsWithBook 链接 clippings title and douban id
func (s *clippingService) AssocClippingsWithBook(ctx context.Context, doubanID string, clippingTitle string, uid int) error {
	// TODO: 自己改自己的，不要影响别人的笔记，这里暂时是全局改变
	_, err := db.DB.Exec("UPDATE clippings SET book_id = $1 WHERE title = $2", doubanID, clippingTitle)
	return err
}

func FetchClippings(ctx context.Context, userID, limit, offset int, visible *bool) (result []Clipping, err error) {
	stat := conn.
		WithContext(ctx).
		Model(&Clipping{}).
		Where("created_by = ?", userID).
		Where("deleted_at IS NULL")
	if visible != nil {
		stat = stat.Where("visible = ?", *visible)
	}
	err = stat.
		Limit(limit).
		Offset(offset).
		Order("created_at DESC").
		Find(&result).
		Error
	return
}

func FetchClippingsCount(ctx context.Context, userID int) (int, error) {
	var c int64
	err := conn.
		WithContext(ctx).
		Model(&Clipping{}).
		Where("created_by = ?", userID).
		Where("deleted_at IS NULL").
		Count(&c).
		Error
	return int(c), err
}

func FetchBooksCount(ctx context.Context, userID int) (int, error) {
	var c int64
	err := conn.
		WithContext(ctx).
		Model(&Clipping{}).
		Select("DISTINCT book_id").
		Where("created_by = ?", userID).
		Where("deleted_at IS NULL").
		Where("book_id != ?", "").
		Where("book_id != ?", "0").
		Count(&c).
		Error
	return int(c), err
}

func (c *Clipping) Load() error {
	return conn.Model(c).Where("id = ?", c.ID).First(c).Error
}

func (c *Clipping) Create() error {
	return conn.Create(c).Error
}
func (c *Clipping) LoadByID(id int) error {
	return conn.Where("id = ?", id).First(c).Error
}

func (c *Clipping) LoadAllByPagination(limit, lastId int) (result []Clipping, err error) {
	err = conn.
		Where("id < ?", lastId).
		Where("visible = ?", true).
		Where("deleted_at IS NULL").
		Order("id desc").
		Limit(limit).
		Find(&result).
		Error
	return
}

func (c *Clipping) UpdateBookID(doubanID int) error {
	c.BookID = strconv.Itoa(doubanID)
	return conn.
		Model(&Clipping{}).
		Where("title = ?", c.Title).
		UpdateColumn("book_id", c.BookID).
		Error
}

func (c *Clipping) ToggleVisible() error {
	return conn.
		Model(c).
		Where("id = ?", c.ID).
		UpdateColumn("visible", !c.Visible).
		Error
}

func (*Clipping) FindRandom(limit int) (cs []Clipping, err error) {
	var maxID int
	err = conn.Model(&Clipping{}).Select("max(id)").Scan(&maxID).Error
	if err != nil {
		return
	}
	// source:
	// https://stackoverflow.com/questions/8674718/best-way-to-select-random-rows-postgresql
	sq := conn.
		Table("generate_series(1, 1100) g").
		Limit(limit).
		Distinct(fmt.Sprintf("1 + trunc(random() * %d)::integer as id", maxID))

	err = conn.
		Select("*").
		Table("(?) r", sq).
		Joins("JOIN clippings USING (id)").
		Limit(limit).
		Find(&cs).
		Error
	return
}

func (c *Clipping) FindContentLike(ctx context.Context, name string, uid int) (cs []Clipping, err error) {
	stat := conn.
		WithContext(ctx).
		Model(c).
		Where("deleted_at IS NULL")

	if uid != 0 {
		stat = stat.Where("created_by = ?", uid)
	}

	stat = stat.Where(
		conn.Where("content LIKE ?", "%"+name+"%").
			Or("title LIKE ?", "%"+name+"%"),
	)

	err = stat.
		Limit(10).
		Find(&cs).
		Error
	return
}

func (Clipping) Loads(ctx context.Context, id []int) (cs []Clipping, err error) {
	err = conn.
		WithContext(ctx).
		Model(&Clipping{}).
		Where("id in (?)", id).
		Where("deleted_at IS NULL").
		Limit(10).
		Find(&cs).
		Error
	return
}

var clippingSourceMapping map[string]int = map[string]int{
	"kindle": 1,
	"weread": 2,
}

func (c *Clipping) SourceToInt(source *string) int {
	// 默认是 kindle = 1
	if source == nil {
		return 1
	}
	v := clippingSourceMapping[*source]
	if v == 0 {
		return 1
	}
	return v
}

func (c *Clipping) SourceToString(source int) string {
	for k, v := range clippingSourceMapping {
		if source == v {
			return k
		}
	}
	return "unknow"
}
func (c *Clipping) From(src *ent.Clipping) {
	c.ID = src.ID
	c.Title = src.Title
	c.Content = src.Content
	c.BookID = src.BookId
	c.PageAt = src.PageAt
	c.DataID = src.DataId
	c.Visible = src.Visible
	c.CreatedBy = src.CreatedBy
	c.CreatedAt = src.CreatedAt
	c.UpdatedAt = src.UpdatedAt
	c.Sequence = src.Seq
	c.Source = src.Source
	c.DeletedAt = src.DeletedAt
}
