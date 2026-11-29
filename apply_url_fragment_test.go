package filter_test

import (
	"testing"

	"github.com/gookit/filter"
	"github.com/gookit/goutil/x/assert"
)

// the url helpers keep the fragment untouched, a filter rule goes through Apply so it
// must dispatch to them as well. else the '#' becomes part of the query and the
// escapes inside the fragment are decoded.
func TestApply_URLFragment(t *testing.T) {
	encoded := "https://example.com/?q%3Da+b#part+one"
	decoded := "https://example.com/?q=a b#part+one"

	for _, name := range []string{
		"URLDecode", "urlDecode", "url_decode", "decodeUrl", "decode_url",
	} {
		got, err := filter.Apply(name, encoded, nil)
		assert.NoErr(t, err, "name %s", name)
		assert.Eq(t, decoded, got, "name %s", name)
	}

	plain := "https://example.com/?q=a b#part+one"
	for _, name := range []string{
		"URLEncode", "urlEncode", "url_encode", "encodeUrl", "encode_url",
	} {
		got, err := filter.Apply(name, plain, nil)
		assert.NoErr(t, err, "name %s", name)
		// only the query is escaped, the fragment is kept as-is
		assert.Eq(t, encoded, got, "name %s", name)
	}

	// the same through a filtering rule
	f := filter.New(map[string]any{"link": encoded})
	f.AddRule("link", "url_decode")
	assert.NoErr(t, f.Filtering())
	assert.Eq(t, decoded, f.SafeVal("link"))

	// a url without a query is left alone
	got, err := filter.Apply("url_decode", "https://example.com/#frag+ment", nil)
	assert.NoErr(t, err)
	assert.Eq(t, "https://example.com/#frag+ment", got)
}
