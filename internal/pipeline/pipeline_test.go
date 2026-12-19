package pipeline

import (
	"context"
	"errors"
	"fmt"
	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/object"
	"netconfig/internal/collector"
	"netconfig/internal/domain"
	"netconfig/internal/githistory"
	"netconfig/internal/outputparse"
	"netconfig/internal/sanitize"
	"netconfig/internal/snapshot"
	"netconfig/internal/store"
	"netconfig/internal/transport"
	"os"
	"strings"
	"testing"
	"time"
)

type fakeSession struct{ output []byte }

func (s fakeSession) Run(context.Context, string) ([]byte, error) { return s.output, nil }
func (s fakeSession) Close() error                                { return nil }

type fakeDialer struct {
	output []byte
	err    error
}

func (d *fakeDialer) Dial(context.Context, transport.Target) (transport.Session, error) {
	if d.err != nil {
		return nil, d.err
	}
	return fakeSession{output: d.output}, nil
}

func TestPipelineChangedUnchangedAndPartial(t *testing.T) {
	root := t.TempDir()
	if _, err := git.PlainInit(root, false); err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(t.Context(), "file:pipeline?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	dialer := &fakeDialer{output: []byte("password=secret\r\n")}
	runs := store.NewRunRepository(db)
	pipeline := &Pipeline{
		Collector: &collector.Collector{Dialer: dialer},
		Snapshots: snapshot.New(root),
		History:   githistory.New(root),
		Runs:      runs,
	}
	device := domain.Device{ID: "chr-1"}
	profile := domain.Profile{MaxBatches: 1, CommandsPerSession: 1, Replacements: []sanitize.Rule{{Pattern: `(password=)[^ \r\n]+`, Replacement: `${1}XXXXX`}}, Commands: []domain.CommandSpec{{ID: "config", Command: "export compact", Output: "config.txt", Required: true, Timeout: time.Second}}}
	first, err := pipeline.Collect(t.Context(), device, profile, "run-1", transport.Target{})
	if err != nil {
		t.Fatal(err)
	}
	if first.Status != domain.RunSuccess || first.Results[0].Status != domain.CommandChanged {
		t.Fatalf("first run: %#v", first)
	}
	content, err := os.ReadFile(root + "/chr-1/config.txt")
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "password=XXXXX\n" {
		t.Fatalf("unsafe snapshot: %q", content)
	}
	second, err := pipeline.Collect(t.Context(), device, profile, "run-2", transport.Target{})
	if err != nil {
		t.Fatal(err)
	}
	if second.Status != domain.RunUnchanged {
		t.Fatalf("second run: %#v", second)
	}
	versions, err := pipeline.History.Versions(t.Context(), "chr-1", "config")
	if err != nil || len(versions) != 1 {
		t.Fatalf("versions=%d err=%v", len(versions), err)
	}
	stored, err := runs.Get(t.Context(), second.ID)
	if err != nil || stored.Status != domain.RunUnchanged || len(stored.Results) != 1 {
		t.Fatalf("stored=%#v err=%v", stored, err)
	}
	dialer.err = errors.New("connection failed")
	third, err := pipeline.Collect(t.Context(), device, profile, "run-3", transport.Target{})
	if err != nil {
		t.Fatal(err)
	}
	if third.Status != domain.RunFailed {
		t.Fatalf("third run: %#v", third)
	}
}

func parsedTestProfile(column string, strict bool) domain.Profile {
	parser := &outputparse.Config{Enabled: true, Operations: []outputparse.Operation{{
		Type: "delimited_rows", Delimiter: ",", Strict: strict,
		Columns: []outputparse.Column{{Name: "port"}, {Name: column}},
	}}}
	command := domain.CommandSpec{ID: "ports", Command: "show ports", Output: "ports.txt", Required: true, Timeout: time.Second, Parser: parser}
	return domain.Profile{
		MaxBatches: 1, CommandsPerSession: 1,
		Replacements: []sanitize.Rule{{Pattern: `(password=)[^ \r\n]+`, Replacement: `${1}XXXXX`}},
		Commands:     []domain.CommandSpec{command},
	}
}

func TestPipelineStoresParsedAndMasksBeforeParse(t *testing.T) {
	root := t.TempDir()
	if _, err := git.PlainInit(root, false); err != nil {
		t.Fatal(err)
	}
	pipeline := &Pipeline{Collector: &collector.Collector{Dialer: &fakeDialer{output: []byte("eth1,password=secret\n")}}, Snapshots: snapshot.New(root), History: githistory.New(root)}
	run, err := pipeline.Collect(t.Context(), domain.Device{ID: "chr-1"}, parsedTestProfile("secret", true), "run-parsed", transport.Target{})
	if err != nil || run.Results[0].Status != domain.CommandChanged || run.Results[0].ParserStatus != "success" || run.Results[0].ParserRowCount != 1 {
		t.Fatalf("%#v %v", run, err)
	}
	parsed, err := os.ReadFile(root + "/chr-1/ports.parsed.json")
	if err != nil || strings.Contains(string(parsed), "password=secret") || !strings.Contains(string(parsed), "XXXXX") {
		t.Fatalf("%q %v", parsed, err)
	}
}

func TestPipelineParserErrorKeepsRawAndCommandSuccess(t *testing.T) {
	root := t.TempDir()
	if _, err := git.PlainInit(root, false); err != nil {
		t.Fatal(err)
	}
	pipeline := &Pipeline{Collector: &collector.Collector{Dialer: &fakeDialer{output: []byte("eth1\n")}}, Snapshots: snapshot.New(root), History: githistory.New(root)}
	run, err := pipeline.Collect(t.Context(), domain.Device{ID: "chr-1"}, parsedTestProfile("status", true), "run-parser-error", transport.Target{})
	if err != nil || run.Results[0].Status == domain.CommandFailed || run.Results[0].ParserStatus != "error" || run.Results[0].ParserErrorCode != "row_shape" {
		t.Fatalf("%#v %v", run, err)
	}
	if _, err := os.Stat(root + "/chr-1/ports.txt"); err != nil {
		t.Fatal(err)
	}
}

func TestPipelineParsedOnlyChangeCommitsButRawStaysUnchanged(t *testing.T) {
	root := t.TempDir()
	if _, err := git.PlainInit(root, false); err != nil {
		t.Fatal(err)
	}
	pipeline := &Pipeline{Collector: &collector.Collector{Dialer: &fakeDialer{output: []byte("eth1,up\n")}}, Snapshots: snapshot.New(root), History: githistory.New(root)}
	first, err := pipeline.Collect(t.Context(), domain.Device{ID: "chr-1"}, parsedTestProfile("status", true), "run-first", transport.Target{})
	if err != nil || first.Status != domain.RunSuccess {
		t.Fatalf("%#v %v", first, err)
	}
	second, err := pipeline.Collect(t.Context(), domain.Device{ID: "chr-1"}, parsedTestProfile("state", true), "run-second", transport.Target{})
	if err != nil || second.Results[0].Status != domain.CommandUnchanged || second.Results[0].ParserStatus != "success" {
		t.Fatalf("%#v %v", second, err)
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
	if err := iterator.ForEach(func(*object.Commit) error { commits++; return nil }); err != nil {
		t.Fatal(err)
	}
	if commits != 2 {
		t.Fatalf("commits=%d", commits)
	}
}

func TestPipelineSerializesConcurrentSnapshotCommits(t *testing.T) {
	root := t.TempDir()
	if _, err := git.PlainInit(root, false); err != nil {
		t.Fatal(err)
	}
	pipeline := &Pipeline{
		Collector: &collector.Collector{Dialer: &fakeDialer{output: []byte("configuration\n")}},
		Snapshots: snapshot.New(root),
		History:   githistory.New(root),
	}
	profile := domain.Profile{MaxBatches: 1, CommandsPerSession: 1, Commands: []domain.CommandSpec{{ID: "config", Command: "export", Output: "config.txt", Required: true, Timeout: time.Second}}}
	const workers = 20
	errs := make(chan error, workers)
	for index := 0; index < workers; index++ {
		go func() {
			device := domain.Device{ID: fmt.Sprintf("device-%02d", index)}
			run, err := pipeline.Collect(t.Context(), device, profile, device.ID, transport.Target{})
			if err == nil && run.Status != domain.RunSuccess {
				err = fmt.Errorf("run status %s", run.Status)
			}
			errs <- err
		}()
	}
	for index := 0; index < workers; index++ {
		if err := <-errs; err != nil {
			t.Errorf("collect: %v", err)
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
	if commits != workers {
		t.Fatalf("commits=%d, want %d", commits, workers)
	}
}
