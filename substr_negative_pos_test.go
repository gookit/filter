package filter_test

import (
	"math"
	"testing"

	"github.com/gookit/filter"
	"github.com/gookit/goutil/x/assert"
)

// a negative position used to panic with a slice bounds error, both in Substr
// and in the substr rule, whose arguments come from the rule string.
func TestSubstr_negativePos(t *testing.T) {
	assert.Eq(t, "he", filter.Substr("hello", -1, 2))
	assert.Eq(t, "hello", filter.Substr("hello", -3, 0))
	assert.Eq(t, "hello", filter.Substr("hello", math.MinInt, math.MaxInt))
	assert.Eq(t, "", filter.Substr("", -1, 5))
	assert.Eq(t, "héllo", filter.Substr("héllo, 世界", -1, 5))

	// non-negative positions are unchanged
	assert.Eq(t, "el", filter.Substr("hello", 1, 2))
	assert.Eq(t, "", filter.Substr("hello", 5, 1))
}

func TestApply_substrNegativePos(t *testing.T) {
	val, err := filter.Apply("substr", "hello", []string{"-1", "2"})
	assert.NoErr(t, err)
	assert.Eq(t, "he", val)
}
