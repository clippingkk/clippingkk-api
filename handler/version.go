package handler

import (
	"net/http"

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

	versions, err := v.VersionService.GetVersionList(platform, take)
	if err != nil {
		return NewJSONOutput(http.StatusInternalServerError, err, nil)
	}

	return NewJSONOutput(http.StatusOK, nil, versions)
}
