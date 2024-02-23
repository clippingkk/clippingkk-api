package utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestChunkBy(t *testing.T) {
	input := []int{1, 2, 3, 4, 5, 6}
	assert.Equal(t, [][]int{{1, 2, 3}, {4, 5, 6}}, ChunkBy(input, 3))
}
