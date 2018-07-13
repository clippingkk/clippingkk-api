package utils

type output struct {
	status int
	msg    string
	data   interface{}
}

func JsonOutput(status int, err error, data interface{}) output {

	msg := ""

	if err != nil {
		msg = err.Error()
	}

	d := output{
		status: status,
		msg:    msg,
		data:   data,
	}

	return d
}
