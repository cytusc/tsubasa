// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
package stream

import (
	"bytes"
	"errors"
	"io"
	"testing"
	"time"
)

func TestAbortThenReuseUnderLoss(t *testing.T) {
	cl, sv, _, _ := pair(t, pathSpec{rate: 200e6 / 8, delay: 80 * time.Millisecond, loss: .01, queueLimit: 100 * time.Millisecond}, nil)
	open := func() (*Stream, *Stream) {
		s, err := cl.Open("reuse.test:80")
		if err != nil {
			t.Fatal(err)
		}
		s.CloseWrite()
		return s, accept(t, sv, 4*time.Second)
	}
	old, sender := open()
	done := make(chan error, 1)
	go func() {
		_, err := sender.Write(make([]byte, 24<<20))
		done <- err
	}()
	if _, err := io.ReadFull(old, make([]byte, 65536)); err != nil {
		t.Fatal(err)
	}
	old.Abort()
	next, reply := open()
	data := randomBytes(1 << 20)
	if _, err := reply.Write(data); err != nil {
		t.Fatal(err)
	}
	reply.CloseWrite()
	select {
	case err := <-done:
		if !errors.Is(err, ErrReset) {
			t.Fatalf("blocked writer returned %v", err)
		}
	case <-time.After(4 * time.Second):
		t.Fatal("old writer blocked after cancellation")
	}
	got, err := io.ReadAll(next)
	if err != nil || !bytes.Equal(data, got) {
		t.Fatalf("reused connection read %d bytes, err=%v", len(got), err)
	}
}
