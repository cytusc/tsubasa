// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
package stream

import (
	"testing"
	"time"

	"github.com/AFK-in-RL/tsubasa/internal/cc"
)

func TestInteractiveHistoryFollowsFirstBulk(t *testing.T) {
	a, b := cc.New(), cc.New()
	active := a
	c := newConn(Config{Paths: func(room []Path) ([]Path, int) { return OnePath(active)(room) }, Resume: &cc.Resume{MinRTT: longPath, Bandwidth: 10e6}})
	c.offerHistory()
	active = b
	c.look()
	c.backlog = 1 << 20
	c.offerHistory()
	if a.View().Resume != "" || b.View().Resume != "waiting" || c.history != nil {
		t.Fatal(a.View().Resume, b.View().Resume)
	}
	active = a
	c.look()
	c.offerHistory()
	if a.View().Resume != "" {
		t.Fatal("jump reused")
	}
}

func TestInteractiveCompetesWithBulk(t *testing.T) {
	c := newConn(Config{})
	bulk, short := newStream(c, 1, "", false), newStream(c, 3, "", false)
	bulk.sendQ.push(make([]byte, 512<<10))
	short.sendQ.push(make([]byte, 4096))
	c.streams = map[uint64]*Stream{1: bulk, 3: short}
	c.queueWindowUpdates(time.Now())
	if c.reply != short {
		t.Fatal("missed short response")
	}
	c.pv.Window = 10000
	st := &stripe{ahead: true, k: 3, fly: 3}
	if !c.mayYield(st, 1200) || c.mayYield(st, 12000) {
		t.Fatal("window not respected")
	}
	st.fly--
	if c.mayYield(st, 1200) {
		t.Fatal("known hole deferred")
	}
	st.fly++
	st.tail = true
	if c.mayYield(st, 1200) {
		t.Fatal("tail deferred")
	}
	c.pn = 2
	c.fill(nil, 1200, nil)
	if short.sendNext == 0 || bulk.sendNext != 0 {
		t.Fatal("unexpected first packet")
	}
	c.queueWindowUpdates(time.Now())
	if c.reply != nil {
		t.Fatal("priority not bounded")
	}
}
