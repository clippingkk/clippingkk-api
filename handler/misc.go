package handler

import (
	"fmt"
	"mime/multipart"
	"net/http"
	"path/filepath"

	"github.com/clippingkk/clippingkk-api/utils"
	"github.com/gin-gonic/gin"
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

	ext := filepath.Ext(q.Image.Filename)
	filename := fmt.Sprintf("avatar/user-%s%s", utils.RandStringRunes(32), ext)
	file, err := q.Image.Open()

	if err != nil {
		c.JSON(http.StatusInternalServerError, errorResponse{
			ErrorCode:    http.StatusInternalServerError,
			ErrorMessage: err.Error(),
		})
		return
	}

	defer file.Close()

	filePath, err := imageService.UploadImage(file, filename, q.Image.Size)

	if err != nil {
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
