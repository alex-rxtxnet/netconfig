package githistory

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/object"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestRepositoryCommands(t *testing.T) {
	root := t.TempDir()
	if _, err := git.PlainInit(root, false); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{
		"dev/z.txt": "z\n", "dev/a.txt": "a\n", "dev/a.parsed.json": "{}\n",
		"dev/readme.md": "ignored\n", "other/config.txt": "other\n",
	} {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0640); err != nil {
			t.Fatal(err)
		}
	}
	repo := New(root)
	if _, err := repo.Commit(t.Context(), "snapshots"); err != nil {
		t.Fatal(err)
	}
	commands, err := repo.Commands(t.Context(), "dev")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(commands, []string{"a", "z"}) {
		t.Fatalf("commands=%v", commands)
	}
	commands, err = repo.Commands(t.Context(), "missing")
	if err != nil || len(commands) != 0 {
		t.Fatalf("missing=%v err=%v", commands, err)
	}
	if _, err = repo.Commands(t.Context(), "../dev"); err == nil {
		t.Fatal("expected unsafe device error")
	}
}

func TestRepositoryVersionsAndDiff(t *testing.T) {
	root := t.TempDir()
	gitRepo, err := git.PlainInit(root, false)
	if err != nil {
		t.Fatal(err)
	}
	worktree, _ := gitRepo.Worktree()
	path := filepath.Join(root, "dev", "config.txt")
	if err := os.MkdirAll(filepath.Dir(path), 0750); err != nil {
		t.Fatal(err)
	}
	var hashes []string
	for _, content := range []string{"one\n", "two\n"} {
		if err := os.WriteFile(path, []byte(content), 0640); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, "dev", "resource.txt"), []byte(content), 0640); err != nil {
			t.Fatal(err)
		}
		if _, err := worktree.Add("dev"); err != nil {
			t.Fatal(err)
		}
		hash, err := worktree.Commit("snapshot", &git.CommitOptions{Author: &object.Signature{Name: "Test", Email: "test@example.invalid", When: time.Now()}})
		if err != nil {
			t.Fatal(err)
		}
		hashes = append(hashes, hash.String())
	}
	repo := New(root)
	versions, err := repo.Versions(t.Context(), "dev", "config")
	if err != nil || len(versions) != 2 {
		t.Fatalf("versions=%d err=%v", len(versions), err)
	}
	diff, err := repo.Diff(t.Context(), hashes[0], hashes[1], "dev/config.txt")
	if err != nil {
		t.Fatal(err)
	}
	if diff == "" {
		t.Fatal("expected diff")
	}
	if strings.Contains(diff, "resource.txt") {
		t.Fatalf("diff includes unrelated file: %s", diff)
	}
	content, err := repo.ContentAt(t.Context(), hashes[0], "dev", "config")
	if err != nil || string(content) != "one\n" {
		t.Fatalf("content=%q err=%v", content, err)
	}
	if _, err := repo.Commit(t.Context(), "no changes"); !errors.Is(err, ErrNoChanges) {
		t.Fatalf("expected no changes, got %v", err)
	}
}

func TestParsedAtAndMissing(t *testing.T) {
	root := t.TempDir()
	gitRepo, err := git.PlainInit(root, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "dev-1"), 0750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "dev-1", "ports.txt"), []byte("eth1 up\n"), 0640); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "dev-1", "ports.parsed.json"), []byte("{\"status\":\"success\",\"rows\":[]}\n"), 0640); err != nil {
		t.Fatal(err)
	}
	repo := New(root)
	hash, err := repo.Commit(t.Context(), "parsed snapshot")
	if err != nil {
		t.Fatal(err)
	}
	content, err := repo.ParsedAt(t.Context(), hash, "dev-1", "ports")
	if err != nil || !strings.Contains(string(content), `"rows"`) {
		t.Fatalf("%q %v", content, err)
	}
	_, err = repo.ParsedAt(t.Context(), hash, "dev-1", "missing")
	if !errors.Is(err, ErrParsedNotFound) {
		t.Fatalf("%v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "dev-1", "ports.parsed.json"), []byte("{\"status\":\"success\",\"rows\":[{\"port\":\"eth1\"}]}\n"), 0640); err != nil {
		t.Fatal(err)
	}
	parsedOnly, err := repo.Commit(t.Context(), "parsed-only change")
	if err != nil {
		t.Fatal(err)
	}
	versions, err := repo.Versions(t.Context(), "dev-1", "ports")
	if err != nil || len(versions) != 2 || versions[0].ID != parsedOnly {
		t.Fatalf("parsed-only version missing: %#v, %v", versions, err)
	}
	raw, err := repo.ContentAt(t.Context(), parsedOnly, "dev-1", "ports")
	if err != nil || string(raw) != "eth1 up\n" {
		t.Fatalf("raw at parsed-only version = %q, %v", raw, err)
	}
	_ = gitRepo
}

func TestRepositorySerializesConcurrentCommits(t *testing.T) {
	root := t.TempDir()
	if _, err := git.PlainInit(root, false); err != nil {
		t.Fatal(err)
	}
	repo := New(root)
	const workers = 20
	errs := make(chan error, workers)
	for index := 0; index < workers; index++ {
		go func() {
			path := filepath.Join(root, "devices", fmt.Sprintf("device-%02d.txt", index))
			if err := os.MkdirAll(filepath.Dir(path), 0750); err != nil {
				errs <- err
				return
			}
			if err := os.WriteFile(path, []byte(fmt.Sprintf("snapshot-%02d\n", index)), 0640); err != nil {
				errs <- err
				return
			}
			_, err := repo.Commit(t.Context(), "concurrent snapshot")
			errs <- err
		}()
	}
	for index := 0; index < workers; index++ {
		if err := <-errs; err != nil && !errors.Is(err, ErrNoChanges) {
			t.Errorf("concurrent commit: %v", err)
		}
	}
	gitRepo, err := git.PlainOpen(root)
	if err != nil {
		t.Fatal(err)
	}
	iterator, err := gitRepo.Log(&git.LogOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer iterator.Close()
	commits := 0
	if err := iterator.ForEach(func(*object.Commit) error {
		commits++
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if commits == 0 {
		t.Fatal("concurrent writes produced no commit")
	}
	for index := 0; index < workers; index++ {
		if _, err := os.Stat(filepath.Join(root, "devices", fmt.Sprintf("device-%02d.txt", index))); err != nil {
			t.Errorf("snapshot %d: %v", index, err)
		}
	}
}

func TestRepositoryLargeSnapshotRoundTrip(t *testing.T) {
	root := t.TempDir()
	if _, err := git.PlainInit(root, false); err != nil {
		t.Fatal(err)
	}
	content := bytes.Repeat([]byte("interface ether1 mtu=1500\n"), 700000)
	if err := os.MkdirAll(filepath.Join(root, "large"), 0750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "large", "config.txt"), content, 0640); err != nil {
		t.Fatal(err)
	}
	repo := New(root)
	hash, err := repo.Commit(t.Context(), "large snapshot")
	if err != nil {
		t.Fatal(err)
	}
	stored, err := repo.ContentAt(t.Context(), hash, "large", "config")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(stored, content) {
		t.Fatalf("large snapshot changed: got %d bytes, want %d", len(stored), len(content))
	}
}

func TestRepositoryUsableAfterKilledWriter(t *testing.T) {
	if os.Getenv("GITHISTORY_CRASH_HELPER") == "1" {
		root := os.Getenv("GITHISTORY_CRASH_ROOT")
		path := filepath.Join(root, "crash", "config.txt")
		if err := os.MkdirAll(filepath.Dir(path), 0750); err != nil {
			os.Exit(2)
		}
		if err := os.WriteFile(path, bytes.Repeat([]byte("snapshot-data\n"), 500000), 0640); err != nil {
			os.Exit(2)
		}
		_, _ = New(root).Commit(context.Background(), "interrupted snapshot")
		os.Exit(0)
	}
	for attempt := 0; attempt < 10; attempt++ {
		root := t.TempDir()
		if _, err := git.PlainInit(root, false); err != nil {
			t.Fatal(err)
		}
		command := exec.Command(os.Args[0], "-test.run=TestRepositoryUsableAfterKilledWriter")
		command.Env = append(os.Environ(), "GITHISTORY_CRASH_HELPER=1", "GITHISTORY_CRASH_ROOT="+root)
		if err := command.Start(); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(root, "crash", "config.txt")
		for waited := 0; waited < 400; waited++ {
			if _, err := os.Stat(path); err == nil {
				break
			}
			time.Sleep(5 * time.Millisecond)
		}
		if err := command.Process.Kill(); err != nil {
			t.Fatal(err)
		}
		_ = command.Wait()
		repo := New(root)
		if _, err := repo.Commit(t.Context(), "recovery commit"); err != nil && !errors.Is(err, ErrNoChanges) {
			t.Fatalf("attempt %d: repository unusable after kill: %v", attempt, err)
		}
	}
}
