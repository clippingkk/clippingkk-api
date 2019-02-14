package handler

import (
	"errors"
	"net/http"
	"strings"

	"git.annatarhe.com/kindle-viewer/clippingkk-api/model"
	"github.com/kataras/iris"
)

type VersionHandler struct {
	Ctx            iris.Context
	VersionService model.VersionService
}

// GetBy the platform support `Android`, `iOS`, `WindowsUWP`, `web` only
func (v *VersionHandler) GetBy(platform string) output {
	take, _ := v.Ctx.URLParamInt("take")

	if take > 50 {
		err := errors.New("take must less than 50")
		return NewJSONOutput(http.StatusBadRequest, err, nil)
	}

	versions, err := v.VersionService.GetVersionList(strings.ToLower(platform), take)
	if err != nil {
		return NewJSONOutput(http.StatusInternalServerError, err, nil)
	}

	return NewJSONOutput(http.StatusOK, nil, versions)
}
