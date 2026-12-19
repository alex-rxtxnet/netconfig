package configsearch

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	git "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/object"
)

func writeCommit(t testing.TB, root, path, content string, when time.Time) string {
	t.Helper()
	repo, err := git.PlainOpen(root)
	if err != nil {
		t.Fatal(err)
	}
	full := filepath.Join(root, path)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	work, err := repo.Worktree()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := work.Add(path); err != nil {
		t.Fatal(err)
	}
	hash, err := work.Commit("test snapshot", &git.CommitOptions{Author: &object.Signature{Name: "Test", Email: "test@localhost", When: when}, Committer: &object.Signature{Name: "Test", Email: "test@localhost", When: when}})
	if err != nil {
		t.Fatal(err)
	}
	return hash.String()
}

func searchFixture(t *testing.T) (string, string, string) {
	t.Helper()
	root := t.TempDir()
	if _, err := git.PlainInit(root, false); err != nil {
		t.Fatal(err)
	}
	old := writeCommit(t, root, "sw-1/show-running.txt", "interface Vlan1\n ip address 10.0.0.1\n", time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC))
	writeCommit(t, root, "sw-1/show-running.txt", "no ip address\n", time.Date(2026, 1, 2, 10, 0, 0, 0, time.UTC))
	head := writeCommit(t, root, "sw-1/show-version.txt", "RouterOS v7\n", time.Date(2026, 1, 3, 10, 0, 0, 0, time.UTC))
	return root, old, head
}

func TestServiceSearchCurrentAndHistory(t *testing.T) {
	root, old, head := searchFixture(t)
	service := &Service{Root: root}
	current, err := service.Search(context.Background(), Request{Query: "interface", Scope: Current})
	if err != nil {
		t.Fatal(err)
	}
	if len(current.Matches) != 0 {
		t.Fatalf("current found removed text: %#v", current.Matches)
	}
	current, err = service.Search(context.Background(), Request{Query: "routeros", Scope: Current})
	if err != nil || len(current.Matches) != 1 || current.Matches[0].Version != head {
		t.Fatalf("current = %#v, err = %v", current, err)
	}
	history, err := service.Search(context.Background(), Request{Query: "interface", Scope: History})
	if err != nil || len(history.Matches) != 1 || history.Matches[0].Version != old {
		t.Fatalf("history = %#v, err = %v", history, err)
	}
}

func TestServiceSearchCurrentReturnsLastCommitThatChangedFile(t *testing.T) {
	root := t.TempDir()
	if _, err := git.PlainInit(root, false); err != nil {
		t.Fatal(err)
	}
	configVersion := writeCommit(t, root, "sw-1/config.txt", "interface ether1\n", time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC))
	writeCommit(t, root, "sw-1/resource.parsed.json", "{}\n", time.Date(2026, 1, 2, 10, 0, 0, 0, time.UTC))
	service := &Service{Root: root}
	current, err := service.Search(t.Context(), Request{Query: "interface", Scope: Current})
	if err != nil {
		t.Fatal(err)
	}
	if len(current.Matches) != 1 || current.Matches[0].Version != configVersion {
		t.Fatalf("current = %#v, want config version %s", current, configVersion)
	}
}

func TestServiceSearchFiltersPaginationAndReadOnly(t *testing.T) {
	root, _, _ := searchFixture(t)
	writeCommit(t, root, "sw-2/show-running.txt", "interface Vlan2\n", time.Date(2026, 1, 4, 10, 0, 0, 0, time.UTC))
	writeCommit(t, root, "sw-2/show-running.txt", "interface Vlan3\n", time.Date(2026, 1, 5, 10, 0, 0, 0, time.UTC))
	service := &Service{Root: root}
	from := time.Date(2026, 1, 4, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC)
	filtered, err := service.Search(context.Background(), Request{Query: "interface", Scope: History, Command: "show-running", From: &from, To: &to})
	if err != nil || len(filtered.Matches) != 1 || filtered.Matches[0].DeviceID != "sw-2" {
		t.Fatalf("filtered = %#v, err = %v", filtered, err)
	}
	first, err := service.Search(context.Background(), Request{Query: "interface", Scope: History, Limit: 1})
	if err != nil || len(first.Matches) != 1 || first.NextCursor == "" {
		t.Fatalf("first = %#v, err = %v", first, err)
	}
	second, err := service.Search(context.Background(), Request{Query: "interface", Scope: History, Limit: 1, Cursor: first.NextCursor})
	if err != nil || len(second.Matches) != 1 || second.Matches[0].Version == first.Matches[0].Version {
		t.Fatalf("second = %#v, err = %v", second, err)
	}
	repo, _ := git.PlainOpen(root)
	work, _ := repo.Worktree()
	status, err := work.Status()
	if err != nil || !status.IsClean() {
		t.Fatalf("search changed repository: %v, %v", status, err)
	}
}

func TestServiceSearchExcludesParsedSnapshots(t *testing.T) {
	root := t.TempDir()
	if _, err := git.PlainInit(root, false); err != nil {
		t.Fatal(err)
	}
	writeCommit(t, root, "sw-1/ports.txt", "ether1 up\n", time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC))
	writeCommit(t, root, "sw-1/ports.parsed.json", "ether1 up\n", time.Date(2026, 1, 2, 10, 0, 0, 0, time.UTC))
	service := &Service{Root: root}
	for _, scope := range []Scope{Current, History} {
		got, err := service.Search(context.Background(), Request{Query: "ether1", Scope: scope})
		if err != nil {
			t.Fatal(err)
		}
		if len(got.Matches) == 0 {
			t.Fatalf("scope %q did not return raw command", scope)
		}
		for _, group := range got.Matches {
			if group.CommandID != "ports" {
				t.Fatalf("scope %q returned parsed files: %#v", scope, got.Matches)
			}
		}
	}
}

func TestServiceSearchValidationAndPartial(t *testing.T) {
	root, _, _ := searchFixture(t)
	service := &Service{Root: root, MaxScan: 1}
	if _, err := service.Search(context.Background(), Request{Query: " ", Scope: Current}); !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("empty query err = %v", err)
	}
	now := time.Now()
	if _, err := service.Search(context.Background(), Request{Query: "x", Scope: Current, From: &now}); !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("current date err = %v", err)
	}
	partial, err := service.Search(context.Background(), Request{Query: "interface", Scope: History})
	if err != nil || !partial.Partial {
		t.Fatalf("partial = %#v, err = %v", partial, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := service.Search(ctx, Request{Query: "x", Scope: History}); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context cancellation, got %v", err)
	}
}

func TestServicePaginatesIndividualMatches(t *testing.T) {
	root := t.TempDir()
	if _, err := git.PlainInit(root, false); err != nil {
		t.Fatal(err)
	}
	when := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	writeCommit(t, root, "sw-1/config.txt", "interface ether1\ninterface ether2\ninterface ether3\n", when)
	service := &Service{Root: root}
	first, err := service.Search(t.Context(), Request{Query: "interface", Scope: Current, Limit: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(first.Matches) != 2 || first.Matches[0].Match.Line != 1 || first.Matches[1].Match.Line != 2 || first.NextCursor == "" {
		t.Fatalf("first = %#v", first)
	}
	second, err := service.Search(t.Context(), Request{Query: "interface", Scope: Current, Limit: 2, Cursor: first.NextCursor})
	if err != nil {
		t.Fatal(err)
	}
	if len(second.Matches) != 1 || second.Matches[0].Match.Line != 3 || second.NextCursor != "" {
		t.Fatalf("second = %#v", second)
	}
}

func BenchmarkServiceSearchCurrentVersionResolution(b *testing.B) {
	root := b.TempDir()
	if _, err := git.PlainInit(root, false); err != nil {
		b.Fatal(err)
	}
	when := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	repo, err := git.PlainOpen(root)
	if err != nil {
		b.Fatal(err)
	}
	for index := range 1000 {
		path := fmt.Sprintf("sw-%04d/config.txt", index)
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, path)), 0o755); err != nil {
			b.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, path), []byte("interface ether1\n"), 0o600); err != nil {
			b.Fatal(err)
		}
	}
	work, err := repo.Worktree()
	if err != nil {
		b.Fatal(err)
	}
	if _, err := work.Add("."); err != nil {
		b.Fatal(err)
	}
	if _, err := work.Commit("initial snapshots", &git.CommitOptions{Author: &object.Signature{Name: "Test", Email: "test@localhost", When: when}}); err != nil {
		b.Fatal(err)
	}
	for index := range 20 {
		writeCommit(b, root, "repository/state.parsed.json", fmt.Sprintf("%d\n", index), when.Add(time.Duration(index+1)*time.Hour))
	}
	service := &Service{Root: root}
	b.ResetTimer()
	for b.Loop() {
		response, err := service.Search(b.Context(), Request{Query: "interface", Scope: Current})
		if err != nil || len(response.Matches) != 50 {
			b.Fatalf("matches=%d err=%v", len(response.Matches), err)
		}
	}
}
