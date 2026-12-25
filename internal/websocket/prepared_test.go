// Copyright 2017 The Gorilla WebSocket Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package websocket

import (
	"bytes"
	"compress/flate"
	"testing"
)

var preparedMessageTests = []struct {
	messageType            int
	isServer               bool
	enableWriteCompression bool
	compressionLevel       int
}{
	// Server
	{TextMessage, true, false, flate.BestSpeed},
	{TextMessage, true, true, flate.BestSpeed},
	{TextMessage, true, true, flate.BestCompression},
	{PingMessage, true, false, flate.BestSpeed},
	{PingMessage, true, true, flate.BestSpeed},

	// Client
	{TextMessage, false, false, flate.BestSpeed},
	{TextMessage, false, true, flate.BestSpeed},
	{TextMessage, false, true, flate.BestCompression},
	{PingMessage, false, false, flate.BestSpeed},
	{PingMessage, false, true, flate.BestSpeed},
}

func TestPreparedMessage(t *testing.T) {
	for _, tt := range preparedMessageTests {
		var data = []byte("this is a test")
		var buf bytes.Buffer
		c := newTestConn(nil, &buf, tt.isServer)
		if tt.enableWriteCompression {
			c.newCompressionWriter = compressNoContextTakeover
		}
		c.SetCompressionLevel(tt.compressionLevel)

		if err := c.WriteMessage(tt.messageType, data); err != nil {
			t.Fatal(err)
		}
		want := normalizeShortFrame(t, buf.Bytes())

		pm, err := NewPreparedMessage(tt.messageType, data)
		if err != nil {
			t.Fatal(err)
		}

		// Scribble on data to ensure that NewPreparedMessage takes a snapshot.
		copy(data, "hello world")

		buf.Reset()
		if err := c.WritePreparedMessage(pm); err != nil {
			t.Fatal(err)
		}
		got := normalizeShortFrame(t, buf.Bytes())

		if !bytes.Equal(got, want) {
			t.Errorf("write message != prepared message for %+v", tt)
		}
	}
}

// Compare decoded short frames rather than relying on rand.Seed, which is a
// no-op by default in recent Go versions. The wire mask may differ per frame.
func normalizeShortFrame(t *testing.T, frame []byte) []byte {
	t.Helper()
	b := append([]byte(nil), frame...)
	if len(b) < 2 || b[1]&0x7f >= 126 {
		t.Fatalf("expected short frame, got %x", b)
	}
	if b[1]&0x80 == 0 {
		return b
	}
	if len(b) < 6 {
		t.Fatalf("short masked frame: %x", b)
	}
	key := append([]byte(nil), b[2:6]...)
	for i := 6; i < len(b); i++ {
		b[i] ^= key[(i-6)%4]
	}
	copy(b[2:6], []byte{0, 0, 0, 0})
	return b
}
