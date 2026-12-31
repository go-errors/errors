package errors

import (
	"strings"
	"testing"
)

func TestWrapPrefixPreservesParsedStack(t *testing.T) {
	const output = "panic: boom\n\ngoroutine 1 [running]:\nmain.run()\n\t/example/main.go:12 +0x1\nmain.main()\n\t/example/main.go:6 +0x2\n"
	parsed, err := ParsePanic(output)
	if err != nil {
		t.Fatal(err)
	}
	want := parsed.Stack()
	if !strings.Contains(string(want), "/example/main.go:12") || !strings.Contains(string(want), "/example/main.go:6") {
		t.Fatalf("fixture did not preserve panic frames: %q", want)
	}
	wrapped := WrapPrefix(parsed, "worker", 0)
	for _, prefix := range []string{"worker", "service: worker"} {
		if got := wrapped.Error(); got != prefix+": boom" {
			t.Fatalf("Error() = %q, want %q", got, prefix+": boom")
		}
		if got := wrapped.Stack(); string(got) != string(want) {
			t.Fatalf("Stack() after %s = %q; want %q", prefix, got, want)
		}
		wrapped = WrapPrefix(wrapped, "service", 0)
	}
	if parsed.Error() != "boom" || string(parsed.Stack()) != string(want) {
		t.Fatal("WrapPrefix changed the original parsed error")
	}
	wrapped.StackFrames()[0].LineNumber = 99
	if string(parsed.Stack()) != string(want) {
		t.Fatal("wrapped and original errors share mutable stack frames")
	}
}
