package utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStringTrim(t *testing.T) {
	input := "。你好"
	assert.Equal(t, "你好", TrimChineseComma(input))
}

func TestSplitByWords(t *testing.T) {
	text := "I love golang so much and so deep, ahhh, don`t you?"
	words := []string{"love golang", "so", "and"}
	result := SplitByWords(text, words)
	assert.Equal(t, []string{"I", "love golang", "so", "much", "and", "so", "deep, ahhh, don`t you?"}, result)
}
