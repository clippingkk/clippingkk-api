package handler

import (
	"net/http"
	"runtime"

	"github.com/kataras/iris/v12"
)

type StatusHandler struct {
	Ctx iris.Context
}

type memUsage struct {
	Alloc      uint64 `json:"alloc"`
	TotalAlloc uint64 `json:"totalAlloc"`
	Sys        uint64 `json:"sys"`
	NumGC      uint32 `json:"numGC"`
}

func (s *StatusHandler) GetStatus() output {
	mem := getMemUsage()
	return NewJSONOutput(http.StatusOK, nil, mem)
}

func getMemUsage() memUsage {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	// For info on each, see: https://golang.org/pkg/runtime/#MemStats
	return memUsage{
		Alloc:      bToMb(m.Alloc),
		TotalAlloc: bToMb(m.TotalAlloc),
		Sys:        bToMb(m.Sys),
		NumGC:      m.NumGC,
	}
}

func bToMb(b uint64) uint64 {
	return b / 1024 / 1024
}
