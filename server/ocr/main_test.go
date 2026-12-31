package main

import "testing"

func TestRequireAuthToken(t *testing.T) {
	if err := requireAuthToken(""); err == nil {
		t.Fatal("empty token must be rejected")
	}
	if err := requireAuthToken("test-token"); err != nil {
		t.Fatalf("set token must be accepted: %v", err)
	}
}

func TestListenAddress(t *testing.T) {
	for env, want := range map[string]string{"": defaultPort, "6000": ":6000"} {
		if got := listenAddress(env); got != want {
			t.Errorf("listenAddress(%q) = %q, want %q", env, got, want)
		}
	}
}
