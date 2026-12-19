package githistory

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"netconfig/internal/config"
	"os"
	"path/filepath"
	"testing"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/go-git/go-git/v5/plumbing/transport"
)

func TestPushLocalRepository(t *testing.T) {
	directory := t.TempDir()
	local := filepath.Join(directory, "local")
	remote := filepath.Join(directory, "remote.git")
	repo, err := git.PlainInit(local, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := git.PlainInit(remote, true); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(local, "device.txt"), []byte("configuration"), 0o600); err != nil {
		t.Fatal(err)
	}
	worktree, _ := repo.Worktree()
	if _, err := worktree.Add("device.txt"); err != nil {
		t.Fatal(err)
	}
	hash, err := worktree.Commit("snapshot", &git.CommitOptions{Author: &object.Signature{Name: "test", Email: "test@localhost"}})
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.RemoteStorage{URL: remote, Branch: "main", Auth: "http", Username: "test"}
	if err := Push(context.Background(), local, cfg, nil); err != nil {
		t.Fatal(err)
	}
	bare, err := git.PlainOpen(remote)
	if err != nil {
		t.Fatal(err)
	}
	reference, err := bare.Reference(plumbing.ReferenceName("refs/heads/main"), true)
	if err != nil {
		t.Fatal(err)
	}
	if reference.Hash() != hash {
		t.Fatalf("unexpected remote hash: %s != %s", reference.Hash(), hash)
	}
	if err := Push(context.Background(), local, cfg, nil); err != nil {
		t.Fatalf("up-to-date push failed: %v", err)
	}
}

func TestCheckInsecureSkipTLS(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repo.git/info/refs" || r.URL.Query().Get("service") != "git-upload-pack" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/x-git-upload-pack-advertisement")
		_, _ = fmt.Fprint(w, "001e# service=git-upload-pack\n00000000")
	}))
	defer server.Close()

	cfg := config.RemoteStorage{URL: server.URL + "/repo.git", Auth: "http", InsecureSkipTLS: true}
	if err := Check(context.Background(), cfg, nil); err != nil && err != transport.ErrEmptyRemoteRepository {
		t.Fatalf("explicitly insecure HTTPS connection failed: %v", err)
	}
}

func TestCheckVerifiesTLSByDefault(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/x-git-upload-pack-advertisement")
		_, _ = fmt.Fprint(w, "001e# service=git-upload-pack\n00000000")
	}))
	defer server.Close()

	cfg := config.RemoteStorage{URL: server.URL + "/repo.git", Auth: "http"}
	if err := Check(context.Background(), cfg, nil); err == nil {
		t.Fatal("self-signed HTTPS certificate was unexpectedly accepted")
	}
}
