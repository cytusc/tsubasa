// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
package stream

import "github.com/AFK-in-RL/tsubasa/internal/cc"

// Give a remembered rate to the path used for the first substantial offer.
// During setup the steady path may still change. Never restart a measured
// path, retry a rejected jump or change the estimator's RTT checks.
func (c *Conn) offerHistory() {
	if c.history == nil || c.backlog <= uint64(cc.FirstWindow*max(c.pv.MSS, 1)) {
		return
	}
	if !c.pv.Filled && c.pv.Mode == "startup" && c.pv.Resume == "" {
		c.path.Resume(*c.history)
	}
	c.history = nil
}

// Called with s.mu held. Only compete with a simultaneous large transfer.
// Recheck flow credit in fillStream before consuming any bytes.
func (c *Conn) considerReply(s *Stream) {
	if c.reply != nil || c.cfg.Client || len(c.turn) < 2 || c.pn+1 < c.replyAfter {
		return
	}
	if s.sendNext < 16<<10 && s.finOff() <= 32<<10 && s.sendQ.len() > 0 && s.hasSendable(c.creditLeft()) {
		c.reply = s
	}
}

// Only predictive repairs may yield. Keep probes, tail exemptions and
// known holes ahead of all new data. No extra cwnd or pacing allowance.
func (c *Conn) mayYield(s *stripe, size int) bool {
	return c.reply != nil && s.ahead && !s.tail && s.poke == 0 && s.missing() == 0 &&
		c.probesDue == 0 && !c.pv.ProbeRTT && c.pv.InFlight+size+c.cfg.Overhead <= c.pv.Window
}
