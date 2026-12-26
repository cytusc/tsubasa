package stream

import (
	"testing"
	"time"
)

func TestPerf6Wait(t *testing.T) {
	c := newConn(Config{})
	now := time.Now()
	c.pv.Window = 10000
	c.nextSend = now.Add(5 * time.Millisecond)
	c.beginWait(now, time.Millisecond, true, 1200)
	c.meter.woke(now.Add(2*time.Millisecond), true)
	c.pv.Window = 0
	c.beginWait(now, time.Second, true, 1200)
	c.meter.woke(now.Add(3*time.Millisecond), false)
	c.meter.woke(now.Add(time.Second), false)
	if c.meter.WaitNS != [6]int64{0, 3000000, 2000000} || c.meter.Timers != 1 || c.meter.TimerLateNS != 1000000 {
		t.Fatal(c.meter)
	}
	c.beginWait(now, time.Second, false, 1200)
	if c.meter.reason != 0 {
		t.Fatal(c.meter)
	}
	s := &Stream{}
	s.sendQ.push([]byte{1})
	c.streams = map[uint64]*Stream{1: s}
	for credit, reason := range map[uint64]int{0: 3, 10: 4} {
		c.connPeerMax = credit
		c.beginWait(now, time.Second, false, 1200)
		if c.meter.reason != reason {
			t.Fatal(c.meter)
		}
	}
}
