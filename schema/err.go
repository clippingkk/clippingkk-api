package schema

import "fmt"

type GraphQLHttpError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e GraphQLHttpError) Error() string {
	return fmt.Sprintf("error [%d]: %s", e.Code, e.Message)
}

func (e GraphQLHttpError) Extensions() map[string]interface{} {
	return map[string]interface{}{
		"code":    e.Code,
		"message": e.Message,
	}
}
