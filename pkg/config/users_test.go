package config

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestWriteFileAtomic(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "test.json")

	if err := WriteFileAtomic(target, []byte(`{"ok":true}`), 0600); err != nil {
		t.Fatalf("WriteFileAtomic failed: %v", err)
	}
	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	if string(got) != `{"ok":true}` {
		t.Fatalf("unexpected content: %q", string(got))
	}
}

func TestUserSlotsAcquireSameIPMultiDevice(t *testing.T) {
	um := NewUserManager(filepath.Join(t.TempDir(), "users.json"), "", "")
	um.Save([]UserItem{{
		ID:             "u1",
		Username:       "family",
		Password:       "secret",
		MaxConnections: 2,
		Enabled:        true,
	}})

	_, cancel1 := context.WithCancel(context.Background())
	defer cancel1()
	_, cancel2 := context.WithCancel(context.Background())
	defer cancel2()
	_, cancel3 := context.WithCancel(context.Background())
	defer cancel3()

	slots := um.getUserSlots("family")

	s1, ok1 := slots.Acquire(2, "192.168.1.50", "101", "http://example.com/101.ts", cancel1)
	if !ok1 || s1 == nil {
		t.Fatalf("expected first slot to succeed")
	}

	s2, ok2 := slots.Acquire(2, "192.168.1.50", "102", "http://example.com/102.ts", cancel2)
	if !ok2 || s2 == nil {
		t.Fatalf("expected second slot on same IP (maxLimit=2) to succeed")
	}
	if s1.ID == s2.ID {
		t.Fatalf("expected distinct slot IDs, got %s", s1.ID)
	}

	// Third stream on same IP when maxLimit=2 should evict the oldest same-IP slot and succeed
	s3, ok3 := slots.Acquire(2, "192.168.1.50", "103", "http://example.com/103.ts", cancel3)
	if !ok3 || s3 == nil {
		t.Fatalf("expected third slot on same IP to evict oldest and succeed")
	}
	slots.Release(s2)
	slots.Release(s3)
}
