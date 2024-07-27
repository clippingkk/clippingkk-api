package utils

import (
	"math/rand"
	"regexp"
	"sort"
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

func SplitByWords(text string, words []string) []string {
	// Sort the words by length in descending order to match longer words first
	sort.Slice(words, func(i, j int) bool {
		return len(words[i]) > len(words[j])
	})

	var result []string
	start := 0

	for start < len(text) {
		matchFound := false
		for _, word := range words {
			re := regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(word) + `\b`)
			loc := re.FindStringIndex(text[start:])
			if loc != nil {
				// Add the text before the match
				if loc[0] > 0 {
					beforeMatch := text[start : start+loc[0]]
					parts := strings.Fields(beforeMatch)
					result = append(result, parts...)
				}

				// Add the matched word
				result = append(result, text[start+loc[0]:start+loc[1]])
				start += loc[1]
				matchFound = true
				break
			}
		}
		if !matchFound {
			// Add the remaining text as a single item
			remaining := text[start:]
			parts := strings.Fields(remaining)
			result = append(result, strings.Join(parts, " "))
			break
		}
	}

	return result
}
