// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
package stream

import (
	"fmt"
	"os"
	"strings"
)

// Process-wide and immutable after init. No environment reads on the send path.
type features struct {
	guard, interactive, yield, earlyCredit, deferredHistory, adaptiveFEC bool
}

func parseFeatures(disabled string) (features, error) {
	f := features{true, true, true, true, true, true}
	for _, name := range strings.Split(disabled, ",") {
		switch strings.TrimSpace(name) {
		case "":
		case "guard":
			f.guard = false
		case "interactive":
			f.interactive = false
		case "yield":
			f.yield = false
		case "credit":
			f.earlyCredit = false
		case "history":
			f.deferredHistory = false
		case "adaptive-fec":
			f.adaptiveFEC = false
		case "all":
			f = features{}
		default:
			return features{}, fmt.Errorf("unknown TSU_DISABLE feature %q", name)
		}
	}
	return f, nil
}

var enabled = func() features {
	f, err := parseFeatures(os.Getenv("TSU_DISABLE"))
	if err != nil {
		panic(err)
	}
	return f
}()
