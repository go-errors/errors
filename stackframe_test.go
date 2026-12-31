package errors

import (
	"strings"
	"sync"
	"testing"
)

func errorFromInlineCandidate() *Error {
	return New("test")
}

func TestStackFramesMatchRuntimeCallers(t *testing.T) {
	err := errorFromInlineCandidate()
	pcs := err.Callers()
	got := err.StackFrames()
	want := callersToFrames(pcs)
	if len(got) != len(want) {
		t.Fatalf("got %d frames, runtime has %d", len(got), len(want))
	}
	for i, frame := range got {
		if frame.Package+"."+frame.Name != want[i].Function ||
			frame.File != want[i].File || frame.LineNumber != want[i].Line {
			t.Errorf("frame %d: got %s.%s (%s:%d), want %s (%s:%d)",
				i, frame.Package, frame.Name, frame.File, frame.LineNumber,
				want[i].Function, want[i].File, want[i].Line)
		}
		if frame.ProgramCounter != pcs[i] {
			t.Errorf("frame %d: got PC %#x, want %#x", i, frame.ProgramCounter, pcs[i])
		}
	}
}

func TestConcurrentStackFrames(t *testing.T) {
	err := New("shared")
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			frames := err.StackFrames()
			if len(frames) == 0 || frames[0].ProgramCounter != err.Callers()[0] {
				t.Error("incomplete stack frames")
			}
		}()
	}
	close(start)
	wg.Wait()
}

func TestErrorStackWithoutSource(t *testing.T) {
	const output = "panic: boom\n\ngoroutine 1 [running]:\nmain.run()\n\ttestdata/missing.go:12 +0x1\n"
	err, parseErr := ParsePanic(output)
	if parseErr != nil {
		t.Fatal(parseErr)
	}
	if stack := err.ErrorStack(); !strings.Contains(stack, "run: ???") {
		t.Fatalf("missing function name in stack without source: %q", stack)
	}
}
