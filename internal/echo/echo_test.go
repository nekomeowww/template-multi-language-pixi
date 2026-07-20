package echo

import "testing"

func TestNewResponseTrimsOuterWhitespace(t *testing.T) {
	t.Parallel()

	response := NewResponse("  hello, world! \n")

	if got, want := response.GetMessage(), "hello, world!"; got != want {
		t.Fatalf("NewResponse() message = %q, want %q", got, want)
	}
}

func TestNewResponseAllowsEmptyMessage(t *testing.T) {
	t.Parallel()

	response := NewResponse("   \t\n")

	if got := response.GetMessage(); got != "" {
		t.Fatalf("NewResponse() message = %q, want empty message", got)
	}
}
