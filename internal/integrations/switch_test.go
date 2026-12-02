package integrations

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestKillSwitchFollowsTheFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pause")
	sw := NewKillSwitch(path)
	if sw == nil {
		t.Fatal("switch is nil for a real path")
	}
	engaged, err := sw.Engaged()
	if err != nil || engaged {
		t.Fatalf("empty switch = %v, %v", engaged, err)
	}

	if err := os.WriteFile(path, []byte("paused"), 0o600); err != nil {
		t.Fatal(err)
	}
	// The cached answer is one second old at most; skip past it.
	now := time.Now()
	sw.now = func() time.Time { return now.Add(2 * time.Second) }
	if engaged, err := sw.Engaged(); err != nil || !engaged {
		t.Fatalf("engaged switch = %v, %v", engaged, err)
	}

	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	now = now.Add(4 * time.Second)
	if engaged, err := sw.Engaged(); err != nil || engaged {
		t.Fatalf("released switch = %v, %v", engaged, err)
	}
}

func TestKillSwitchFailsClosedWhenTheFilesystemFails(t *testing.T) {
	sw := &KillSwitch{path: "/proc/self/mem/definitely-not-a-file", now: time.Now}
	engaged, err := sw.Engaged()
	if !engaged || err == nil {
		t.Fatalf("unreadable switch = %v, %v; want engaged and an error", engaged, err)
	}
}

func TestKillSwitchForceAndRelease(t *testing.T) {
	sw := NewKillSwitch(filepath.Join(t.TempDir(), "pause"))
	sw.Force(true)
	if engaged, _ := sw.Engaged(); !engaged {
		t.Fatal("forced switch is not engaged")
	}
	sw.Force(false)
	if engaged, _ := sw.Engaged(); engaged {
		t.Fatal("forced switch is engaged after Force(false)")
	}
	sw.Release()
	if engaged, _ := sw.Engaged(); engaged {
		t.Fatal("released switch is still engaged without its file")
	}
}

func TestNilKillSwitchIsNeverEngaged(t *testing.T) {
	var sw *KillSwitch
	if engaged, err := sw.Engaged(); engaged || err != nil {
		t.Fatalf("nil switch = %v, %v", engaged, err)
	}
	if NewKillSwitch("") != nil {
		t.Fatal("an empty path produced a switch")
	}
}
