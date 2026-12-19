package profile

import (
	"fmt"
	"gopkg.in/yaml.v3"
	"netconfig/internal/domain"
	"netconfig/internal/outputparse"
	"netconfig/internal/sanitize"
	"os"
	"regexp"
	"strings"
	"time"
)

var safeName = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)

type rawProfile struct {
	Name               string              `yaml:"name"`
	Prompts            domain.CLIPrompts   `yaml:",inline"`
	Enable             domain.EnableConfig `yaml:"enable"`
	SetupCommands      []string            `yaml:"setup_commands"`
	CommandsPerSession int                 `yaml:"commands_per_session"`
	InterSessionDelay  string              `yaml:"inter_session_delay"`
	MaxBatches         int                 `yaml:"max_batches"`
	Commands           []rawCommand        `yaml:"commands"`
	Replacements       []sanitize.Rule     `yaml:"replacements"`
}

type rawCommand struct {
	ID       string              `yaml:"id"`
	Command  string              `yaml:"command"`
	Output   string              `yaml:"output"`
	Required bool                `yaml:"required"`
	Timeout  string              `yaml:"timeout"`
	Parser   *outputparse.Config `yaml:"parser"`
}

func LoadFile(path string) (domain.Profile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return domain.Profile{}, err
	}
	return Parse(data)
}

func Parse(data []byte) (domain.Profile, error) {
	var raw rawProfile
	var profile domain.Profile
	var err error
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return profile, fmt.Errorf("decode profile: %w", err)
	}
	profile.Name, profile.CommandsPerSession, profile.MaxBatches = raw.Name, raw.CommandsPerSession, raw.MaxBatches
	profile.Prompts, profile.Enable = raw.Prompts, raw.Enable
	profile.SetupCommands = raw.SetupCommands
	if profile.Enable.Enabled && profile.Enable.Command == "" {
		profile.Enable.Command = "enable"
	}
	prompts := map[string]string{"prompt": profile.Prompts.Prompt, "login_prompt": profile.Prompts.LoginPrompt, "password_prompt": profile.Prompts.PasswordPrompt, "continue_prompt": profile.Prompts.ContinuePrompt, "enable.password_prompt": profile.Enable.PasswordPrompt}
	for name, pattern := range prompts {
		if pattern != "" {
			if _, err = regexp.Compile(pattern); err != nil {
				return profile, fmt.Errorf("invalid %s: %w", name, err)
			}
		}
	}
	profile.Replacements = raw.Replacements
	for _, rule := range profile.Replacements {
		if _, err = regexp.Compile(rule.Pattern); err != nil {
			return profile, fmt.Errorf("invalid replacement pattern %q: %w", rule.Pattern, err)
		}
	}
	if raw.InterSessionDelay != "" {
		profile.InterSessionDelay, err = time.ParseDuration(raw.InterSessionDelay)
		if err != nil {
			return profile, fmt.Errorf("invalid inter_session_delay: %w", err)
		}
	}
	for _, item := range raw.Commands {
		command := domain.CommandSpec{ID: item.ID, Command: item.Command, Output: item.Output, Required: item.Required, Parser: item.Parser}
		if command.Parser != nil {
			if err := outputparse.Validate(*command.Parser); err != nil {
				return profile, fmt.Errorf("invalid parser for %q: %w", item.ID, err)
			}
		}
		if item.Timeout != "" {
			command.Timeout, err = time.ParseDuration(item.Timeout)
			if err != nil {
				return profile, fmt.Errorf("invalid timeout for %q: %w", item.ID, err)
			}
		}
		profile.Commands = append(profile.Commands, command)
	}
	_, err = Plan(profile)
	return profile, err
}

func Plan(profile domain.Profile) ([][]domain.CommandSpec, error) {
	if profile.CommandsPerSession < 0 {
		return nil, fmt.Errorf("commands_per_session must not be negative")
	}
	if profile.MaxBatches <= 0 {
		return nil, fmt.Errorf("max_batches must be positive")
	}
	if len(profile.Commands) == 0 {
		return nil, fmt.Errorf("profile has no commands")
	}
	seen := map[string]bool{}
	for _, command := range profile.Commands {
		if !safeName.MatchString(command.ID) || seen[command.ID] {
			return nil, fmt.Errorf("invalid or duplicate command id %q", command.ID)
		}
		seen[command.ID] = true
		if strings.TrimSpace(command.Command) == "" {
			return nil, fmt.Errorf("empty command %q", command.ID)
		}
		if !safeName.MatchString(command.Output) || strings.Contains(command.Output, "..") {
			return nil, fmt.Errorf("unsafe output %q", command.Output)
		}
	}
	batches := domain.Batches(profile.Commands, profile.CommandsPerSession)
	if len(batches) > profile.MaxBatches {
		return nil, fmt.Errorf("profile requires %d batches, maximum is %d", len(batches), profile.MaxBatches)
	}
	return batches, nil
}
