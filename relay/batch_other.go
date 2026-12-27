// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

//go:build !linux

package relay

import (
	rstream "github.com/AFK-in-RL/tsubasa/internal/stream"
	"net"
)

func (b *batchWriter) totals() rstream.BatchCounts { return rstream.BatchCounts{} }

// batchWriter is Linux's sendmmsg; elsewhere there is none and datagrams go
// one at a time.
type batchWriter struct{}

func newBatchWriter(packetWire) *batchWriter { return nil }

func (b *batchWriter) write([][]byte, []*net.UDPAddr, bool) error { return nil }

func (b *batchWriter) takeRefusal() error { return nil }
func (b *batchWriter) takeLong() int      { return 0 }
