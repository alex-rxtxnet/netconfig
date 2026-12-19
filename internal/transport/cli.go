package transport

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"netconfig/internal/domain"
	"regexp"
)

type cliConfig struct {
	prompt         *regexp.Regexp
	login          *regexp.Regexp
	password       *regexp.Regexp
	continueScreen *regexp.Regexp
	enablePassword *regexp.Regexp
	enable         domain.EnableConfig
}

type cliRead func(func([]byte) bool) ([]byte, error)
type cliWrite func(string) error

func compileCLIPrompts(prompts domain.CLIPrompts, enable domain.EnableConfig, defaultPrompt string) (cliConfig, error) {
	if defaultPrompt == "" {
		defaultPrompt = `>\s*$`
	}
	if prompts.LoginPrompt == "" {
		prompts.LoginPrompt = `(?i)(login|username):\s*$`
	}
	if prompts.PasswordPrompt == "" {
		prompts.PasswordPrompt = `(?i)password:\s*$`
	}
	if prompts.ContinuePrompt == "" {
		prompts.ContinuePrompt = `(?i)press.*enter.*continue`
	}
	if prompts.Prompt == "" {
		prompts.Prompt = defaultPrompt
	}
	if enable.PasswordPrompt == "" {
		enable.PasswordPrompt = prompts.PasswordPrompt
	}
	values := []struct{ name, pattern string }{{"prompt", prompts.Prompt}, {"login_prompt", prompts.LoginPrompt}, {"password_prompt", prompts.PasswordPrompt}, {"continue_prompt", prompts.ContinuePrompt}, {"enable.password_prompt", enable.PasswordPrompt}}
	compiled := make(map[string]*regexp.Regexp, len(values))
	for _, value := range values {
		pattern, err := regexp.Compile(value.pattern)
		if err != nil {
			return cliConfig{}, &Error{Code: "invalid_prompt", Op: value.name, Err: err}
		}
		compiled[value.name] = pattern
	}
	return cliConfig{prompt: compiled["prompt"], login: compiled["login_prompt"], password: compiled["password_prompt"], continueScreen: compiled["continue_prompt"], enablePassword: compiled["enable.password_prompt"], enable: enable}, nil
}

func cliAuthenticate(read cliRead, write cliWrite, config cliConfig, username, password string) (string, error) {
	if _, err := read(config.login.Match); err != nil {
		return "", &Error{Code: "login_prompt", Op: "cli login", Err: err}
	}
	if err := write(username + "\r\n"); err != nil {
		return "", err
	}
	if _, err := read(config.password.Match); err != nil {
		return "", &Error{Code: "password_prompt", Op: "cli password", Err: err}
	}
	if err := write(password + "\r\n"); err != nil {
		return "", err
	}
	continued := false
	output, err := read(func(output []byte) bool {
		if !continued && config.continueScreen.Match(output) {
			continued = true
			_ = write("\r\n")
		}
		return config.prompt.Match(output)
	})
	if err != nil {
		return "", &Error{Code: "authentication_failed", Op: "cli auth", Err: err}
	}
	return config.prompt.FindString(string(output)), nil
}

func cliEnable(read cliRead, write cliWrite, config cliConfig, initialPrompt string, passwords []string) error {
	if !config.enable.Enabled {
		return nil
	}
	command := config.enable.Command
	if command == "" {
		command = "enable"
	}
	for attempt := 0; attempt == 0 || attempt < len(passwords); attempt++ {
		if err := write(command + "\r\n"); err != nil {
			return err
		}
		output, err := read(func(output []byte) bool { return config.prompt.Match(output) || config.enablePassword.Match(output) })
		if err != nil {
			return &Error{Code: "enable_failed", Op: "cli enable", Err: err}
		}
		if config.prompt.Match(output) && !config.enablePassword.Match(output) {
			return nil
		}
		if attempt >= len(passwords) {
			return &Error{Code: "enable_failed", Op: "cli enable", Err: fmt.Errorf("enable password is not set")}
		}
		if err := write(passwords[attempt] + "\r\n"); err != nil {
			return err
		}
		output, err = read(config.prompt.Match)
		if err != nil {
			return &Error{Code: "enable_failed", Op: "cli enable", Err: err}
		}
		prompt := config.prompt.FindString(string(output))
		if prompt != "" && prompt != initialPrompt {
			return nil
		}
	}
	return &Error{Code: "enable_failed", Op: "cli enable", Err: fmt.Errorf("all enable passwords were rejected")}
}

func commandOutputMatcher(output []byte, command string, prompt *regexp.Regexp) bool {
	return bytes.Contains(output, []byte(command+"\r\n")) && prompt.Match(output)
}

func bufferReader(reader *bufio.Reader) cliRead {
	return func(match func([]byte) bool) ([]byte, error) {
		var output []byte
		for {
			value, err := reader.ReadByte()
			if err != nil {
				return output, err
			}
			output = append(output, value)
			if match(output) {
				return output, nil
			}
		}
	}
}

func writerLine(writer io.Writer) cliWrite {
	return func(value string) error { _, err := io.WriteString(writer, value); return err }
}
