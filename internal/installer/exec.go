package installer

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// Executor runs an external command. Tests replace it to exercise failures at
// each installation stage without invoking the real toolchain.
type Executor interface {
	Run(ctx context.Context, dir, name string, args ...string) (string, error)
}

// CommandError reports a failed external command with its output.
type CommandError struct {
	Command string
	Output  string
	Err     error
}

func (e *CommandError) Error() string {
	output := strings.TrimSpace(e.Output)
	if output == "" {
		return fmt.Sprintf("%s failed: %v", e.Command, e.Err)
	}
	return fmt.Sprintf("%s failed: %v\n%s", e.Command, e.Err, output)
}

func (e *CommandError) Unwrap() error { return e.Err }

// OSExecutor runs commands with the application's environment. It disables Go
// workspaces so installation edits only the application's go.mod, and sets CI
// so package managers never wait for interactive input.
type OSExecutor struct {
	Env []string
}

func (e OSExecutor) Run(ctx context.Context, dir, name string, args ...string) (string, error) {
	command := exec.CommandContext(ctx, name, args...)
	command.Dir = dir
	environment := append([]string{}, os.Environ()...)
	environment = append(environment, "GOWORK=off", "CI=1", "NO_UPDATE_NOTIFIER=1", "npm_config_yes=true")
	environment = append(environment, e.Env...)
	command.Env = environment
	output, err := command.CombinedOutput()
	if err != nil {
		return string(output), &CommandError{
			Command: strings.Join(append([]string{name}, args...), " "),
			Output:  string(output),
			Err:     errors.Join(err, ctx.Err()),
		}
	}
	return string(output), nil
}
