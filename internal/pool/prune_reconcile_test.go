package pool

import (
	"os"
	"path/filepath"
	"testing"
)

// The removal preflight (upstream #227) and the ignored-file judgment (fork
// #15) are separate refusals that both run before anything is deregistered.
// A blocked tree is reported as such; once it is unblocked, an unseeded
// ignored file still keeps the slot; only a slot that passes both is pruned.
func TestPruneRemovalPreflightAndIgnoredFileJudgmentBothHold(t *testing.T) {
	repoDir, poolDir, sealed, clean := sealedSlot(t)
	admin := filepath.Join(sealed, ".git")

	result, err := Prune(repoDir, poolDir, false, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Skipped) != 1 || result.Skipped[0].Path != sealed || result.Skipped[0].Category != pruneSkipRemovalBlocked {
		t.Fatalf("expected a removal-blocked skip for %s, got %#v", sealed, result.Skipped)
	}
	if len(result.Pruned) != 1 || result.Pruned[0].Path != clean {
		t.Fatalf("expected only the clean slot pruned, got %#v", result.Pruned)
	}

	// Unblocked, the slot still holds sealed/r1/f: an ignored file that is not
	// in the authenticated seed inventory, so it is not provably regenerable.
	if err := os.Chmod(filepath.Join(sealed, "sealed", "r1"), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, dryRun := range []bool{true, false} {
		result, err = Prune(repoDir, poolDir, dryRun, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(result.Skipped) != 1 || result.Skipped[0].Path != sealed || result.Skipped[0].Category != PruneSkipIgnoredFiles {
			t.Fatalf("dryRun=%v: expected an unsafe-ignored-files skip for %s, got %#v", dryRun, sealed, result.Skipped)
		}
		if len(result.Candidates) != 0 || len(result.Pruned) != 0 {
			t.Fatalf("dryRun=%v: the slot must not be a candidate, got %#v", dryRun, result)
		}
		if _, err := os.Stat(admin); err != nil {
			t.Fatalf("dryRun=%v: slot marker lost: %v", dryRun, err)
		}
		if data, err := os.ReadFile(filepath.Join(sealed, "sealed", "r1", "f")); err != nil || string(data) != "sealed\n" {
			t.Fatalf("dryRun=%v: ignored file changed: %q, %v", dryRun, data, err)
		}
	}

	if err := os.RemoveAll(filepath.Join(sealed, "sealed")); err != nil {
		t.Fatal(err)
	}
	result, err = Prune(repoDir, poolDir, false, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Pruned) != 1 || result.Pruned[0].Path != sealed || len(result.Skipped) != 0 {
		t.Fatalf("expected the slot pruned once both checks pass, got %#v", result)
	}
}

// Prune deletes only the worktree and removes its slot parent only when that
// parent is empty, so files beside the worktree are never deleted. The
// removal preflight therefore walks the worktree, not its parent: a sealed
// directory beside the worktree must not block it, and must survive.
func TestPruneRemovalPreflightDoesNotWalkFilesBesideTheWorktree(t *testing.T) {
	skipWithoutPOSIXPermissions(t)
	repoDir, poolDir := setupRepo(t)
	slot, err := Acquire(repoDir, poolDir, 4, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := Release(poolDir, slot); err != nil {
		t.Fatal(err)
	}
	beside := filepath.Join(filepath.Dir(slot), "beside")
	sealDir(t, beside)

	for _, dryRun := range []bool{true, false} {
		result, err := Prune(repoDir, poolDir, dryRun, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(result.Skipped) != 0 {
			t.Fatalf("dryRun=%v: a sealed directory beside the worktree must not block it, got %#v", dryRun, result.Skipped)
		}
		got := result.Candidates
		if !dryRun {
			got = result.Pruned
		}
		if len(got) != 1 || got[0].Path != slot {
			t.Fatalf("dryRun=%v: expected %s listed, got %#v", dryRun, slot, result)
		}
	}
	if _, err := os.Stat(slot); !os.IsNotExist(err) {
		t.Fatalf("pruned worktree still exists: %v", err)
	}
	if data, err := os.ReadFile(filepath.Join(beside, "f")); err != nil || string(data) != "sealed\n" {
		t.Fatalf("file beside the worktree changed: %q, %v", data, err)
	}
}

// The preflight still judges the slot parent the worktree is unlinked from.
func TestPruneRemovalPreflightRequiresAccessToTheSlotParent(t *testing.T) {
	skipWithoutPOSIXPermissions(t)
	repoDir, poolDir := setupRepo(t)
	slot, err := Acquire(repoDir, poolDir, 4, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := Release(poolDir, slot); err != nil {
		t.Fatal(err)
	}
	parent := filepath.Dir(slot)
	if err := os.Chmod(parent, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(parent, 0o700) })

	result, err := Prune(repoDir, poolDir, false, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Skipped) != 1 || result.Skipped[0].Path != slot || result.Skipped[0].Category != pruneSkipRemovalBlocked {
		t.Fatalf("expected a removal-blocked skip for %s, got %#v", slot, result.Skipped)
	}
	if len(result.Pruned) != 0 {
		t.Fatalf("nothing may be pruned, got %#v", result.Pruned)
	}
	if _, err := os.Stat(filepath.Join(slot, ".git")); err != nil {
		t.Fatalf("slot marker lost: %v", err)
	}
}
