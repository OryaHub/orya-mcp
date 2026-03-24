package pkg

import (
	"context"
	"os/exec"
)

type Executor struct{}

func (e *Executor) ExecuteCommand(command string, args ...string) (string, error) {
	cmd := exec.CommandContext(context.Background(), command, args...)
	output, err := cmd.CombinedOutput()
	return string(output), err
}
