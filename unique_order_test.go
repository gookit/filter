package filter_test

import (
	"testing"

	"github.com/gookit/filter"
	"github.com/gookit/goutil/x/assert"
)

// Unique keeps the first occurrence of each value, so the result follows the
// order of the input. It used to return the values in map iteration order,
// which changed between calls.
func TestUnique_keepsInputOrder(t *testing.T) {
	for i := 0; i < 20; i++ {
		assert.Eq(t, []int{3, 1, 2}, filter.Unique([]int{3, 1, 2, 3}))
		assert.Eq(t, []int64{5, 4}, filter.Unique([]int64{5, 4, 5}))
		assert.Eq(t, []string{"b", "a"}, filter.Unique([]string{"b", "a", "b"}))
	}

	// a slice without duplicates is returned as is
	in := []int{3, 1, 2}
	assert.Eq(t, in, filter.Unique(in))
}

// the filter rule goes through the same path
func TestFiltration_uniqueKeepsOrder(t *testing.T) {
	f := filter.New(map[string]any{"ids": []int{3, 1, 2, 3}})
	f.AddRule("ids", "unique")

	assert.NoErr(t, f.Filtering())
	assert.Eq(t, []int{3, 1, 2}, f.SafeVal("ids"))
}
