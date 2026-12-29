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

// substr must reject non-integer, empty, or out-of-range arguments instead of
// letting MustInt silently swallow conversion errors (for length, 0 slices to
// the end of the string, and floats are rounded).
func TestApply_substrInvalidArgs(t *testing.T) {
	for _, args := range [][]string{
		{"abc", "2"},
		{"1.5", "2"},
		{"", "2"},
		{"99999999999999999999999", "2"},
		{"1", "xyz"},
		{"1", "2.5"},
		{"1", ""},
		{"1", "99999999999999999999999"},
	} {
		val, err := filter.Apply("substr", "hello", args)
		assert.Err(t, err, "args %v", args)
		assert.Nil(t, val, "args %v", args)
	}

	// valid integer arguments still work, including whitespace, zero, and negatives
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{" 1 ", " 2 "}, "el"},
		{[]string{"-1", "2"}, "he"},
		{[]string{"1", "0"}, "ello"},
		{[]string{"1", "-1"}, "ell"},
	} {
		val, err := filter.Apply("substr", "hello", tc.args)
		assert.NoErr(t, err, "args %v", tc.args)
		assert.Eq(t, tc.want, val, "args %v", tc.args)
	}
}

func TestFiltration_substrInvalidArgs(t *testing.T) {
	for _, rule := range []string{"substr:abc,2", "substr:1,xyz", "substr:1.5,2"} {
		f := filter.New(map[string]any{"name": "hello"})
		f.AddRule("name", rule)

		assert.Err(t, f.Filtering(), "rule %s", rule)
		assert.False(t, f.IsOK(), "rule %s", rule)
		_, ok := f.Safe("name")
		assert.False(t, ok, "rule %s", rule)
	}

	f := filter.New(map[string]any{"name": "hello"})
	f.AddRule("name", "substr:1, 2")
	assert.NoErr(t, f.Filtering())
	assert.Eq(t, "el", f.SafeVal("name"))
}
