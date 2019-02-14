package model

import (
	"time"

	"github.com/jmoiron/sqlx"
)

type Version struct {
	ID        int       `json:"id" db:"id"`
	Platform  string    `json:"platform" db:"platform"`
	Version   string    `json:"version" db:"version"`
	Info      string    `json:"info" db:"info"`
	URL       string    `json:"url" db:"url"`
	CreatedAt time.Time `json:"createdAt" db:"created_at"`
}

type VersionService interface {
	GetVersionList(platform string, limit int) ([]Version, error)
}

type versionService struct {
	db *sqlx.DB
}

func NewVersionService(db *sqlx.DB) VersionService {
	return &versionService{
		db: db,
	}
}

func (v *versionService) GetVersionList(platform string, limit int) ([]Version, error) {
	versions := make([]Version, 0)
	err := v.db.Select(&versions, "SELECT id, platform, url, version, info, created_at FROM versions WHERE platform=$1 ORDER BY created_at DESC LIMIT $2", platform, limit)
	return versions, err
}
