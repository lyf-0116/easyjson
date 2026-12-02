package buffer

import (
	"bytes"
	"runtime"
	"testing"
)

func TestPoolSize(t *testing.T) {
	tests := []struct {
		size int
		want int
	}{
		{0, 0},
		{config.PooledSize - 1, 0},
		{config.PooledSize, config.PooledSize},
		// A capacity grown by append is rounded up to the next pool bucket.
		{config.PooledSize + 1, config.PooledSize * 2},
		{config.PooledSize*2 + 1, config.PooledSize * 4},
		{config.MaxSize, config.MaxSize},
		// Chunks larger than the biggest bucket are not pooled.
		{config.MaxSize * 2, 0},
	}

	for _, test := range tests {
		if got := poolSize(test.size); got != test.want {
			t.Errorf("poolSize(%d) = %d; want %d", test.size, got, test.want)
		}
	}
}

func TestGrownChunkIsPooled(t *testing.T) {
	var b Buffer

	// Grow the current chunk past its pooled capacity so that append
	// reallocates it to a capacity which is not a pool key.
	b.EnsureSpace(1)
	grown := make([]byte, config.PooledSize)
	for i := range grown {
		grown[i] = byte(i % 251)
	}
	b.AppendBytes(grown)
	wantSize := b.Size()

	data := b.BuildBytes()
	if len(data) != wantSize {
		t.Fatalf("BuildBytes() len = %d; want %d", len(data), wantSize)
	}
	if !bytes.Equal(data[len(data)-len(grown):], grown) {
		t.Fatal("BuildBytes() lost buffered data")
	}

	// A subsequent allocation must be able to reuse a pooled chunk instead
	// of always allocating a fresh one.
	var reuse Buffer
	reuse.EnsureSpace(1)
	reuse.AppendBytes(grown)
	if poolSize(cap(reuse.Buf)) == 0 {
		t.Fatalf("grown chunk cap = %d does not match any pool bucket", cap(reuse.Buf))
	}
	reuse.Release()
}

func TestReleaseResetsBuffer(t *testing.T) {
	var b Buffer
	for i := 0; i < 1000; i++ {
		b.AppendBytes([]byte("test"))
	}

	b.Release()

	if b.Buf != nil || b.toPool != nil || b.bufs != nil {
		t.Fatal("Release() did not reset the buffer state")
	}
	if b.Size() != 0 {
		t.Fatalf("Size() = %d; want 0 after Release", b.Size())
	}

	// A released buffer stays usable and starts with a clean chunk.
	b.AppendString("after")
	data := b.BuildBytes()
	if string(data) != "after" {
		t.Fatalf("BuildBytes() = %q; want %q", data, "after")
	}
}

func TestReleaseIsIdempotent(t *testing.T) {
	var b Buffer
	b.AppendBytes([]byte("test"))

	b.Release()
	b.Release()
}

func TestReleaseReturnsChunksToPool(t *testing.T) {
	var b Buffer
	for i := 0; i < 1000; i++ {
		b.AppendBytes([]byte("test"))
	}

	// Find a chunk large enough to be pooled.
	wantCap := 0
	for _, chunk := range b.bufs {
		if poolSize(cap(chunk)) != 0 {
			wantCap = cap(chunk)
			break
		}
	}
	if wantCap == 0 {
		t.Fatal("test setup produced no poolable chunks")
	}
	b.Release()
	runtime.GC()

	got := getBuf(wantCap)
	defer putBuf(got)
	if cap(got) != wantCap {
		t.Fatalf("reused chunk cap = %d; want %d", cap(got), wantCap)
	}
}

func TestBuildBytesMultiChunkReleasesCurrentChunk(t *testing.T) {
	var b Buffer
	for i := 0; i < 1000; i++ {
		b.AppendBytes([]byte("test"))
	}

	wantCap := cap(b.Buf)
	data := b.BuildBytes()
	runtime.GC()

	got := getBuf(wantCap)
	defer putBuf(got)
	if cap(got) != wantCap {
		t.Fatalf("current chunk not pooled: cap = %d; want %d", cap(got), wantCap)
	}
	if len(data) != 4000 {
		t.Fatalf("BuildBytes() len = %d; want 4000", len(data))
	}
}

func TestAppendByte(t *testing.T) {
	var b Buffer
	var want []byte

	for i := 0; i < 1000; i++ {
		b.AppendByte(1)
		b.AppendByte(2)
		want = append(want, 1, 2)
	}

	got := b.BuildBytes()
	if !bytes.Equal(got, want) {
		t.Errorf("BuildBytes() = %v; want %v", got, want)
	}
}

func TestAppendBytes(t *testing.T) {
	var b Buffer
	var want []byte

	for i := 0; i < 1000; i++ {
		b.AppendBytes([]byte{1, 2})
		want = append(want, 1, 2)
	}

	got := b.BuildBytes()
	if !bytes.Equal(got, want) {
		t.Errorf("BuildBytes() = %v; want %v", got, want)
	}
}

func TestAppendString(t *testing.T) {
	var b Buffer
	var want []byte

	s := "test"
	for i := 0; i < 1000; i++ {
		b.AppendString(s)
		want = append(want, s...)
	}

	got := b.BuildBytes()
	if !bytes.Equal(got, want) {
		t.Errorf("BuildBytes() = %v; want %v", got, want)
	}
}

func TestDumpTo(t *testing.T) {
	var b Buffer
	var want []byte

	s := "test"
	for i := 0; i < 1000; i++ {
		b.AppendBytes([]byte(s))
		want = append(want, s...)
	}

	out := &bytes.Buffer{}
	n, err := b.DumpTo(out)
	if err != nil {
		t.Errorf("DumpTo() error: %v", err)
	}

	got := out.Bytes()
	if !bytes.Equal(got, want) {
		t.Errorf("DumpTo(): got %v; want %v", got, want)
	}

	if n != len(want) {
		t.Errorf("DumpTo() = %v; want %v", n, len(want))
	}
}

func TestReadCloser(t *testing.T) {
	var b Buffer
	var want []byte

	s := "test"
	for i := 0; i < 1000; i++ {
		b.AppendBytes([]byte(s))
		want = append(want, s...)
	}

	out := &bytes.Buffer{}
	rc := b.ReadCloser()
	n, err := out.ReadFrom(rc)
	if err != nil {
		t.Errorf("ReadCloser() error: %v", err)
	}
	rc.Close() // Will always return nil

	got := out.Bytes()
	if !bytes.Equal(got, want) {
		t.Errorf("DumpTo(): got %v; want %v", got, want)
	}

	if n != int64(len(want)) {
		t.Errorf("DumpTo() = %v; want %v", n, len(want))
	}
}
