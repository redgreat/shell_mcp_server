package mcp

import (
	"testing"
	"time"
)

func TestSessionManagerBindsAccessKey(t *testing.T) {
	mgr := NewSessionManager(time.Minute)
	callerA := &CallerContext{AccessKeyID: 10, ClientIP: "127.0.0.1"}
	callerB := &CallerContext{AccessKeyID: 20, ClientIP: "127.0.0.1"}

	s := mgr.Create(callerA, true)
	if _, err := mgr.Validate(s.ID, 10); err != nil {
		t.Fatalf("expected owner access key 10 to validate, got err: %v", err)
	}
	if _, err := mgr.Validate(s.ID, 20); err == nil {
		t.Fatalf("expected different access key 20 to be rejected")
	}

	sb := mgr.Create(callerB, false)
	if _, err := mgr.Validate(sb.ID, 20); err != nil {
		t.Fatalf("expected owner access key 20 to validate, got err: %v", err)
	}
}
