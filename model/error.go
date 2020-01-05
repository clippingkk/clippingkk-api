package model

type ModelError struct {
	Code        int
	Msg         string
	IsUnchecked bool
}

func NewModelError(
	code int, msg string,
	isUnchecked bool,
) *ModelError {
	return &ModelError{
		Code:        code,
		Msg:         msg,
		IsUnchecked: isUnchecked,
	}
}

func (e ModelError) Error() string {
	return e.Msg
}
