package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"git.annatarhe.com/kindle-viewer/api/app/utils"
	"git.annatarhe.com/kindle-viewer/clippingkk-api/model"
	"github.com/gorilla/mux"
)

type CommentHandler struct{}

// GetByClipping will return comments that belongs to this clipping
func (c CommentHandler) GetByClipping(w http.ResponseWriter, req *http.Request) {

	routeParams := mux.Vars(req)
	takeStr := req.URL.Query().Get("take")
	fromStr := req.URL.Query().Get("from")
	cid, _ := strconv.ParseInt(routeParams["id"], 10, 64)
	take, _ := strconv.Atoi(takeStr)
	from, _ := strconv.Atoi(fromStr)

	clipping := model.Clipping{ID: cid}

	comments, err := clipping.Comments(take, from)

	if err != nil {
		sendResponse(w, newJSONOutput(http.StatusBadGateway, err, nil))
		return
	}
	sendResponse(w, newJSONOutput(http.StatusOK, nil, comments))
}

type localCommentType struct {
	BelongsTo int64  `json:"belongsTo"`
	Content   string `json:"content"`
}

func (c CommentHandler) Create(w http.ResponseWriter, req *http.Request) {
	var postComment localCommentType

	if err := json.NewDecoder(req.Body).Decode(&postComment); err != nil {
		log.Println(err)
		sendResponse(w, newJSONOutput(http.StatusBadRequest, err, nil))
		return
	}
	token := req.Header.Get("jwt-token")
	jwt, err := utils.TokenParser(token)

	if err != nil {
		sendResponse(w, newJSONOutput(http.StatusForbidden, err, nil))
		return
	}
	userID, _ := strconv.ParseInt(jwt.ID, 10, 64)

	comment := &model.Comment{
		Content:   postComment.Content,
		BelongsTo: postComment.BelongsTo,
		CreatedBy: userID,
	}
	if err := comment.Create(); err != nil {
		sendResponse(w, newJSONOutput(http.StatusBadGateway, err, nil))
		return
	}
	sendResponse(w, newJSONOutput(http.StatusOK, nil, comment))
}
