package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestXrayGuard(t *testing.T) {
	dir := t.TempDir()
	if on, e := guardRequested(dir); on || e != nil {
		t.Fatal("absent flag")
	}
	path := filepath.Join(dir, "guard.enabled")
	if e := os.WriteFile(path, nil, 0600); e != nil {
		t.Fatal(e)
	}
	if on, e := guardRequested(dir); !on || e != nil {
		t.Fatal("missing guard")
	}
	if os.Remove(path) != nil || os.Mkdir(path, 0700) != nil {
		t.Fatal("fixture")
	}
	if _, e := guardRequested(dir); e == nil {
		t.Fatal("invalid flag accepted")
	}
	for _, tc := range []struct {
		on, fail bool
		want     string
	}{{false, false, "stop"}, {true, true, "enable stop"}, {true, false, "enable stop disable"}} {
		events := ""
		cleanup, e := protectSession(tc.on, resolvers[1], func(r resolver) (func(), error) {
			if r != resolvers[1] {
				t.Fatal("DNS mismatch")
			}
			events += "enable "
			if tc.fail {
				return nil, os.ErrPermission
			}
			return func() { events += " disable" }, nil
		}, func() { events += "stop" })
		if (e != nil) != tc.fail || (cleanup == nil) != tc.fail {
			t.Fatal("guard failure ignored")
		}
		if cleanup != nil {
			cleanup()
		}
		if events != tc.want {
			t.Fatal(events)
		}
	}
}
func TestXrayBadExclusions(t *testing.T) {
	dir := t.TempDir()
	if e := os.WriteFile(filepath.Join(dir, "direct.json"), []byte(`["relative.exe"]`), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := startDirect(dir); e == nil {
		t.Fatal("invalid proxy list accepted")
	}
}
