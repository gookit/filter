package filter_test

import (
	"testing"

	"github.com/gookit/filter"
	"github.com/gookit/goutil/x/assert"
)

// A mistyped filter name used to return the input unchanged with a nil
// error, so a rule like "trimm|lower" silently passed unfiltered data.
func TestApply_UnknownFilter(t *testing.T) {
	for _, name := range []string{"trimm", "unknownFilter", "", "TRIM"} {
		_, err := filter.Apply(name, "  hi  ", nil)
		assert.Err(t, err, "name %q", name)
	}

	// Known names and aliases still work.
	got, err := filter.Apply("trim", "  hi  ", nil)
	assert.NoErr(t, err)
	assert.Eq(t, "hi", got)

	got, err = filter.Apply("trimSpace", "  hi  ", nil)
	assert.NoErr(t, err)
	assert.Eq(t, "hi", got)
}

func TestFiltration_UnknownFilterRule(t *testing.T) {
	f := filter.New(map[string]any{"name": "  Alice  "})
	f.AddRule("name", "trimm|lower")
	assert.Err(t, f.Filtering())
}
