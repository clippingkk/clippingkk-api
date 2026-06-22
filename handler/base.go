package handler

import (
	"github.com/clippingkk/clippingkk-api/model"
	validator "github.com/go-playground/validator/v10"
)

type output struct {
	Status int         `json:"status"`
	Msg    string      `json:"msg"`
	Data   interface{} `json:"data"`
}

type successResponse struct {
	Success bool `json:"success"`
}

func NewJSONOutput(status int, err error, data interface{}) output {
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

var validate *validator.Validate
var imageService = model.NewImageService()

func NewValidator() {
	validate = validator.New()

	// Register validation for 'User'
	// NOTE: only have to register a non-pointer type for 'User', validator
	// interanlly dereferences during it's type checks.
	// validate.RegisterStructValidation(UserStructLevelValidation, User{})
}
