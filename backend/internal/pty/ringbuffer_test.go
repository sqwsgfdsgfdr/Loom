package pty

import (
	"bytes"
	"testing"
)

func TestRingBufferNormalWriteAndSnapshot(t *testing.T) {
	rb := NewRingBuffer(16)
	rb.Write([]byte("hello "))
	rb.Write([]byte("loom"))

	if got := string(rb.Snapshot()); got != "hello loom" {
		t.Fatalf("expected 'hello loom', got %q", got)
	}
	if rb.Len() != 10 || rb.Cap() != 16 {
		t.Fatalf("unexpected len/cap: %d/%d", rb.Len(), rb.Cap())
	}
}

func TestRingBufferWrapAround(t *testing.T) {
	rb := NewRingBuffer(8)
	rb.Write([]byte("123456"))   // [123456..], head=6
	rb.Write([]byte("7890"))     // 绕圈覆盖最旧的 "12"，剩余 "34567890"
	rb.Write([]byte("ab"))       // 再次覆盖 "34"，剩余 "567890ab"

	if got := string(rb.Snapshot()); got != "567890ab" {
		t.Fatalf("expected '567890ab', got %q", got)
	}
	if rb.Len() != 8 {
		t.Fatalf("expected len=8, got %d", rb.Len())
	}
}

func TestRingBufferWriteLargerThanCapacity(t *testing.T) {
	rb := NewRingBuffer(5)
	rb.Write([]byte("old"))
	rb.Write([]byte("abcdefghijk"))

	if got := string(rb.Snapshot()); got != "ghijk" {
		t.Fatalf("expected tail 'ghijk', got %q", got)
	}
}

func TestRingBufferSnapshotIsolation(t *testing.T) {
	rb := NewRingBuffer(10)
	rb.Write([]byte("abcde"))

	snap := rb.Snapshot()
	snap[0] = 'Z'

	if !bytes.Equal(rb.Snapshot(), []byte("abcde")) {
		t.Fatalf("mutating snapshot corrupted internal buffer: %q", string(rb.Snapshot()))
	}
}
