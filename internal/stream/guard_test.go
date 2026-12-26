package stream

import (
	"testing"
	"time"

	"github.com/AFK-in-RL/tsubasa/internal/cc"
)

func TestGuardEvidence(t *testing.T) {
	var a, b sendGuard
	now := time.Unix(10, 0)
	v := cc.View{Mode: "startup", SRTT: 250 * time.Millisecond}
	a.observe(now, v, 0, 0)
	b.observe(now, v, 0, 0)
	var repairs, sent uint64
	step := func(bytes, lost, repair uint64) {
		now = now.Add(v.SRTT)
		v.Delivered += bytes
		v.Fated += 4000
		v.Lost += lost
		sent += 5000000
		repairs += repair
		a.observe(now, v, repairs, sent)
	}
	step(40000000, 0, 0)
	if a.limit(v) != initialBudget {
		t.Fatal("isolated spike grew budget")
	}
	step(1000000, 0, 0)
	if a.limit(v) != initialBudget/2 {
		t.Fatal("startup did not taper", a)
	}
	v.Filled, v.Mode, v.Bandwidth = true, "probe-bw", initialBudget
	for i := 0; i < 4; i++ {
		step(5000000, 0, 0)
	}
	if a.budget <= initialBudget || a.limit(v) != 0 || b.limit(v) != initialBudget {
		t.Fatal("release or isolation", a, b)
	}
	v.Bandwidth = 3 * initialBudget
	if a.limit(v) == 0 {
		t.Fatal("unverified peak after release")
	}
	before := a.budget
	step(5000000, 400, 0)
	step(5000000, 0, 900000)
	if a.budget != before {
		t.Fatal("one signal alone caused backoff")
	}
	step(2500000, 400, 900000)
	if a.budget >= before || a.released {
		t.Fatal("no backoff under repair pressure")
	}
	v.Delivered = 0
	a.observe(now, v, repairs, sent)
	if a.budget != initialBudget || a.confirmed != 0 {
		t.Fatal("old path measurements carried over")
	}
}

func TestGuardLossBelowCapacity(t *testing.T) {
	g := sendGuard{budget: initialBudget / 2}
	v := cc.View{MinRTT: longPath, SRTT: longPath, Fated: 512, LossKnown: true, LossBelow: .16, LossAt: .17}
	if g.bulkLimit(v, true) != 0 || g.bulkLimit(v, false) != g.budget {
		t.Fatal("baseline loss should only release a wide peer")
	}
	for _, change := range []func(*cc.View){
		func(p *cc.View) { p.LossKnown = false },
		func(p *cc.View) { p.LossAt = .21 },
		func(p *cc.View) { p.Fated = 127 },
		func(p *cc.View) { p.Overdriven = true },
		func(p *cc.View) { p.Knee = 1 },
		func(p *cc.View) { p.Queue = 31 * time.Millisecond },
		func(p *cc.View) { p.Stood = 16 * time.Millisecond },
		func(p *cc.View) { p.SRTT += 31 * time.Millisecond },
		func(p *cc.View) { p.ProbeRTT = true },
	} {
		p := v
		change(&p)
		if g.bulkLimit(p, true) != g.budget {
			t.Fatalf("missing fallback with %+v", p)
		}
	}
}

func TestGuardBulkLimit(t *testing.T) {
	g := sendGuard{budget: initialBudget, confirmed: initialBudget, clean: 2}
	v := cc.View{MinRTT: longPath, SRTT: longPath}
	if g.bulkLimit(v, true) != 1.55*initialBudget || g.bulkLimit(v, false) != initialBudget {
		t.Fatal("unexpected ceiling for a wide or narrow peer")
	}
	for _, change := range []func(*cc.View){
		func(p *cc.View) { p.SRTT += 31 * time.Millisecond },
		func(p *cc.View) { p.Queue = 31 * time.Millisecond },
		func(p *cc.View) { p.Stood = 16 * time.Millisecond },
		func(p *cc.View) { p.MinRTT = 0 },
		func(p *cc.View) { p.ProbeRTT = true },
		func(p *cc.View) { p.LimitedUntil = 1 },
	} {
		p := v
		change(&p)
		if g.bulkLimit(p, true) != initialBudget {
			t.Fatalf("unsafe increase with %+v", p)
		}
	}
	g.clean = 1
	if g.bulkLimit(v, true) != initialBudget {
		t.Fatal("unconfirmed delivery")
	}
}

func TestGuardWindowAndReset(t *testing.T) {
	c := newConn(Config{Client: true})
	c.pv.SRTT = longPath
	s := newStream(c, 1, "", true)
	c.streams = map[uint64]*Stream{1: s}
	now := time.Now()
	s.consumed, s.recvHigh, s.recvNext = 512<<10, 512<<10, 512<<10
	c.connRecvd = s.consumed
	c.queueWindowUpdates(now)
	if s.said != s.consumed || len(c.ctrl) != 1 || s.recvMax > s.consumed+c.cfg.StreamWindow {
		t.Fatal("no timely bounded credit")
	}
	c.queueWindowUpdates(now)
	if len(c.ctrl) != 1 {
		t.Fatal("idle stream renewed credit")
	}
	s.sendQ.push([]byte("queued"))
	s.Abort()
	c.queueWindowUpdates(now)
	if !s.resetSent || s.sendQ.len() != 0 || c.ctrl[len(c.ctrl)-1].typ != fReset {
		t.Fatal("abort failed to release queued bytes or notify peer")
	}
}
