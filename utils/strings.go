package utils

import "strings"

func TrimChineseComma(str string) (result string) {

	symbolList := []string{"，", "。", "！", "@", "——", "【", "】"}

	result = strings.TrimSpace(str)

	for _, sym := range symbolList {
		result = strings.Trim(result, sym)
	}
	// r := regexp.MustCompile("[\u3002\uff1b\uff0c\uff1a\u201c\u201d\uff08\uff09\u3001\uff1f\u300a\u300b]")
	return
}
