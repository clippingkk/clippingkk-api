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
	"github.com/getsentry/sentry-go"
	"github.com/qiniu/go-sdk/v7/auth/qbox"
	"github.com/qiniu/go-sdk/v7/storage"
	"github.com/sirupsen/logrus"
)

type ImageService interface {
	// getAccessToken(ctx context.Context) string
	// getUploader() *storage.FormUploader
	// getBucketManager() *storage.BucketManager
	// downloadImg(url string) (io.ReadCloser, int64, error)
	Upload(ctx context.Context, url string, filename string) (string, error)
	UploadImage(ctx context.Context, file io.Reader, filename string, size int64) (string, error)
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

func (s imageService) getAccessToken(ctx context.Context) string {
	key, err := db.Redis.Get(ctx, s.accessTokenKey).Result()

	if err == nil {
		return key
	}

	putPolicy := storage.PutPolicy{
		Scope: config.GetRuntimeConfig().S3Bucket,
	}
	putPolicy.Expires = 3600 * 10
	mac := qbox.NewMac(config.QiniuAccessKey, config.QiniuSecretKey)
	upToken := putPolicy.UploadToken(mac)

	if err := db.Redis.SetNX(ctx, s.accessTokenKey, upToken, time.Minute*15).Err(); err != nil {
		sentry.CaptureException(err)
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

func (s imageService) Upload(ctx context.Context, url string, filename string) (string, error) {
	pathName := fmt.Sprintf("clippingkk/book/%s", filename)

	uploader := s.getUploader()
	token := s.getAccessToken(ctx)
	largeImageURL := strings.Replace(url, "subject/m/public", "subject/l/public", 1)
	content, length, err := s.downloadImg(largeImageURL)
	if err != nil {
		sentry.CaptureException(err)
		return "", err
	}

	defer content.Close()

	ret := storage.PutExtra{}
	if err := uploader.Put(context.Background(), &ret, token, pathName, content, length, &storage.PutExtra{}); err != nil {
		if err == io.EOF {
			sentry.CaptureException(errors.New("error when post the image to qiniu server"))
			return "", err
		}
		if err.Error() == "file exists" {
			sentry.CaptureException(err)
			return pathName, err
		}
		sentry.CaptureException(err)
		return "", nil
	}
	return pathName, nil
}

func (s imageService) UploadImage(ctx context.Context, file io.Reader, filename string, size int64) (string, error) {
	pathName := fmt.Sprintf("clippingkk/%s", filename)

	uploader := s.getUploader()
	token := s.getAccessToken(ctx)

	_, err := s.getBucketManager().Stat(config.GetRuntimeConfig().S3Bucket, pathName)

	// the file already exists. delete it
	if err == nil {
		err := s.getBucketManager().Delete(config.GetRuntimeConfig().S3Bucket, pathName)
		if err != nil {
			sentry.CaptureException(err)
			return "", err
		}
	}

	// this error means the file does not exist
	// so we can ignore it and upload the file
	if err != nil {
		logrus.Println("upload image", err)
		err = nil
	}

	ret := storage.PutExtra{}
	if err := uploader.Put(
		ctx,
		&ret,
		token,
		pathName,
		file,
		size,
		&storage.PutExtra{},
	); err != nil {
		if err == io.EOF {
			sentry.CaptureException(errors.New("error when post the image to qiniu server"))
			return "", err
		}
		if err.Error() == "file exists" {
			sentry.CaptureException(err)
			return pathName, err
		}
		sentry.CaptureException(err)
		return "", err
	}
	return pathName, nil
}

func (s imageService) DeleteImage(key string) error {
	return s.getBucketManager().Delete("clippingkk", key)
}
