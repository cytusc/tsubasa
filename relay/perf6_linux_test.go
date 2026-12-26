//go:build linux

package relay

import (
	"bytes"
	rstream "github.com/AFK-in-RL/tsubasa/internal/stream"
	"net"
	"testing"
	"time"
)

func TestPerfBatchDelivery(t *testing.T) {
	if !rstream.Perf6 {
		t.Skip("run with TSU_PERF6=1")
	}
	addr := &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)}
	open := func() *net.UDPConn {
		c, err := net.ListenUDP("udp4", addr)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { c.Close() })
		return c
	}
	r, w := open(), open()
	dest := r.LocalAddr().(*net.UDPAddr)
	writer := newBatchWriter(w)
	var data [][]byte
	var addrs []*net.UDPAddr
	for i := 0; i < 33; i++ {
		size := 1300
		if i == 32 {
			size = 1120
		}
		data = append(data, bytes.Repeat([]byte{byte(i)}, size))
		addrs = append(addrs, dest)
	}
	for _, segment := range []bool{false, true} {
		writer.noGSO = !segment
		if err := writer.write(data, addrs, false); err != nil {
			t.Fatal(err)
		}
		t.Logf("GSO requested=%v fallback=%v messages=%d", segment, writer.noGSO, len(writer.msgs))
		if err := r.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
			t.Fatal(err)
		}
		var buf [1500]byte
		for i, want := range data {
			n, err := r.Read(buf[:])
			if err != nil || !bytes.Equal(buf[:n], want) {
				t.Fatalf("datagram %d size=%d error=%v", i, n, err)
			}
		}
	}

	got := writer.totals()
	t.Log(got)
	if got.Datagrams != 66 || got.LossBypass != 0 || got.Messages+got.Segments-got.Groups != 66 || (!writer.noGSO && got.Groups == 0) {
		t.Fatal(got)
	}
}
