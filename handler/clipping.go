package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"git.annatarhe.com/kindle-viewer/clippingkk-api/model"
	"git.annatarhe.com/kindle-viewer/clippingkk-api/utils"
	"github.com/gorilla/mux"
)

type ClippingHandler struct{}

// GetByUser will return clippings that created by the user
func (c ClippingHandler) GetByUser(w http.ResponseWriter, req *http.Request) {
	routeParams := mux.Vars(req)
	takeStr := req.URL.Query().Get("take")
	fromStr := req.URL.Query().Get("from")
	uid, _ := strconv.ParseInt(routeParams["id"], 10, 64)
	take, _ := strconv.Atoi(takeStr)
	from, _ := strconv.Atoi(fromStr)

	user := model.User{
		ID: uid,
	}

	clippings, err := user.Clippings(take, from)

	if err != nil {
		sendResponse(w, newJSONOutput(http.StatusBadGateway, err, nil))
		return
	}

	sendResponse(w, newJSONOutput(http.StatusOK, nil, clippings))
}

// TODO pagigation
func (c ClippingHandler) GetIDSByUser(w http.ResponseWriter, req *http.Request) {
	var ids []string

	ids = append(ids, "1")
	sendResponse(w, newJSONOutput(http.StatusOK, nil, ids))
}

type localClippingItem struct {
	Title   string `json:"title"`
	Content string `json:"content"`
	BookID  string `json:"bookId"`
	PageAt  string `json:"pageAt"`
}

func (c ClippingHandler) Create(w http.ResponseWriter, req *http.Request) {
	var clippingItem localClippingItem

	if err := json.NewDecoder(req.Body).Decode(&clippingItem); err != nil {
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

	clipping := &model.Clipping{
		Title:     clippingItem.Title,
		Content:   clippingItem.Content,
		BookID:    clippingItem.BookID,
		PageAt:    clippingItem.PageAt,
		CreatedBy: userID,
	}
	if err := clipping.Create(userID); err != nil {
		sendResponse(w, newJSONOutput(http.StatusForbidden, err, nil))
		return
	}
	sendResponse(w, newJSONOutput(http.StatusOK, nil, clipping))
}

type localClippings struct {
	Clippings []localClippingItem `json:"clippings"`
}

func (c ClippingHandler) MultipCreate(w http.ResponseWriter, req *http.Request) {
	var data localClippings

	results := []model.Clipping{}
	if err := json.NewDecoder(req.Body).Decode(&data); err != nil {
		log.Println(err)
		sendResponse(w, newJSONOutput(http.StatusBadRequest, err, nil))
		return
	}

	token := req.Header.Get("jwt-token")
	log.Println("token", token)

	jwt, err := utils.TokenParser(token)
	if err != nil {
		sendResponse(w, newJSONOutput(http.StatusForbidden, err, nil))
		return
	}
	userID, _ := strconv.ParseInt(jwt.ID, 10, 64)

	for _, item := range data.Clippings {
		clipping := &model.Clipping{
			Title:     item.Title,
			Content:   item.Content,
			BookID:    item.BookID,
			PageAt:    item.PageAt,
			CreatedBy: userID,
		}
		if err := clipping.Create(userID); err != nil {
			sendResponse(w, newJSONOutput(http.StatusBadGateway, err, nil))
			return
		}
		results = append(results, *clipping)
	}

	sendResponse(w, newJSONOutput(http.StatusOK, nil, results))
}
