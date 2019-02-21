package handler

import (
	"fmt"
	"net/http"
	"strings"

	"git.annatarhe.com/kindle-viewer/clippingkk-api/utils"

	"git.annatarhe.com/kindle-viewer/clippingkk-api/model"
	"github.com/kataras/iris"
)

type MiscHandler struct {
	Ctx iris.Context

	ImageService model.ImageService
}

type ResourceResponse struct {
	FilePath string `json:"filePath"`
}

func (m MiscHandler) PostUploadImage() output {
	file, fileHeader, err := m.Ctx.FormFile("image")

	if err != nil {
		return NewJSONOutput(http.StatusBadRequest, err, nil)
	}
	defer file.Close()

	mime := fileHeader.Header.Get("Content-Type")

	ext := "jpg"

	if strings.HasSuffix(mime, "png") {
		ext = "png"
	}

	filename := fmt.Sprintf("avatar/user-%s.%s", utils.RandStringRunes(32), ext)

	filePath, err := m.ImageService.UploadImage(file, filename, fileHeader.Size)

	if err != nil {
		return NewJSONOutput(http.StatusInternalServerError, err, nil)
	}
	return NewJSONOutput(http.StatusOK, nil, ResourceResponse{
		FilePath: filePath,
	})
}
