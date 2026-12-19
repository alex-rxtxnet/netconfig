package configsearch

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"

	git "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/object"
)

var ErrInvalidRequest = errors.New("invalid search request")
var ErrLimitReached = errors.New("search scan limit reached")

type Service struct {
	Root     string
	MaxScan  int
	MaxLimit int
}

func (s *Service) Search(ctx context.Context, request Request) (Response, error) {
	response := Response{Matches: []SearchMatch{}}
	request.Query = strings.TrimSpace(request.Query)
	if request.Query == "" || (request.Scope != Current && request.Scope != History) {
		return response, ErrInvalidRequest
	}
	if request.From != nil && request.To != nil && request.From.After(*request.To) {
		return response, ErrInvalidRequest
	}
	if request.Scope == Current && (request.From != nil || request.To != nil) {
		return response, ErrInvalidRequest
	}
	if !safeID(request.Device, true) || !safeID(request.Command, true) {
		return response, ErrInvalidRequest
	}
	maxLimit := s.MaxLimit
	if maxLimit <= 0 {
		maxLimit = 100
	}
	if request.Limit == 0 {
		request.Limit = 50
	}
	if request.Limit < 0 {
		return response, ErrInvalidRequest
	}
	if request.Limit > maxLimit {
		request.Limit = maxLimit
	}
	offset := 0
	var err error
	if request.Cursor != "" {
		offset, err = DecodeCursor(request, request.Cursor)
		if err != nil {
			return response, fmt.Errorf("%w: %v", ErrInvalidRequest, err)
		}
	}
	repo, err := git.PlainOpen(s.Root)
	if err != nil {
		return response, err
	}
	var results []Result
	partial := false
	if request.Scope == Current {
		results, partial, err = s.current(ctx, repo, request)
	} else {
		results, partial, err = s.history(ctx, repo, request)
	}
	if err != nil {
		return response, err
	}
	sort.SliceStable(results, func(i, j int) bool {
		if results[i].DeviceID != results[j].DeviceID {
			return results[i].DeviceID < results[j].DeviceID
		}
		if results[i].CommandID != results[j].CommandID {
			return results[i].CommandID < results[j].CommandID
		}
		return results[i].Date.After(results[j].Date)
	})
	matches := []SearchMatch{}
	for _, result := range results {
		for _, match := range result.Matches {
			matches = append(matches, SearchMatch{DeviceID: result.DeviceID, CommandID: result.CommandID, Version: result.Version, Date: result.Date, Match: match})
		}
	}
	if offset > len(matches) {
		return response, ErrInvalidRequest
	}
	end := min(offset+request.Limit, len(matches))
	response.Matches = matches[offset:end]
	response.Partial = partial
	if end < len(matches) {
		response.NextCursor, err = EncodeCursor(request, end)
		if err != nil {
			return response, err
		}
	}
	return response, nil
}

func (s *Service) current(ctx context.Context, repo *git.Repository, request Request) ([]Result, bool, error) {
	head, err := repo.Head()
	if err != nil {
		return nil, false, err
	}
	commit, err := repo.CommitObject(head.Hash())
	if err != nil {
		return nil, false, err
	}
	tree, err := commit.Tree()
	if err != nil {
		return nil, false, err
	}
	var results []Result
	scanned := 0
	partial := false
	err = tree.Files().ForEach(func(file *object.File) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		device, command, ok := snapshotPath(file.Name)
		if !ok || !selected(device, command, request) {
			return nil
		}
		if scanned >= s.scanLimit() {
			partial = true
			return io.EOF
		}
		scanned++
		result, found, err := scanFile(file, device, command, commit, request.Query)
		if err != nil {
			return err
		}
		if found {
			results = append(results, result)
		}
		return nil
	})
	if errors.Is(err, io.EOF) {
		err = nil
	}
	if err != nil {
		return results, partial, err
	}
	if err := applyLastChangedCommits(ctx, repo, results); err != nil {
		return nil, false, err
	}
	return results, partial, nil
}

func applyLastChangedCommits(ctx context.Context, repo *git.Repository, results []Result) error {
	if len(results) == 0 {
		return nil
	}
	pending := make(map[string]int, len(results)*2)
	for index := range results {
		base := results[index].DeviceID + "/" + results[index].CommandID
		pending[base+".txt"] = index
		pending[base+".parsed.json"] = index
	}
	mark := func(path string, commit *object.Commit) {
		if index, ok := pending[path]; ok {
			results[index].Version = commit.Hash.String()
			results[index].Date = commit.Committer.When
			delete(pending, path)
			delete(pending, results[index].DeviceID+"/"+results[index].CommandID+".txt")
			delete(pending, results[index].DeviceID+"/"+results[index].CommandID+".parsed.json")
		}
	}
	iterator, err := repo.Log(&git.LogOptions{})
	if err != nil {
		return err
	}
	defer iterator.Close()
	err = iterator.ForEach(func(commit *object.Commit) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		tree, err := commit.Tree()
		if err != nil {
			return err
		}
		if commit.NumParents() == 0 {
			return tree.Files().ForEach(func(file *object.File) error {
				mark(file.Name, commit)
				return nil
			})
		}
		parent, err := commit.Parent(0)
		if err != nil {
			return err
		}
		parentTree, err := parent.Tree()
		if err != nil {
			return err
		}
		changes, err := parentTree.DiffContext(ctx, tree)
		if err != nil {
			return err
		}
		for _, change := range changes {
			mark(change.From.Name, commit)
			mark(change.To.Name, commit)
		}
		if len(pending) == 0 {
			return io.EOF
		}
		return nil
	})
	if errors.Is(err, io.EOF) {
		err = nil
	}
	if err == nil && len(pending) != 0 {
		return fmt.Errorf("snapshot versions not found for %d files", len(pending)/2)
	}
	return err
}

func (s *Service) history(ctx context.Context, repo *git.Repository, request Request) ([]Result, bool, error) {
	options := &git.LogOptions{}
	if request.Device != "" || request.Command != "" {
		options.PathFilter = func(path string) bool {
			device, command, ok := snapshotPath(path)
			return ok && selected(device, command, request)
		}
	}
	iterator, err := repo.Log(options)
	if err != nil {
		return nil, false, err
	}
	defer iterator.Close()
	var results []Result
	scanned := 0
	partial := false
	err = iterator.ForEach(func(commit *object.Commit) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		when := commit.Committer.When
		if request.From != nil && when.Before(*request.From) {
			return nil
		}
		if request.To != nil && when.After(*request.To) {
			return nil
		}
		tree, err := commit.Tree()
		if err != nil {
			return err
		}
		var paths []string
		if request.Device != "" && request.Command != "" {
			paths = []string{request.Device + "/" + request.Command + ".txt"}
		} else {
			err = tree.Files().ForEach(func(file *object.File) error {
				device, command, ok := snapshotPath(file.Name)
				if ok && selected(device, command, request) {
					paths = append(paths, file.Name)
				}
				return nil
			})
			if err != nil {
				return err
			}
		}
		for _, path := range paths {
			if scanned >= s.scanLimit() {
				partial = true
				return io.EOF
			}
			scanned++
			file, err := tree.File(path)
			if err == object.ErrFileNotFound {
				continue
			}
			if err != nil {
				return err
			}
			device, command, _ := snapshotPath(path)
			result, found, err := scanFile(file, device, command, commit, request.Query)
			if err != nil {
				return err
			}
			if found {
				results = append(results, result)
			}
		}
		return nil
	})
	if errors.Is(err, io.EOF) {
		err = nil
	}
	return results, partial, err
}

func (s *Service) scanLimit() int {
	if s.MaxScan > 0 {
		return s.MaxScan
	}
	return 10000
}

func scanFile(file *object.File, device, command string, commit *object.Commit, query string) (Result, bool, error) {
	content, err := file.Contents()
	if err != nil {
		return Result{}, false, err
	}
	matches := FindMatches(content, query)
	if len(matches) == 0 {
		return Result{}, false, nil
	}
	return Result{DeviceID: device, CommandID: command, Version: commit.Hash.String(), Date: commit.Committer.When, Matches: matches}, true, nil
}

func selected(device, command string, request Request) bool {
	return (request.Device == "" || request.Device == device) && (request.Command == "" || request.Command == command)
}

func safeID(value string, empty bool) bool {
	return (value != "" || empty) && !strings.Contains(value, "..") && !strings.ContainsAny(value, "/\\")
}

func snapshotPath(path string) (string, string, bool) {
	parts := strings.Split(path, "/")
	if len(parts) != 2 || !strings.HasSuffix(parts[1], ".txt") || !safeID(parts[0], false) || !safeID(strings.TrimSuffix(parts[1], ".txt"), false) {
		return "", "", false
	}
	return parts[0], strings.TrimSuffix(parts[1], ".txt"), true
}
