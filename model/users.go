package model

import (
	"errors"
	"net/http"
	"time"

	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/utils"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	"github.com/sirupsen/logrus"
)

// User is a database related model
type User struct {
	ID        int       `json:"id"`
	Name      string    `json:"name" db:"name"`
	Email     string    `json:"email" db:"email"`
	Pwd       string    `json:"-" db:"pwd"`
	Avatar    string    `json:"avatar" db:"avatar"`
	Checked   bool      `json:"checked" db:"checked"`
	CreatedAt time.Time `json:"createdAt" gorm:"column:created_at"`
	UpdatedAt time.Time `json:"updatedAt" gorm:"column:updated_at"`

	WechatOpenid string `json:"wechatOpenid" gorm:"-"`
}

type UserID = int

type UserService interface {
	Get(user *User) error
	Auth(user *User) error
	Create(user *User) error
	Books(uid int, take, from, after int) ([]string, error)
	LoadByEmail(email string) (user User, err error)
	CreateUser(user *User) error
	Clippings(uid int, take, from int) ([]*Clipping, error)
	Comments(uid int, take, from int) ([]*Comment, error)
	// ClippingsHasUpdate 客户端用户存在的长度，以这个长度和服务端做对比来判断客户端是否需要更新
	ClippingsHasUpdate(uid int, index int) (bool, error)
	SessionValidated(uid int) error
	Destroy(user *User) error

	Top(limit uint8) (*[]User, error)
}

func (u *User) FetchByID() error {
	return conn.Where("id = ?", u.ID).Find(u).Error
}

type userService struct {
	DB *sqlx.DB
}

func NewUserService(db *sqlx.DB) UserService {
	return &userService{
		DB: db,
	}
}

// Fetch a record from database and set to this
func (s *userService) Get(u *User) error {
	if u.ID == 0 {
		return errors.New("user id are required")
	}

	println(u.ID)

	return s.DB.Get(u, "SELECT id, name, email, pwd, avatar, checked FROM users WHERE id = $1", u.ID)
}

func (s *userService) LoadByEmail(email string) (User, error) {
	var user User
	err := s.DB.Get(&user, "SELECT * FROM users WHERE email = $1", email)
	return user, err
}

// Auth will receive email and pwd to auth this user and set data to this object
func (s *userService) Auth(u *User) error {
	if u.Email == "" || u.Pwd == "" {
		return NewModelError(http.StatusBadRequest, "email and password are required", false)
	}

	err := conn.Where("email = ?", u.Email).Where("pwd = ?", utils.Sha256Encode(u.Pwd)).First(u).Error
	if err != nil {
		logrus.Println("no record", err)
		return NewModelError(http.StatusNotFound, err.Error(), false)
	}

	if !u.Checked {
		return NewModelError(http.StatusForbidden, "user unchecked", true)
	}

	logrus.Println(err, u, u.Email, u.Pwd)
	return nil
}

// Create a user
func (s *userService) Create(u *User) error {
	if u.Name == "" || u.Email == "" || u.Pwd == "" || u.Avatar == "" {
		return errors.New("column should not be empty")
	}
	// if flag.Lookup("test.v") != nil {
	// 	// test mode
	// 	u.ID = 22
	// 	return nil
	// }

	result := s.DB.QueryRow(
		"INSERT INTO users(name, email, pwd, avatar, created_at, updated_at, checked) VALUES($1, $2, $3, $4, $5, $6, $7) RETURNING id",
		u.Name, u.Email, utils.Sha256Encode(u.Pwd), u.Avatar, u.CreatedAt, u.UpdatedAt, u.Checked,
	)

	var id int

	err := result.Scan(&id)
	if err != nil {
		return err
	}

	if id != 0 {
		u.ID = id
	}

	logrus.Println("create user done", result, u)

	return nil
}

func (s *userService) ClippingsHasUpdate(uid int, index int) (bool, error) {

	var count int
	if err := s.DB.QueryRow("SELECT COUNT(*) FROM clippings WHERE created_by = $1", uid).Scan(&count); err != nil {
		return false, err
	}

	return count > index, nil
}

// Clippings will take clippings that created by this user
func (s *userService) Clippings(uid int, take, from int) ([]*Clipping, error) {

	clippings := make([]*Clipping, 0)
	if err := s.DB.Select(&clippings, "SELECT * FROM clippings WHERE created_by = $1 ORDER BY id DESC LIMIT $2 OFFSET $3", uid, take, from); err != nil {
		return nil, err
	}

	for _, clipping := range clippings {
		clipping.Title = utils.TrimChineseComma(clipping.Title)
		clipping.Content = utils.TrimChineseComma(clipping.Content)
	}

	logrus.Println("clippings", clippings)

	return clippings, nil
}

// Comments will return that published comment user created
func (s *userService) Comments(uid int, take, from int) ([]*Comment, error) {

	query := `
		SELECT comments.id, comments.belongs_to, comments.content, clippings.id, clippings.content, clippings.book_id, clippings.page_at
		FROM comments, clippings
		WHERE comments.created_by = $1 AND clippings.id = comments.belongs_to AND comments.enabled = TRUE
		ORDER BY id DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := db.DB.Query(query, uid, take, from)
	if err != nil {
		return nil, err
	}

	var comments []*Comment

	for rows.Next() {
		var commentID, commentBelongsTo, clippingID int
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

func (u userService) Books(uid int, take, from, after int) ([]string, error) {
	var clippingDoubanID []string
	// 根据 title 获取对应列表，然后需要查
	err := db.DB.Select(
		&clippingDoubanID,
		"SELECT distinct(book_id) FROM clippings WHERE created_by = $1 AND id >= $2 and book_id != '' LIMIT $3 OFFSET $4",
		uid, after, take, from,
	)

	return clippingDoubanID, err
}

func (u userService) SessionValidated(uid int) error {
	if _, err := db.DB.Exec("UPDATE users SET checked=true WHERE id=$1", uid); err != nil {
		return err
	}
	return nil
}

func (u userService) CreateUser(user *User) error {
	_, err := db.DB.NamedExec(
		"INSERT INTO users(name, email, pwd, avatar, checked) VALUES(:name, :email, :pwd, :avatar, :checked) RETURNING id",
		user,
	)
	return err
}

func (u userService) Destroy(user *User) error {
	_, err := db.DB.NamedExec("DELETE FROM users WHERE id = $1", user.ID)
	return err
}

type topUsersWithCount struct {
	UserID int `db:"created_by"`
	Count  int `db:"c"`
}

func (u userService) Top(limit uint8) (*[]User, error) {
	if limit > uint8(50) {
		return nil, errors.New("invalid limit size")
	}

	topUsers := make([]topUsersWithCount, 0)
	userIDs := make([]int, 0)

	if err := db.DB.Select(&topUsers, "select created_by, count(*) as c from clippings group by created_by order by c desc limit $1", limit); err != nil {
		return nil, err
	}

	for _, b := range topUsers {
		userIDs = append(userIDs, b.UserID)
	}

	users := make([]User, 0)

	if err := db.DB.Select(&users, "select * from users where id = ANY($1)", pq.Array(userIDs)); err != nil {
		return nil, err
	}

	return &users, nil
}

func FetchTopUsers(limit int) ([]User, error) {
	users := make([]User, 0)
	var clippings []Clipping
	err := conn.Model(&Clipping{}).
		Select("created_by", "count(*) as c").
		Group("created_by").
		Order("c DESC").
		Limit(limit).
		Find(&clippings).
		Error

	if err != nil {
		return users, err
	}

	userIDs := make([]int, len(clippings))

	for i, c := range clippings {
		userIDs[i] = c.CreatedBy
	}

	logrus.Println(userIDs)
	err = conn.Model(&User{}).
		Where("id in (?)", userIDs).
		Find(&users).
		Error

	return users, err
}

func (u *User) Create() error {
	return conn.Model(u).Create(u).Error
}
func (u *User) LoadByID(id int) error {
	return conn.Where("id = ?", id).First(u).Error
}

func (u *User) LoadByEmail() error {
	return conn.Where("email = ?", u.Email).Find(u).Error
}
func (u *User) UnbindByEmail() error {
	if err := u.LoadByEmail(); err != nil {
		return err
	}

	ea := &ExternalAccount{
		UserID: u.ID,
	}

	if err := ea.LoadByUserID(); err != nil {
		return err
	}

	return nil
}

func (u *User) Delete() error {
	return conn.Delete(u).Error
}

func (u *User) Validated() error {
	return conn.Model(u).Where("id = ?", u.ID).UpdateColumn("checked", true).Error
}
