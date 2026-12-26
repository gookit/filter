package filter_test

import (
	"testing"

	"github.com/gookit/filter"
	"github.com/gookit/goutil/x/assert"
)

// uniqueSlice returns early for a short slice instead of scanning it, so the
// shortest slice that can hold a duplicate is the boundary of that path: a
// two-value slice with both values equal still has to come back as one value.
func TestUnique_dedupesTwoElementSlice(t *testing.T) {
	assert.Eq(t, []int{7}, filter.Unique([]int{7, 7}))
	assert.Eq(t, []string{"a"}, filter.Unique([]string{"a", "a"}))

	// three values take the scanning path and keep the documented behaviour,
	// so a failure above is the two-element boundary and nothing else
	assert.Eq(t, []int{7, 8}, filter.Unique([]int{7, 7, 8}))
	// a single value is returned as is
	assert.Eq(t, []int{1}, filter.Unique([]int{1}))
}
