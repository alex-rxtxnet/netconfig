package githistory

import (
	"context"
	"errors"
	"fmt"
	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

var ErrNoChanges = errors.New("no changes")
var ErrParsedNotFound = errors.New("parsed snapshot not found")

type Repository struct {
	root        string
	commitMu    sync.Mutex
	AuthorName  string
	AuthorEmail string
	AfterCommit func(context.Context, string)
}

type VersionInfo struct {
	ID      string    `json:"id"`
	Date    time.Time `json:"date"`
	Message string    `json:"message"`
}

func New(root string) *Repository {
	return &Repository{root: root, AuthorName: "NetConfig", AuthorEmail: "netconfig@localhost"}
}

func (r *Repository) Commit(ctx context.Context, message string) (string, error) {
	r.commitMu.Lock()
	defer r.commitMu.Unlock()
	repo, err := git.PlainOpen(r.root)
	if err != nil {
		return "", err
	}
	worktree, err := repo.Worktree()
	if err != nil {
		return "", err
	}
	if err := worktree.AddWithOptions(&git.AddOptions{All: true}); err != nil {
		return "", err
	}
	status, err := worktree.Status()
	if err != nil {
		return "", err
	}
	if status.IsClean() {
		return "", ErrNoChanges
	}
	if message == "" {
		message = "Update device snapshots"
	}
	hash, err := worktree.Commit(message, &git.CommitOptions{Author: &object.Signature{Name: r.AuthorName, Email: r.AuthorEmail, When: time.Now().UTC()}})
	if err == nil && r.AfterCommit != nil {
		go r.AfterCommit(context.Background(), hash.String())
	}
	return hash.String(), err
}

func (r *Repository) Commands(ctx context.Context, deviceID string) ([]string, error) {
	if deviceID == "" || strings.Contains(deviceID, "..") || strings.ContainsAny(deviceID, "/\\") {
		return nil, fmt.Errorf("unsafe device id")
	}
	repo, err := git.PlainOpen(r.root)
	if err != nil {
		return nil, err
	}
	head, err := repo.Head()
	if err != nil {
		return nil, err
	}
	commit, err := repo.CommitObject(head.Hash())
	if err != nil {
		return nil, err
	}
	tree, err := commit.Tree()
	if err != nil {
		return nil, err
	}
	deviceTree, err := tree.Tree(deviceID)
	if errors.Is(err, object.ErrDirectoryNotFound) {
		return []string{}, nil
	}
	if err != nil {
		return nil, err
	}
	commands := []string{}
	for _, entry := range deviceTree.Entries {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}
		if entry.Mode.IsFile() && strings.HasSuffix(entry.Name, ".txt") {
			commands = append(commands, strings.TrimSuffix(entry.Name, ".txt"))
		}
	}
	sort.Strings(commands)
	return commands, nil
}

func (r *Repository) Versions(ctx context.Context, deviceID, commandID string) ([]VersionInfo, error) {
	path, err := safePath(deviceID, commandID)
	if err != nil {
		return nil, err
	}
	repo, err := git.PlainOpen(r.root)
	if err != nil {
		return nil, err
	}
	parsedPath := strings.TrimSuffix(path, ".txt") + ".parsed.json"
	iterator, err := repo.Log(&git.LogOptions{PathFilter: func(candidate string) bool { return candidate == path || candidate == parsedPath }})
	if err != nil {
		return nil, err
	}
	defer iterator.Close()
	var versions []VersionInfo
	err = iterator.ForEach(func(commit *object.Commit) error {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		versions = append(versions, VersionInfo{ID: commit.Hash.String(), Date: commit.Committer.When, Message: commit.Message})
		return nil
	})
	return versions, err
}

func (r *Repository) ContentAt(ctx context.Context, version, deviceID, commandID string) ([]byte, error) {
	path, err := safePath(deviceID, commandID)
	if err != nil {
		return nil, err
	}
	return r.contentAtPath(ctx, version, path, false)
}

func (r *Repository) ParsedAt(ctx context.Context, version, deviceID, commandID string) ([]byte, error) {
	path, err := safePath(deviceID, commandID)
	if err != nil {
		return nil, err
	}
	path = strings.TrimSuffix(path, ".txt") + ".parsed.json"
	return r.contentAtPath(ctx, version, path, true)
}

func (r *Repository) contentAtPath(ctx context.Context, version, path string, parsed bool) ([]byte, error) {
	repo, err := git.PlainOpen(r.root)
	if err != nil {
		return nil, err
	}
	commit, err := repo.CommitObject(plumbing.NewHash(version))
	if err != nil {
		return nil, err
	}
	tree, err := commit.Tree()
	if err != nil {
		return nil, err
	}
	file, err := tree.File(path)
	if err != nil {
		if parsed && errors.Is(err, object.ErrFileNotFound) {
			return nil, ErrParsedNotFound
		}
		return nil, err
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}
	content, err := file.Contents()
	return []byte(content), err
}

func (r *Repository) Diff(ctx context.Context, from, to, path string) (string, error) {
	if filepath.IsAbs(path) || strings.Contains(path, "..") {
		return "", fmt.Errorf("unsafe path")
	}
	repo, err := git.PlainOpen(r.root)
	if err != nil {
		return "", err
	}
	fromCommit, err := repo.CommitObject(plumbing.NewHash(from))
	if err != nil {
		return "", err
	}
	toCommit, err := repo.CommitObject(plumbing.NewHash(to))
	if err != nil {
		return "", err
	}
	fromTree, err := fromCommit.Tree()
	if err != nil {
		return "", err
	}
	toTree, err := toCommit.Tree()
	if err != nil {
		return "", err
	}
	changes, err := fromTree.DiffContext(ctx, toTree)
	if err != nil {
		return "", err
	}
	filtered := make(object.Changes, 0, len(changes))
	for _, change := range changes {
		if change.From.Name == path || change.To.Name == path {
			filtered = append(filtered, change)
		}
	}
	patch, err := filtered.PatchContext(ctx)
	if err != nil {
		return "", err
	}
	return patch.String(), nil
}

func safePath(deviceID, commandID string) (string, error) {
	if deviceID == "" || commandID == "" || strings.Contains(deviceID, "..") || strings.Contains(commandID, "..") || strings.ContainsAny(deviceID+commandID, "/\\") {
		return "", fmt.Errorf("unsafe snapshot path")
	}
	return deviceID + "/" + commandID + ".txt", nil
}
