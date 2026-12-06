package filter_test

import (
	"testing"

	"github.com/gookit/filter"
	"github.com/gookit/goutil/x/assert"
)

// substr reads a position and a length from the rule arguments. A rule without
// them used to index an empty slice and panic.
func TestApply_substrMissingArgs(t *testing.T) {
	for _, args := range [][]string{nil, {"1"}} {
		val, err := filter.Apply("substr", "hello", args)
		assert.Err(t, err, "args %v", args)
		assert.Nil(t, val, "args %v", args)
	}

	// both arguments still work
	val, err := filter.Apply("substr", "hello", []string{"1", "2"})
	assert.NoErr(t, err)
	assert.Eq(t, "el", val)
}

// the same rule through a Filtration must return an error, not panic
func TestFiltration_substrMissingArgs(t *testing.T) {
	f := filter.New(map[string]any{"name": "hello"})
	f.AddRule("name", "substr")

	assert.Err(t, f.Filtering())
	assert.False(t, f.IsOK())

	// a complete rule is applied as before
	f2 := filter.New(map[string]any{"name": "hello"})
	f2.AddRule("name", "substr:1,2")
	assert.NoErr(t, f2.Filtering())
	assert.Eq(t, "el", f2.SafeVal("name"))
}
