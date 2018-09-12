package handler

import (
	"encoding/json"
	"log"
	"net/http"
)

type output struct {
	Status int         `json:"status"`
	Msg    string      `json:"msg"`
	Data   interface{} `json:"data"`
}

func newJSONOutput(status int, err error, data interface{}) output {
	msg := ""

	if err != nil {
		msg = err.Error()
	}

	d := output{
		Status: status,
		Msg:    msg,
		Data:   data,
	}

	return d
}

func sendResponse(w http.ResponseWriter, data output) error {
	result, err := json.Marshal(data)
	if err != nil {
		log.Println(err.Error())
		return err
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	log.Println(string(result))
	w.Write(result)
	return nil
}
