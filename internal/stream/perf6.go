// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
package stream

import (
	"encoding/json"
	"os"
	"sync/atomic"
	"time"
)

// Only the connection loop touches these counters. No address, key or payload is logged.
var Perf6 = os.Getenv("TSU_PERF6") == "1"
var sampleID atomic.Uint64

type BatchCounts struct {
	Messages, Datagrams, Groups, Segments, Refusals, LossBypass uint64
}

type meter struct {
	ID                               uint64
	WaitNS                           [6]int64 // idle, cwnd, pacing, connection credit, stream credit, other
	TimerLateNS, Timers, RepairBytes uint64
	started, since, deadline, last   time.Time
	reason                           int
}

func (c *Conn) beginWait(now time.Time, d time.Duration, want bool, mp int) {
	m := &c.meter
	if m.ID == 0 {
		m.ID = sampleID.Add(1)
		m.started = now
		m.last = now
	}
	m.since, m.deadline = now, now.Add(d)
	switch {
	case mp < minPacketBytes:
		m.reason = 5
	case !want && !c.hasUnsent():
		m.reason = 0
	case !want && c.creditLeft() == 0:
		m.reason = 3
	case !want:
		m.reason = 4
	case !c.windowOpen(mp):
		m.reason = 1
	case !c.paceMaySend(now):
		m.reason = 2
	default:
		m.reason = 5
	}
}

func (m *meter) woke(now time.Time, timer bool) {
	if m.since.IsZero() {
		return
	}
	m.WaitNS[m.reason] += now.Sub(m.since).Nanoseconds()
	if timer {
		m.Timers++
		if now.After(m.deadline) {
			m.TimerLateNS += uint64(now.Sub(m.deadline))
		}
	}
	m.since = time.Time{}
}

func (c *Conn) sample(now time.Time) {
	m := &c.meter
	if m.ID == 0 || now.Sub(m.last) < time.Second {
		return
	}
	m.last = now
	var batch BatchCounts
	if c.cfg.BatchStats != nil {
		batch = c.cfg.BatchStats()
	}
	st := c.Stats()
	line, err := json.Marshal(struct {
		meter
		BatchCounts
		ElapsedMS                int64
		PayloadBytes             uint64
		State                    Stats
		CeilingBps, ConfirmedBps float64
		Released                 bool
	}{*m, batch, now.Sub(m.started).Milliseconds(), c.connSent, st, c.ceiling * 8, c.guard.confirmed * 8, c.guard.released})
	if err == nil {
		c.cfg.Logf("perf6 %s", line)
	}
}
