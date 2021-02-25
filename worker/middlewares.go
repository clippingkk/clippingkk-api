package worker

import (
	"errors"

	workers "github.com/digitalocean/go-workers2"
)

func notSupportYet(queue string, mgr *workers.Manager, next workers.JobFunc) workers.JobFunc {
	return func(message *workers.Msg) (err error) {
		return errors.New("not support yet")
		// err = next(message)
		// return
	}
}
