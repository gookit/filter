package filter

import "testing"

func TestResetRulesReleasesReferences(t *testing.T) {
	for name, reset := range map[string]func(*Filtration){
		"ResetRules": (*Filtration).ResetRules,
		"Clear":      (*Filtration).Clear,
	} {
		t.Run(name, func(t *testing.T) {
			f := New(nil)
			f.AddRule("old", "trim").SetDefaultVal(" old ")
			original := *f
			reset(f)
			if cap(f.filterRules) != 0 {
				t.Error("reset retained the rule backing array")
			}

			// Rebuilding the rule list must not overwrite the original's rules.
			f.AddRule("new", "trim").SetDefaultVal(" new ")
			if err := original.Filtering(); err != nil {
				t.Fatal(err)
			}
			if got := original.SafeVal("old"); got != "old" {
				t.Fatalf("original rule returned %v, want old", got)
			}
		})
	}
}
