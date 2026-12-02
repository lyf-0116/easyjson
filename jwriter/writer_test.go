package jwriter

import "testing"

func TestBuildBytesErrorReleasesBuffer(t *testing.T) {
	w := &Writer{}
	w.String("partial")
	w.Error = errTest
	data, err := w.BuildBytes()
	if err != errTest {
		t.Fatalf("BuildBytes() error = %v; want %v", err, errTest)
	}
	if data != nil {
		t.Fatalf("BuildBytes() data = %v; want nil on error", data)
	}
	if w.Buffer.Size() != 0 {
		t.Fatalf("buffer Size() = %d; want 0 after error release", w.Buffer.Size())
	}
	if w.Buffer.Buf != nil {
		t.Fatal("buffer chunks were not released on the error path")
	}
}

func TestWriterReuseAfterError(t *testing.T) {
	w := &Writer{}
	w.String("first")
	w.Error = errTest

	if _, err := w.BuildBytes(); err != errTest {
		t.Fatalf("BuildBytes() error = %v; want %v", err, errTest)
	}

	// The next encoding round must not see the previous partial output.
	w.Error = nil
	w.String("second")
	data, err := w.BuildBytes()
	if err != nil {
		t.Fatalf("BuildBytes() error: %v", err)
	}
	if string(data) != `"second"` {
		t.Fatalf("BuildBytes() = %q; want %q", data, `"second"`)
	}
}

func TestWriterReuseAfterSuccess(t *testing.T) {
	w := &Writer{}
	w.String("first")
	data, err := w.BuildBytes()
	if err != nil {
		t.Fatalf("BuildBytes() error: %v", err)
	}
	if string(data) != `"first"` {
		t.Fatalf("BuildBytes() = %q; want %q", data, `"first"`)
	}

	w.String("second")
	data, err = w.BuildBytes()
	if err != nil {
		t.Fatalf("BuildBytes() error: %v", err)
	}
	if string(data) != `"second"` {
		t.Fatalf("BuildBytes() = %q; want %q", data, `"second"`)
	}
}

var errTest = &testError{}

type testError struct{}

func (*testError) Error() string {
	return "test error"
}
