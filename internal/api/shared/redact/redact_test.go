package redact

import "testing"

func TestSecrets(t *testing.T) {
	in := "token=abc123 and also abc123 again; short=xy"
	got := Secrets(in, []string{"abc123", "xy", "", "  "})
	want := "token=*** and also *** again; short=***"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
	if Secrets("", []string{"x"}) != "" {
		t.Fatal("empty")
	}
	if Secrets("plain", nil) != "plain" {
		t.Fatal("nil secrets")
	}
	// Longer first: "supersecret" before "secret"
	got2 := Secrets("supersecret and secret", []string{"secret", "supersecret"})
	if got2 != "*** and ***" {
		t.Fatalf("overlap: %q", got2)
	}
}
