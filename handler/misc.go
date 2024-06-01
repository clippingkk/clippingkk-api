package handler

import (
	"fmt"
	"mime/multipart"
	"net/http"
	"path/filepath"

	"github.com/clippingkk/clippingkk-api/model"
	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/attribute"
	oteltrace "go.opentelemetry.io/otel/trace"
)

type ResourceResponse struct {
	FilePath string `json:"filePath"`
}

type postUploadImagePayload struct {
	Image *multipart.FileHeader `form:"image" binding:"required"`
}

func postUploadImage(c *gin.Context) {
	var q postUploadImagePayload

	if err := c.Bind(&q); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse{
			ErrorCode:    http.StatusBadRequest,
			ErrorMessage: err.Error(),
		})
		return
	}

	if q.Image.Size > 1<<23 {
		c.JSON(http.StatusBadRequest, errorResponse{
			ErrorCode:    http.StatusBadRequest,
			ErrorMessage: "file too large. max size is 8MB",
		})
		return
	}

	uid := c.GetInt("userId")

	ext := filepath.Ext(q.Image.Filename)
	filename := fmt.Sprintf("avatar/user-%d%s", uid, ext)
	file, err := q.Image.Open()

	if err != nil {
		c.JSON(http.StatusInternalServerError, errorResponse{
			ErrorCode:    http.StatusInternalServerError,
			ErrorMessage: err.Error(),
		})
		return
	}

	defer file.Close()

	tracerObj, exist := c.Get(model.OtelTracerKey)
	if !exist {
		c.JSON(http.StatusInternalServerError, errorResponse{
			ErrorCode:    http.StatusInternalServerError,
			ErrorMessage: "otel tracer not found",
		})
		return
	}
	tracer := tracerObj.(oteltrace.Tracer)

	_, span := tracer.Start(c, "upload image")
	defer span.End()

	ct := q.Image.Header.Get("Content-Type")
	cd := q.Image.Header.Get("Content-Disposition")

	filePath, err := imageService.UploadImage(
		c,
		file,
		filename,
		q.Image.Size,
		model.UploadOptions{
			ContentType:        &ct,
			ContentDisposition: &cd,
		},
	)

	span.SetAttributes(attribute.String("name", filename))
	span.SetAttributes(attribute.String("dist_name", filePath))
	span.SetAttributes(attribute.Int64("size", q.Image.Size))
	if err != nil {
		span.RecordError(err)
		c.JSON(http.StatusInternalServerError, errorResponse{
			ErrorCode:    http.StatusInternalServerError,
			ErrorMessage: err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, NewJSONOutput(http.StatusCreated, nil,
		ResourceResponse{
			FilePath: filePath,
		}),
	)
}
