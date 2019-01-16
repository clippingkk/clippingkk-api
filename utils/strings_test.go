package utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStringTrim(t *testing.T) {
	input := "。你好"
	assert.Equal(t, "你好", TrimChineseComma(input))
}
