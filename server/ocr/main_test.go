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
