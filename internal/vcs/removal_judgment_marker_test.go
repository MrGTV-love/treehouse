package vcs

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// An orphan's registration is gone, so its .git marker always fails
// registration validation. The orphan removal judgment must still run for it
// instead of reading the failed validation as "not a Git slot" and allowing
// removal of files nothing can be compared with.
func TestRequireOrphanRemovalAllowedJudgesUnregisteredGitMarker(t *testing.T) {
	isolateUserConfig(t)
	slot := filepath.Join(t.TempDir(), "slot")
	if err := os.MkdirAll(slot, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(slot, ".git"), []byte("gitdir: /nonexistent/treehouse-test-gitdir\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(slot, ".env.local"), []byte("unique secret\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := WorktreeBackendNameChecked(slot); err == nil {
		t.Fatal("test setup: the orphan marker must fail registration validation")
	}
	err := RequireOrphanRemovalAllowed(slot)
	var refusal *IgnoredPathRefusal
	if !errors.As(err, &refusal) {
		t.Fatalf("orphan holding a file was not refused: %v", err)
	}

	empty := filepath.Join(t.TempDir(), "empty")
	if err := os.MkdirAll(empty, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(empty, ".git"), []byte("gitdir: /nonexistent/treehouse-test-gitdir\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := RequireOrphanRemovalAllowed(empty); err != nil {
		t.Fatalf("an orphan holding only its marker must stay removable: %v", err)
	}
}

// The clean-removal judgment fails closed on a marker it cannot verify.
func TestRequireCleanRemovalAllowedFailsClosedOnInvalidMarker(t *testing.T) {
	isolateUserConfig(t)
	slot := filepath.Join(t.TempDir(), "slot")
	if err := os.MkdirAll(slot, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(slot, ".git"), []byte("gitdir: /nonexistent/treehouse-test-gitdir\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := RequireCleanRemovalAllowed(t.TempDir(), t.TempDir(), slot, nil); err == nil {
		t.Fatal("an unverifiable marker must refuse removal")
	}
}
