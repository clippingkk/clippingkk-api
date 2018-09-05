package handler

type output struct {
	Status int         `json:"status"`
	Msg    string      `json:"msg"`
	Data   interface{} `json:"data"`
}

func jsonOutput(status int, err error, data interface{}) output {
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
