package filter

import "testing"

// TestURLFragmentAtPositionZero pins that a value whose fragment starts at
// index 0 is treated as fragment-only: there is no query part to escape or
// unescape, so the value comes back unchanged.
func TestURLFragmentAtPositionZero(t *testing.T) {
	encodeCases := []string{"#part?q=a b", "#part?q=a+b&x=1", "#?q=a b"}
	for _, in := range encodeCases {
		if got := URLEncode(in); got != in {
			t.Errorf("URLEncode(%q) = %q, want %q", in, got, in)
		}
	}

	decodeCases := []string{"#part?q%3Da+b", "#?q%3Da+b"}
	for _, in := range decodeCases {
		if got := URLDecode(in); got != in {
			t.Errorf("URLDecode(%q) = %q, want %q", in, got, in)
		}
	}
}
