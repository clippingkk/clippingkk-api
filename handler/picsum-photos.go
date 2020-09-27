package handler

import (
	"io/ioutil"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func getLoremPhotosImage(c *gin.Context) {
	newPath := strings.Replace(c.Request.RequestURI, "/api/picsum-photos", "", -1)

	resp, err := http.Get("https://picsum.photos" + newPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, errorResponse{
			ErrorCode:    http.StatusInternalServerError,
			ErrorMessage: err.Error(),
		})
		return
	}

	defer resp.Body.Close()
	data, err := ioutil.ReadAll(resp.Body)

	if err != nil {
		c.JSON(http.StatusInternalServerError, errorResponse{
			ErrorCode:    http.StatusInternalServerError,
			ErrorMessage: err.Error(),
		})
		return
	}

	c.Writer.Header().Set("content-type", resp.Header.Get("content-type"))
	c.Writer.WriteHeader(http.StatusOK)
	c.Writer.Write(data)
}
