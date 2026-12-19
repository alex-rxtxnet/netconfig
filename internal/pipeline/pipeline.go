package pipeline

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"netconfig/internal/domain"
	"netconfig/internal/githistory"
	"netconfig/internal/outputparse"
	"netconfig/internal/sanitize"
	"netconfig/internal/snapshot"
	"netconfig/internal/transport"
	"sync"
	"time"
)

type Collector interface {
	Collect(context.Context, domain.Device, domain.Profile, string, transport.Target) (domain.Run, error)
}

type RunStore interface {
	Create(context.Context, *domain.Run) error
	Finish(context.Context, *domain.Run) error
}

type Pipeline struct {
	Collector Collector
	Snapshots *snapshot.Store
	History   *githistory.Repository
	Runs      RunStore
	Rules     []sanitize.Rule
	saveMu    sync.Mutex
}

func (p *Pipeline) LockSnapshots()   { p.saveMu.Lock() }
func (p *Pipeline) UnlockSnapshots() { p.saveMu.Unlock() }
func (p *Pipeline) Lock()            { p.LockSnapshots() }
func (p *Pipeline) Unlock()          { p.UnlockSnapshots() }

func (p *Pipeline) Collect(ctx context.Context, device domain.Device, profile domain.Profile, runID string, target transport.Target) (domain.Run, error) {
	run := domain.Run{ID: runID, DeviceID: device.ID, Status: domain.RunQueued, StartedAt: time.Now().UTC()}
	if p.Runs != nil {
		if err := p.Runs.Create(ctx, &run); err != nil {
			return run, fmt.Errorf("create run: %w", err)
		}
	}
	collected, err := p.Collector.Collect(ctx, device, profile, run.ID, target)
	if err != nil {
		return p.finish(ctx, collected, err)
	}
	p.saveMu.Lock()
	defer p.saveMu.Unlock()
	changed := false
	commitNeeded := false
	for index := range collected.Results {
		result := &collected.Results[index]
		if result.Status != domain.CommandSuccess {
			continue
		}
		masked, maskErr := sanitize.Mask(string(sanitize.Clean(result.Data)), append(append([]sanitize.Rule{}, p.Rules...), profile.Replacements...))
		if maskErr != nil {
			result.Status, result.ErrorCode, result.ErrorMessage = domain.CommandFailed, "sanitize_failed", maskErr.Error()
			continue
		}
		version, saveErr := p.Snapshots.Save(device.ID, result.CommandID, []byte(masked))
		if saveErr != nil {
			result.Status, result.ErrorCode, result.ErrorMessage = domain.CommandFailed, "snapshot_failed", saveErr.Error()
			continue
		}
		result.Data = []byte(masked)
		if version.Changed {
			result.Status = domain.CommandChanged
			changed = true
		} else {
			result.Status = domain.CommandUnchanged
		}
		parser := commandParser(profile, result.CommandID)
		if parser == nil || !parser.Enabled {
			removed, removeErr := p.Snapshots.RemoveParsed(device.ID, result.CommandID)
			if removeErr != nil {
				result.Status, result.ErrorCode, result.ErrorMessage = domain.CommandFailed, "snapshot_failed", removeErr.Error()
				continue
			}
			commitNeeded = commitNeeded || removed
			continue
		}
		parsed := outputparse.Parse(masked, *parser)
		result.ParserStatus = parsed.Status
		result.ParserRowCount = parsed.RowCount
		if parsed.Error != nil {
			result.ParserErrorCode = parsed.Error.Code
			result.ParserErrorMessage = parsed.Error.Message
		}
		encoded, marshalErr := json.Marshal(parsed)
		if marshalErr != nil {
			result.Status, result.ErrorCode, result.ErrorMessage = domain.CommandFailed, "snapshot_failed", marshalErr.Error()
			continue
		}
		parsedChanged, parsedErr := p.Snapshots.SaveParsed(device.ID, result.CommandID, append(encoded, '\n'))
		if parsedErr != nil {
			result.Status, result.ErrorCode, result.ErrorMessage = domain.CommandFailed, "snapshot_failed", parsedErr.Error()
			continue
		}
		commitNeeded = commitNeeded || parsedChanged
	}
	collected.Status = domain.StatusFromResults(collected.Results)
	commitNeeded = commitNeeded || changed
	if commitNeeded && p.History != nil {
		if _, commitErr := p.History.Commit(ctx, "Update "+device.ID+" snapshots"); commitErr != nil && !errors.Is(commitErr, githistory.ErrNoChanges) {
			return p.finish(ctx, collected, fmt.Errorf("git commit: %w", commitErr))
		}
	}
	return p.finish(ctx, collected, nil)
}

func commandParser(profile domain.Profile, commandID string) *outputparse.Config {
	for _, command := range profile.Commands {
		if command.ID == commandID {
			return command.Parser
		}
	}
	return nil
}

func (p *Pipeline) finish(ctx context.Context, run domain.Run, pipelineErr error) (domain.Run, error) {
	if pipelineErr != nil {
		run.Status = domain.RunFailed
	}
	if run.FinishedAt.IsZero() {
		run.FinishedAt = time.Now().UTC()
	}
	if p.Runs != nil {
		if err := p.Runs.Finish(ctx, &run); err != nil {
			return run, errors.Join(pipelineErr, fmt.Errorf("finish run: %w", err))
		}
	}
	return run, pipelineErr
}
