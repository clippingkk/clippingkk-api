package model

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/clippingkk/clippingkk-api/config"
	"github.com/clippingkk/clippingkk-api/db"
	"github.com/getsentry/raven-go"
	"github.com/qiniu/api.v7/v7/auth/qbox"
	"github.com/qiniu/api.v7/v7/storage"
)

type ImageService interface {
	getAccessToken() string
	getUploader() *storage.FormUploader
	getBucketManager() *storage.BucketManager
	downloadImg(url string) (io.ReadCloser, int64, error)
	Upload(url string, filename string) (string, error)
	UploadImage(file io.Reader, filename string, size int64) (string, error)
	DeleteImage(key string) error
}

type imageService struct {
	accessTokenKey string
}

func NewImageService() ImageService {
	return &imageService{
		accessTokenKey: "qiniu:accessToken",
	}
}

func (s imageService) getAccessToken() string {
	key, err := db.Redis.Get(context.Background(), s.accessTokenKey).Result()

	if err == nil {
		return key
	}

	putPolicy := storage.PutPolicy{
		Scope: config.QiniuBucket,
	}
	putPolicy.Expires = 3600 * 10
	mac := qbox.NewMac(config.QiniuAccessKey, config.QiniuSecretKey)
	upToken := putPolicy.UploadToken(mac)

	if err := db.Redis.SetNX(context.Background(), s.accessTokenKey, upToken, time.Minute*15).Err(); err != nil {
		raven.CaptureErrorAndWait(err, nil)
		return upToken
	}
	return upToken
}

func (s imageService) getUploader() *storage.FormUploader {
	cfg := storage.Config{}
	cfg.Zone = &storage.ZoneHuadong
	cfg.UseHTTPS = false
	cfg.UseCdnDomains = false
	formUploader := storage.NewFormUploader(&cfg)
	return formUploader
}

func (s imageService) getBucketManager() *storage.BucketManager {
	mac := qbox.NewMac(config.QiniuAccessKey, config.QiniuSecretKey)
	cfg := storage.Config{UseHTTPS: false}
	bucketManager := storage.NewBucketManager(mac, &cfg)
	return bucketManager
}

func (s imageService) downloadImg(url string) (io.ReadCloser, int64, error) {
	res, err := http.Get(url)
	if err != nil {
		return nil, 0, err
	}

	lenStr := res.Header.Get("content-length")
	length, err := strconv.ParseInt(lenStr, 10, 64)
	if err != nil {
		return nil, 0, err
	}
	return res.Body, length, nil
}

func (s imageService) Upload(url string, filename string) (string, error) {
	pathName := fmt.Sprintf("clippingkk/book/%s", filename)

	uploader := s.getUploader()
	token := s.getAccessToken()
	largeImageURL := strings.Replace(url, "subject/m/public", "subject/l/public", 1)
	content, length, err := s.downloadImg(largeImageURL)
	if err != nil {
		raven.CaptureErrorAndWait(err, nil)
		return "", err
	}

	defer content.Close()

	ret := storage.PutExtra{}
	if err := uploader.Put(context.Background(), &ret, token, pathName, content, length, &storage.PutExtra{}); err != nil {
		if err == io.EOF {
			raven.CaptureErrorAndWait(errors.New("error when post the image to qiniu server"), nil)
			return "", err
		}
		if err.Error() == "file exists" {
			raven.CaptureErrorAndWait(err, nil)
			return pathName, err
		}
		raven.CaptureErrorAndWait(err, nil)
		return "", nil
	}
	return pathName, nil
}

func (s imageService) UploadImage(file io.Reader, filename string, size int64) (string, error) {
	pathName := fmt.Sprintf("clippingkk/%s", filename)

	uploader := s.getUploader()
	token := s.getAccessToken()

	ret := storage.PutExtra{}
	if err := uploader.Put(context.Background(), &ret, token, pathName, file, size, &storage.PutExtra{}); err != nil {
		if err == io.EOF {
			raven.CaptureErrorAndWait(errors.New("error when post the image to qiniu server"), nil)
			return "", err
		}
		if err.Error() == "file exists" {
			raven.CaptureErrorAndWait(err, nil)
			return pathName, err
		}
		raven.CaptureErrorAndWait(err, nil)
		return "", nil
	}
	return pathName, nil
}

func (s imageService) DeleteImage(key string) error {
	return s.getBucketManager().Delete("clippingkk", key)
}
