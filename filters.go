package filter

import (
	"net/url"
	"strings"

	"github.com/gookit/goutil/arrutil"
	"github.com/gookit/goutil/strutil"
)

var dontLimitType = map[string]uint8{
	"int":    1,
	"uint":   1,
	"int64":  1,
	"float":  1,
	"unique": 1,
	// list
	"trimStrings":   1,
	"stringsToInts": 1,
}

var filterAliases = map[string]string{
	"toInt":   "int",
	"toUint":  "uint",
	"toInt64": "int64",
	"toBool":  "bool",
	"camel":   "camelCase",
	"snake":   "snakeCase",
	"ltrim":   "trimLeft",
	"rtrim":   "trimRight",
	// --
	"lcFirst":      "lowerFirst",
	"ucFirst":      "upperFirst",
	"ucWord":       "upperWord",
	"distinct":     "unique",
	"trimList":     "trimStrings",
	"trim_list":    "trimStrings",
	"trim_strings": "trimStrings",
	"trimSpace":    "trim",
	"trim_space":   "trim",
	"uppercase":    "upper",
	"lowercase":    "lower",
	"escapeJs":     "escapeJS",
	"escape_js":    "escapeJS",
	"escapeHtml":   "escapeHTML",
	"escape_html":  "escapeHTML",
	"urlEncode":    "URLEncode",
	"url_encode":   "URLEncode",
	"encodeUrl":    "URLEncode",
	"encode_url":   "URLEncode",
	"urlDecode":    "URLDecode",
	"url_decode":   "URLDecode",
	"decodeUrl":    "URLDecode",
	"decode_url":   "URLDecode",
	// convert string
	"str2ints":  "strToInts",
	"str2arr":   "strToSlice",
	"str2list":  "strToSlice",
	"str2array": "strToSlice",
	"strToArr":  "strToSlice",
	"str2time":  "strToTime",
	// strings to ints
	"strings2ints": "stringsToInts",
}

// Name get real filter name.
func Name(name string) string {
	if rName, ok := filterAliases[name]; ok {
		return rName
	}
	return name
}

/*************************************************************
 * built in filters
 *************************************************************/

// Trim string
func Trim(s string, cutSet ...string) string {
	return strutil.Trim(s, cutSet...)
}

// TrimLeft char in the string.
func TrimLeft(s string, cutSet ...string) string {
	return strutil.TrimLeft(s, cutSet...)
}

// TrimRight char in the string.
func TrimRight(s string, cutSet ...string) string {
	return strutil.TrimRight(s, cutSet...)
}

// TrimStrings trim string slice item.
func TrimStrings(ss []string, cutSet ...string) []string {
	return arrutil.TrimStrings(ss, cutSet...)
}

// URLEncode encode url string.
func URLEncode(s string) string {
	end := len(s)
	if fragment := strings.IndexByte(s, '#'); fragment >= 0 {
		end = fragment
	}
	if pos := strings.IndexByte(s[:end], '?'); pos > -1 { // escape query data
		return s[0:pos+1] + url.QueryEscape(s[pos+1:end]) + s[end:]
	}
	return s
}

// URLDecode decode url string.
func URLDecode(s string) string {
	end := len(s)
	if fragment := strings.IndexByte(s, '#'); fragment >= 0 {
		end = fragment
	}
	if pos := strings.IndexByte(s[:end], '?'); pos > -1 { // un-escape query data
		qy, err := url.QueryUnescape(s[pos+1 : end])
		if err == nil {
			return s[0:pos+1] + qy + s[end:]
		}
	}
	return s
}

// Unique value in the given array, slice.
//
// The first occurrence of a value is kept and the others are dropped, so the
// result keeps the order of the input slice. A slice without duplicates is
// returned as is.
func Unique(val any) any {
	switch tv := val.(type) {
	case []int:
		return uniqueSlice(tv)
	case []int64:
		return uniqueSlice(tv)
	case []string:
		return uniqueSlice(tv)
	}

	return val
}

// smallUniqueN is the slice length up to which uniqueSlice compares values by
// scanning the kept ones instead of building a map. A map costs an allocation
// that a short slice rarely earns back.
const smallUniqueN = 16

// uniqueSlice keeps the first occurrence of every value and drops the others, so
// the result keeps the input order. The result is only allocated at the first
// duplicate: a slice without duplicates is returned as is, and a short one needs
// no map either.
func uniqueSlice[T comparable](s []T) []T {
	if len(s) < 2 {
		return s
	}

	useMap := len(s) > smallUniqueN
	var seen map[T]struct{}
	if useMap {
		seen = make(map[T]struct{}, len(s))
	}

	var out []T
	for i, v := range s {
		kept := s[:i]
		if out != nil {
			kept = out
		}

		var dup bool
		if useMap {
			_, dup = seen[v]
			seen[v] = struct{}{}
		} else {
			for _, keptVal := range kept {
				if keptVal == v {
					dup = true
					break
				}
			}
		}

		if dup {
			if out == nil { // first duplicate: copy the values kept so far
				out = make([]T, i, len(s))
				copy(out, s[:i])
			}
			continue
		}
		if out != nil {
			out = append(out, v)
		}
	}

	if out == nil { // no repeated value
		return s
	}
	return out
}

// Substr cut string.
//
// A negative pos is treated as 0, so the result starts at the beginning of the
// string instead of panicking with a slice bounds error.
func Substr(s string, pos, length int) string {
	if pos < 0 {
		pos = 0
	}
	return strutil.Substr(s, pos, length)
}

// Email filter, clear invalid chars.
func Email(s string) string {
	return strutil.FilterEmail(s)
}
