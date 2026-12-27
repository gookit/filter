package filter_test

import (
	"testing"

	"github.com/gookit/filter"
	"github.com/gookit/goutil/x/assert"
)

// Bool used to assert the filtered value to bool, so a field that was not
// converted by the "bool" filter, eg only trimmed, panicked.
func TestFiltration_Bool_notBoolValue(t *testing.T) {
	f := filter.New(map[string]any{
		"yes":   " yes ",
		"off":   "off",
		"bad":   "not-a-bool",
		"num":   "1",
		"flag":  "true",
		"empty": "",
	})
	f.AddRule("yes,off,bad,empty", "trim")
	f.AddRule("num", "int")
	f.AddRule("flag", "bool")
	assert.NoErr(t, f.Filtering())

	// string values are parsed
	assert.True(t, f.Bool("yes"))
	assert.False(t, f.Bool("off"))
	assert.False(t, f.Bool("bad"))
	assert.False(t, f.Bool("empty"))

	// other types give false
	assert.False(t, f.Bool("num"))

	// bool values and missing keys are unchanged
	assert.True(t, f.Bool("flag"))
	assert.False(t, f.Bool("not-exist"))
}
