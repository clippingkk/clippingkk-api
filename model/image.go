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

	"github.com/aws/aws-sdk-go-v2/aws"
	awshttp "github.com/aws/aws-sdk-go-v2/aws/transport/http"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	lc "github.com/clippingkk/clippingkk-api/config"
	"github.com/getsentry/sentry-go"
	"github.com/sirupsen/logrus"
)

type UploadOptions struct {
	ContentType        *string
	ContentDisposition *string
}

type ImageService interface {
	// getAccessToken(ctx context.Context) string
	// getUploader() *storage.FormUploader
	// getBucketManager() *storage.BucketManager
	// downloadImg(url string) (io.ReadCloser, int64, error)
	Upload(ctx context.Context, url string, filename string) (string, error)
	UploadImage(ctx context.Context, file io.Reader, filename string, size int64, opts UploadOptions) (string, error)
	DeleteImage(ctx context.Context, key string) error
}

type imageService struct {
	s3Client   *s3.Client
	http       *http.Client
	bucketName string
}

const s3Endpoint = "https://s3.bitiful.net"

func NewImageService() ImageService {
	ak := lc.GetRuntimeConfig().S3AccessKey
	sk := lc.GetRuntimeConfig().S3SecretKey
	customResolver := aws.EndpointResolverWithOptionsFunc(func(service, region string, options ...interface{}) (aws.Endpoint, error) {
		if service == "S3" {
			return aws.Endpoint{
				URL: s3Endpoint,
			}, nil
		}
		return aws.Endpoint{}, fmt.Errorf("unknown service requested")
	})

	customProvider := credentials.NewStaticCredentialsProvider(ak, sk, "")
	cfg, err := config.LoadDefaultConfig(
		context.Background(),
		config.WithCredentialsProvider(customProvider),
		config.WithEndpointResolverWithOptions(customResolver),
	)
	if err != nil {
		logrus.Panicln(err)
	}
	cfg.Region = "cn-east-1"
	s3client := s3.NewFromConfig(cfg)
	hc := &http.Client{
		Timeout: time.Minute * 3,
	}
	return &imageService{
		s3Client:   s3client,
		http:       hc,
		bucketName: lc.GetRuntimeConfig().S3Bucket,
	}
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

func (s imageService) IsExist(ctx context.Context, key string) (bool, error) {
	_, err := s.s3Client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(s.bucketName),
		Key:    aws.String(key),
	})
	if err != nil {
		var responseError *awshttp.ResponseError
		if errors.As(err, &responseError) && responseError.ResponseError.HTTPStatusCode() == http.StatusNotFound {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (s imageService) Upload(ctx context.Context, url string, filename string) (string, error) {
	pathName := fmt.Sprintf("clippingkk/book/%s", filename)
	s3PathName := fmt.Sprintf("clippingkk/%s", pathName)

	isExist, err := s.IsExist(ctx, s3PathName)
	if err != nil {
		return "", err
	}
	if isExist {
		return pathName, nil
	}

	largeImageURL := strings.Replace(url, "subject/m/public", "subject/l/public", 1)
	content, length, err := s.downloadImg(largeImageURL)
	if err != nil {
		sentry.CaptureException(err)
		return "", err
	}

	defer content.Close()

	_, err = s.s3Client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:        aws.String(s.bucketName),
		Key:           aws.String(s3PathName),
		Body:          content,
		ContentLength: aws.Int64(length),
		// FIXME: here
		// ContentType:        aws.String("image/png"),
		// ContentDisposition: aws.String("inline"),
	})
	if err != nil {
		sentry.CaptureException(err)
		return "", err
	}
	return pathName, nil
}

func (s imageService) UploadImage(ctx context.Context, file io.Reader, filename string, size int64, opts UploadOptions) (string, error) {
	pathName := fmt.Sprintf("clippingkk/%s", filename)
	s3Pathname := "clippingkk/" + pathName

	isExist, err := s.IsExist(ctx, s3Pathname)
	if err != nil {
		return "", err
	}
	if isExist {
		if exp := s.DeleteImage(ctx, s3Pathname); exp != nil {
			sentry.CaptureException(exp)
			return "", exp
		}
	}

	finalOpts := &s3.PutObjectInput{
		Bucket:        aws.String(s.bucketName),
		Key:           aws.String(s3Pathname),
		Body:          file,
		ContentLength: aws.Int64(size),
	}

	if opts.ContentType != nil {
		finalOpts.ContentType = aws.String(*opts.ContentType)
	}
	if opts.ContentDisposition != nil {
		finalOpts.ContentDisposition = aws.String(*opts.ContentDisposition)
	}

	_, err = s.s3Client.PutObject(ctx, finalOpts)
	if err != nil {
		sentry.CaptureException(err)
		return "", err
	}

	return pathName, nil
}

func (s imageService) DeleteImage(ctx context.Context, key string) error {
	_, err := s.s3Client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(s.bucketName),
		Key:    aws.String(key),
	})
	return err
}
