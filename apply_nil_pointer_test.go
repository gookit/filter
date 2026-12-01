package filter_test

import (
	"testing"

	"github.com/gookit/filter"
	"github.com/gookit/goutil/x/assert"
)

// a nil *string used to be dereferenced and panicked. it is an invalid string input,
// so it must return the same error as an untyped nil.
func TestApply_nilStringPointer(t *testing.T) {
	var name *string

	for _, filterName := range []string{
		"trim", "lower", "upper", "snake", "camel", "url_decode", "escapeJS", "escapeHTML", "substr",
	} {
		val, err := filter.Apply(filterName, name, nil)
		assert.Err(t, err, "name %s", filterName)
		assert.Nil(t, val, "name %s", filterName)
	}

	// an untyped nil keeps its error
	_, err := filter.Apply("trim", nil, nil)
	assert.Err(t, err)

	// valid string pointers still work, including a pointer to an empty string
	str := "  AbC  "
	got, err := filter.Apply("trim", &str, nil)
	assert.NoErr(t, err)
	assert.Eq(t, "AbC", got)

	empty := ""
	got, err = filter.Apply("trim", &empty, nil)
	assert.NoErr(t, err)
	assert.Eq(t, "", got)

	// the same through a filtering rule, a form field can hold a nil *string
	f := filter.New(map[string]any{"name": name})
	f.AddRule("name", "trim")
	assert.Err(t, f.Filtering())
}
