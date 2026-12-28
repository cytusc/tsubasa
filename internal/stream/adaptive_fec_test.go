// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
package stream

import "testing"

func TestAdaptiveFEC(t *testing.T) {
	c := newConn(Config{})
	c.pv.MSS, c.pv.BDP = 1300, 1300*stripeMax
	// The scheduler may have moved on to a different lane.
	l := &lane{}
	l.pv.SRTT, l.pv.LossKnown, l.pv.LossBelow = longPath, true, .05
	l.pv.Fated, l.pv.Lost = 1024, 62
	l.loss.share, l.loss.seen = .05, lossSpan
	s := &stripe{on: l, compact: c.compactFEC(l)}
	want := stripeMax
	if enabled.adaptiveFEC {
		want = stripeMax / 2
	}
	if !l.lossyBulk() || c.stripeSize(s) != want {
		t.Fatal("unexpected limit on a confirmed lossy path")
	}
	for name, change := range map[string]func(*lane){
		"short RTT":       func(p *lane) { p.pv.SRTT-- },
		"unknown":         func(p *lane) { p.pv.LossKnown = false },
		"below capacity":  func(p *lane) { p.pv.LossBelow = .049 },
		"insufficient":    func(p *lane) { p.pv.Fated-- },
		"low cumulative":  func(p *lane) { p.pv.Lost-- },
		"recent recovery": func(p *lane) { p.loss.share = .049 },
		"recent reset":    func(p *lane) { p.loss.seen-- },
	} {
		p := *l
		change(&p)
		if p.lossyBulk() || c.stripeSize(&stripe{on: &p, compact: c.compactFEC(&p)}) != stripeMax {
			t.Error(name)
		}
	}
	c.cfg.Client = true
	if c.compactFEC(l) {
		t.Fatal("client changed")
	}
	c.cfg.Client = false
	c.pv.BDP = 1300 * 96
	if c.stripeSize(s) != 96 || c.stripeSize(&stripe{on: l, brief: true}) != stripeMax {
		t.Fatal("BDP or brief stripe changed")
	}
	c.pv.BDP = 0
	if c.stripeSize(s) != stripeMin {
		t.Fatal("lost stripe minimum")
	}
}

func TestAdaptiveFECRecovery(t *testing.T) {
	c := newConn(Config{})
	l := c.lane
	l.pv.MSS, l.pv.BDP = 1300, 1300*stripeMax
	l.pv.SRTT, l.pv.LossKnown, l.pv.LossBelow = longPath, true, .12
	l.pv.Fated, l.pv.Lost = 10000, 1200
	l.loss.fates(1024, 120)
	if !l.lossyBulk() {
		t.Fatal("did not detect sustained loss")
	}
	c.stripeAdd(nil, &sentPacket{pn: 1}, nil, 0, true, false)
	first := c.open
	if first.compact != enabled.adaptiveFEC {
		t.Fatal("unexpected decision at stripe creation")
	}
	// The cumulative counters and baseline can still reflect the old path.
	l.loss.fates(1024, 0)
	if l.lossyBulk() {
		t.Fatal("recovered path still limited")
	}
	if first.compact != enabled.adaptiveFEC {
		t.Fatal("changed an open stripe")
	}
	c.stripeAdd(nil, &sentPacket{pn: 2}, nil, 0, true, false)
	if c.open.compact || c.stripeSize(c.open) != stripeMax {
		t.Fatal("new stripe did not recover")
	}
}
