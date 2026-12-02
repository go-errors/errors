package errors

import (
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
