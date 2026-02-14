package execution

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
)

type Result struct {
	Stdout   string
	Stderr   string
	ExitCode int
}

type Executor struct{}

func NewExecutor() *Executor {
	return &Executor{}
}

func (executor *Executor) Execute(ctx context.Context, command string) (Result, error) {
	cmd := exec.CommandContext(ctx, "/bin/zsh", "-lc", command)

	var stdoutBuffer bytes.Buffer
	var stderrBuffer bytes.Buffer
	cmd.Stdout = &stdoutBuffer
	cmd.Stderr = &stderrBuffer

	err := cmd.Run()
	result := Result{
		Stdout: stdoutBuffer.String(),
		Stderr: stderrBuffer.String(),
	}
	if err == nil {
		return result, nil
	}

	if exitError, ok := err.(*exec.ExitError); ok {
		result.ExitCode = exitError.ExitCode()
		return result, nil
	}
	return result, fmt.Errorf("failed to execute command: %w", err)
}
