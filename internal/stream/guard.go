// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
package stream

import (
	"time"

	"github.com/AFK-in-RL/tsubasa/internal/cc"
)

// Rates here, like View.Pacing, are bytes/s. The guard is local to one
// Streams connection, downstream of the estimator and upstream of Reserve.
const (
	initialBudget = 160e6 / 8
	longPath      = 120 * time.Millisecond
)

type sendGuard struct {
	at                                    time.Time
	delivered, fated, lost, repairs, sent uint64
	budget, confirmed, candidate          float64
	clean                                 int
	released                              bool
}

func (g *sendGuard) baseline(now time.Time, v cc.View, repairs, sent uint64) {
	g.at, g.delivered, g.fated, g.lost, g.repairs, g.sent = now, v.Delivered, v.Fated, v.Lost, repairs, sent
}

// Observe at most once a round trip. Require two nonoverlapping intervals
// for growth; a single compressed report cannot raise the ceiling.
func (g *sendGuard) observe(now time.Time, v cc.View, repairs, sent uint64) {
	if g.at.IsZero() || v.Delivered < g.delivered || v.Fated < g.fated || v.Lost < g.lost {
		*g = sendGuard{budget: initialBudget}
		g.baseline(now, v, repairs, sent)
		return
	}
	dt := now.Sub(g.at)
	if dt < max(v.SRTT, longPath) {
		return
	}
	bytes, fates, lost := v.Delivered-g.delivered, v.Fated-g.fated, v.Lost-g.lost
	repaired, wire := repairs-g.repairs, sent-g.sent
	g.baseline(now, v, repairs, sent)
	if dt > 3*v.SRTT || fates < 64 || wire < 64<<10 || v.ProbeRTT {
		g.clean, g.candidate = 0, 0
		return
	}
	rate := float64(bytes) / dt.Seconds()
	// Respond only to loss accompanied by significant repair work. The
	// estimator still handles ordinary random loss and congestion itself.
	if lost*20 >= fates && repaired*12 >= wire {
		g.budget = max(initialBudget/2, min(g.budget*.8, max(rate*1.1, g.confirmed*.85)))
		g.confirmed = min(g.confirmed, g.budget)
		g.clean, g.candidate, g.released = 0, 0, false
		return
	}
	if lost*25 > fates || repaired*16 > wire || bytes < 64<<10 || v.LimitedUntil != 0 {
		g.clean, g.candidate = 0, 0
		return
	}
	g.clean++
	if g.candidate > 0 {
		g.confirmed = min(rate, g.candidate)
		if g.confirmed >= .8*g.budget {
			g.budget = min(g.budget*1.125, g.confirmed*1.3)
		}
		g.candidate = 0
	} else {
		g.candidate = rate
	}
	if g.clean >= 6 && v.Filled && v.Mode == "probe-bw" && g.confirmed > 0 && v.Bandwidth <= 1.25*g.confirmed {
		g.released = true
	}
}

// bulkLimit is an extra ceiling. Zero leaves pacing, cwnd and Reserve intact.
func (g *sendGuard) bulkLimit(v cc.View, wide bool) float64 {
	ceiling := g.limit(v)
	if !wide || ceiling == 0 || v.ProbeRTT || v.Overdriven || v.Knee != 0 ||
		v.MinRTT <= 0 || v.SRTT > v.MinRTT+30*time.Millisecond ||
		v.Queue > 30*time.Millisecond || v.Stood > 15*time.Millisecond {
		return ceiling
	}
	// Loss below capacity also generates FEC work. Do not count the two
	// as independent congestion signals when the path's own loss explains
	// what is seen at speed. A resume hint alone is not a fresh sample.
	if v.LossKnown && v.LossBelow >= .05 {
		if v.Fated >= 128 && v.LossAt <= v.LossBelow+.03 {
			return 0
		}
		return ceiling
	}
	if g.clean >= 2 && g.confirmed >= .8*ceiling && v.LimitedUntil == 0 {
		return min(2*ceiling, 1.55*g.confirmed)
	}
	return ceiling
}

func (g *sendGuard) limit(v cc.View) float64 {
	if g.budget == 0 {
		return 0
	}
	if g.released {
		if v.Bandwidth <= 1.5*g.confirmed {
			return 0
		}
		// A new peak needs fresh evidence, even after a stable cruise.
		g.released, g.clean, g.candidate = false, 0, 0
		g.budget = max(initialBudget/2, min(g.budget, 1.25*g.confirmed))
	}
	ceiling := g.budget
	if v.Mode == "startup" && g.confirmed > 0 {
		// Retain the original rapid start at low rates, then taper the gain.
		ceiling = min(ceiling, max(initialBudget/2, 1.55*g.confirmed))
	}
	return ceiling
}
