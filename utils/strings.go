package utils

import (
	"math/rand"
	"strings"
)

// var symbolList = []string{"，", "。", "！", "@", "——", "【", "】"}
var symbolList = map[string]bool{
	"、":  true,
	"，":  true,
	"。":  true,
	"！":  true,
	"@":  true,
	"——": true,
	"【":  true,
	"】":  true,
}

func TrimChineseComma(str string) (result string) {

	result = strings.TrimSpace(str)

	for sym := range symbolList {
		result = strings.Trim(result, sym)
	}
	// r := regexp.MustCompile("[\u3002\uff1b\uff0c\uff1a\u201c\u201d\uff08\uff09\u3001\uff1f\u300a\u300b]")
	return
}

func IsWordingSymbol(str string) bool {
	_, ok := symbolList[str]
	return ok
}

var letterRunes = []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ1234567890")

func RandStringRunes(n int) string {
	b := make([]rune, n)
	for i := range b {
		b[i] = letterRunes[rand.Intn(len(letterRunes))]
	}
	return string(b)
}

func MaskPhone(str string, skipHeadCount, skipTailCount int) string {
	if len(str) <= skipHeadCount {
		return str
	}

	rs := []rune(str)

	for i := skipHeadCount; i < len(rs)-skipTailCount; i++ {
		rs[i] = '*'
	}
	return string(rs)
}
