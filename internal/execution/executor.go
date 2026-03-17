package execution

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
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
	shell, shellFlag := shellCommand()
	cmd := exec.CommandContext(ctx, shell, shellFlag, command)

	var stdoutBuffer bytes.Buffer
	var stderrBuffer bytes.Buffer
	cmd.Stdout = io.MultiWriter(os.Stdout, &stdoutBuffer)
	cmd.Stderr = io.MultiWriter(os.Stderr, &stderrBuffer)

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

func shellCommand() (string, string) {
	if runtime.GOOS == "windows" {
		return "cmd", "/C"
	}
	// Prefer zsh on macOS, fall back to sh.
	if runtime.GOOS == "darwin" {
		if _, err := exec.LookPath("zsh"); err == nil {
			return "zsh", "-lc"
		}
	}
	return "sh", "-c"
}
