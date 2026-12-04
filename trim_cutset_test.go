package filter

import (
	"testing"

	"github.com/gookit/goutil/x/assert"
)

// The cutSet parameter is variadic: every provided character set must be
// trimmed. TrimStrings and the strutil-backed filter dispatch already merge
// all cut sets, so the exported Trim/TrimLeft/TrimRight helpers must too.
func TestTrim_MultipleCutSets(t *testing.T) {
	is := assert.New(t)

	// only the first cut set ("_") is applied today, the leading "__" is not
	// removed so the result keeps the trailing "--".
	is.Eq("abc", Trim("__abc--", "_", "-"))

	// here the first cut set ("-") does not match the leading "__" at all.
	is.Eq("abc--", TrimLeft("__abc--", "-", "_"))

	// here the first cut set ("_") does not match the trailing "--" at all.
	is.Eq("__abc", TrimRight("__abc--", "_", "-"))

	// strutil-backed dispatch already merges the cut sets; keep them consistent.
	ret, err := Apply("trim", "__abc--", []string{"_", "-"})
	is.NoErr(err)
	is.Eq("abc", ret)
}
