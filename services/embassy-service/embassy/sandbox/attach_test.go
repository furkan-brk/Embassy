package sandbox

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"io"
	"testing"
)

func newBufReader(b []byte) *bufio.Reader { return bufio.NewReader(bytes.NewReader(b)) }

// Docker attach stream demultiplexing.

func frame(stream byte, payload string) []byte {
	b := make([]byte, frameHeaderLen+len(payload))
	b[0] = stream
	binary.BigEndian.PutUint32(b[4:8], uint32(len(payload)))
	copy(b[frameHeaderLen:], payload)
	return b
}

func TestAttachConn_DemuxesStdoutAndDropsStderr(t *testing.T) {
	var raw bytes.Buffer
	raw.Write(frame(2, "npm WARN deprecated\n"))    // stderr — dropped
	raw.Write(frame(1, `{"jsonrpc":"2.0",`))        // stdout, split mid-JSON
	raw.Write(frame(2, "another warning\n"))        // stderr between halves
	raw.Write(frame(1, `"id":1,"result":{}}`+"\n")) // stdout remainder
	raw.Write(frame(1, ""))                         // zero-length frame

	a := &AttachConn{br: newBufReader(raw.Bytes())}
	got, err := io.ReadAll(a)
	if err != nil && err != io.EOF {
		t.Fatalf("read: %v", err)
	}
	want := `{"jsonrpc":"2.0","id":1,"result":{}}` + "\n"
	if string(got) != want {
		t.Fatalf("demuxed stdout = %q, want %q", got, want)
	}
}

func TestAttachConn_RejectsOversizedFrame(t *testing.T) {
	hdr := make([]byte, frameHeaderLen)
	hdr[0] = 1
	binary.BigEndian.PutUint32(hdr[4:8], maxFramePayload+1)
	a := &AttachConn{br: newBufReader(hdr)}
	if _, err := a.Read(make([]byte, 16)); err == nil {
		t.Fatal("an oversized frame header was accepted")
	}
}
