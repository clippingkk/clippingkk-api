package model

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/ent"
	"github.com/clippingkk/clippingkk-api/utils"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	"github.com/sirupsen/logrus"
)

// User is a database related model
type User struct {
	ID           int        `json:"id"`
	Name         string     `json:"name" db:"name"`
	Email        string     `json:"email" db:"email"`
	Phone        string     `json:"phone" db:"phone"`
	Pwd          string     `json:"-" db:"pwd"`
	Avatar       string     `json:"avatar" db:"avatar"`
	Checked      bool       `json:"checked" db:"checked"`
	Bio          string     `json:"bio" db:"bio"`
	Domain       string     `json:"domain" db:"domain"`
	PremiumEndAt *time.Time `json:"premiumEndAt" db:"premium_end_at"`
	CreatedAt    time.Time  `json:"createdAt" gorm:"column:created_at"`
	UpdatedAt    time.Time  `json:"updatedAt" gorm:"column:updated_at"`
	DeletedAt    *time.Time `json:"deletedAt" gorm:"column:deleted_at"`

	WechatOpenid string `json:"wechatOpenid" gorm:"-"`
}

type UserService interface {
	Get(user *User) error
	Auth(user *User) error
	Create(user *User) error
	Books(uid int, take, from, after int) ([]string, error)
	LoadByEmail(email string) (user User, err error)
	Clippings(uid int, take, from int) ([]*Clipping, error)
	// ClippingsHasUpdate 客户端用户存在的长度，以这个长度和服务端做对比来判断客户端是否需要更新
	ClippingsHasUpdate(uid int, index int) (bool, error)
	SessionValidated(uid int) error

	Top(limit uint8) (*[]User, error)
}

func (u *User) FetchByID() error {
	return conn.Where("id = ?", u.ID).Find(u).Error
}
func (u *User) FetchByDomain() error {
	return conn.Where("domain = ?", u.Domain).Find(u).Error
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

	return conn.Where("id = ?", u.ID).First(u).Error
}

func (s *userService) LoadByEmail(email string) (User, error) {
	var user User
	err := conn.
		Where("email = ?", strings.ToLower(email)).
		Where("deleted_at IS NULL").
		First(&user).
		Error
	return user, err
}

// Auth will receive email and pwd to auth this user and set data to this object
func (s *userService) Auth(u *User) error {
	if u.Email == "" || u.Pwd == "" {
		return NewModelError(http.StatusBadRequest, "email and password are required", false)
	}

	err := conn.
		Where("email = ?", strings.ToLower(u.Email)).
		Where("pwd = ?", utils.Sha256Encode(u.Pwd)).
		Where("deleted_at IS NULL").
		First(u).
		Error
	if err != nil {
		logrus.Println("no record", err)
		return NewModelError(http.StatusNotFound, err.Error(), false)
	}

	if !u.Checked {
		return NewModelError(http.StatusForbidden, "user unchecked", true)
	}

	return nil
}

// Create a user
func (s *userService) Create(u *User) error {
	if u.Name == "" || u.Email == "" || u.Pwd == "" || u.Avatar == "" {
		return errors.New("column should not be empty")
	}
	plainPwd := u.Pwd
	u.Email = strings.ToLower(u.Email)
	u.Pwd = utils.Sha256Encode(plainPwd)
	return conn.Create(u).Error
}

func (s *userService) ClippingsHasUpdate(uid int, index int) (bool, error) {
	var count int64
	err := conn.Model(&Clipping{}).Where("created_by = ?", uid).Count(&count).Error
	if err != nil {
		return false, err
	}

	return int(count) > index, nil
}

// Clippings will take clippings that created by this user
func (s *userService) Clippings(uid int, take, from int) (cs []*Clipping, err error) {
	err = conn.Model((&Clipping{})).
		Where("created_by = ?", uid).
		Where("deleted_at IS NULL").
		Order("id DESC").
		Limit(take).
		Offset(from).
		Find(&cs).
		Error
	return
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

	if err := db.DB.Select(&users, "select * from users where id = ANY($1) AND deleted_at IS NULL", pq.Array(userIDs)); err != nil {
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
	return conn.Where("id = ?", id).
		Where("deleted_at IS NULL").
		First(u).
		Error
}

func (u *User) LoadByEmail() error {
	return conn.
		Where("email = ?", u.Email).
		Where("deleted_at IS NULL").
		Find(u).
		Error
}
func (u *User) FromEnt(eu *ent.User) {
	u.ID = eu.ID
	u.Name = eu.Name
	u.Email = eu.Email
	u.Phone = eu.Phone
	u.Pwd = eu.Pwd
	u.Avatar = eu.Avatar
	u.Checked = eu.Checked
	u.Bio = eu.Bio
	u.CreatedAt = eu.CreatedAt
	u.UpdatedAt = eu.UpdatedAt
	u.Domain = eu.Domain
	u.PremiumEndAt = eu.PremiumEndAt
	// TODO:
	// DeletedAt *time.Time `json:"deletedAt" gorm:"column:deleted_at"`
	// WechatOpenid string `json:"wechatOpenid" gorm:"-"`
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
func (u *User) Update(newName string, avatar, bio, pwd, domain *string) error {
	updateValues := map[string]interface{}{}
	if avatar != nil {
		updateValues["avatar"] = *avatar
	}
	if bio != nil {
		updateValues["bio"] = *bio
	}
	if newName != "" {
		updateValues["name"] = newName
	}

	if pwd != nil {
		updateValues["pwd"] = *pwd
	}
	if domain != nil {
		updateValues["domain"] = domain
	}

	return conn.Model(u).Where("id = ?", u.ID).UpdateColumns(updateValues).Error
}

func (u *User) Delete() error {
	logrus.Warnln("user delete", u.ID)
	return conn.Model(u).Where("id = ?", u.ID).Update("deleted_at", time.Now()).Error
}

func (u *User) Validated() error {
	return conn.Model(u).Where("id = ?", u.ID).UpdateColumn("checked", true).Error
}

func (u *User) FindNameLike(name string) (users []User, err error) {
	err = conn.
		Model(u).
		Where("name LIKE ?", "%"+name+"%").
		Limit(10).
		Find(&users).
		Error
	return
}

func (u *User) ReportBookList(start, end time.Time) (result []string, err error) {
	resp, err := FetchBookIDWithLastTimeBy(u.ID, start, end)
	if err != nil {
		return
	}
	for _, x := range resp {
		result = append(result, x.BookID)
	}
	return
}

func (u *User) RecentReadings(dur time.Duration) (result []string, err error) {
	err = conn.Model(&Clipping{}).
		Where("created_by = ?", u.ID).
		Where("book_id != ?", "0").
		Where("deleted_at IS NULL").
		Where("created_at BETWEEN ? AND NOW()", time.Now().Add(dur)).
		// Order("created_at desc").
		Distinct("book_id").
		Pluck("book_id", &result).
		Error
	return
}
func (u User) IsMPEmail() bool {
	return strings.HasPrefix(u.Email, "wechat.mp.") && strings.HasSuffix(u.Email, "@clippingkk.annatarhe.com")
}

type clippingsCountByMonth struct {
	YearMonth string `gorm:"column:year_month"`
	Count     int    `gorm:"column:count"`
}

func FetchUserClippingsCountMonthly(userID int) (result []clippingsCountByMonth, err error) {
	// select count(*) as count,to_char(created_at, 'YYYY-MM') as year_month from clippings where created_by = 1 and created_at between now() - interval '1 year' and now() group by year_month order by year_month;
	err = conn.Model(&Clipping{}).
		Select("count(*) as count, to_char(created_at, 'YYYY-MM') as year_month").
		Where("created_by = ?", userID).
		Where("deleted_at IS NULL").
		Where("created_at BETWEEN now() - interval '1 year' AND now()").
		Group("year_month").
		Order("year_month").
		Find(&result).
		Error
	return
}

type clippingsCountByDay struct {
	Date  string `gorm:"column:year_month_day"`
	Count int    `gorm:"column:count"`
}

func FetchUserClippingsCountDaily(userID int) (result []clippingsCountByDay, err error) {
	// select count(*) as count,to_char(created_at, 'YYYY-MM') as year_month from clippings where created_by = 1 and created_at between now() - interval '1 year' and now() group by year_month order by year_month;
	err = conn.Model(&Clipping{}).
		Select("count(*) as count, to_char(created_at, 'YYYY-MM-DD') as year_month_day").
		Where("created_by = ?", userID).
		Where("deleted_at IS NULL").
		Where("created_at BETWEEN now() - interval '1 year' AND now()").
		Group("year_month_day").
		Order("year_month_day").
		Find(&result).
		Error
	return
}
