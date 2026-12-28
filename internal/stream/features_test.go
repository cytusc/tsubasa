// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
package stream

import "testing"

func TestFeatureIsolation(t *testing.T) {
	for raw, want := range map[string]features{
		"":                         {true, true, true, true, true, true},
		"yield, history":           {true, true, false, true, false, true},
		"guard,credit,interactive": {false, false, true, false, true, true},
		"adaptive-fec":             {true, true, true, true, true, false},
		"all":                      {},
	} {
		if got, err := parseFeatures(raw); err != nil || got != want {
			t.Fatalf("%s: %v %v", raw, got, err)
		}
	}
	if _, err := parseFeatures("typo"); err == nil {
		t.Fatal("unknown option accepted")
	}
}
