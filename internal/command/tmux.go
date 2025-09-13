package command

import (
	"os/exec"
	"strings"
	"time"
)

// RunTmuxCmd executes a tmux command
func RunTmuxCmd(cmd string) error {
	c := exec.Command("sh", "-c", cmd)
	err := c.Run()
	if strings.Contains(cmd, "split-window") {
		time.Sleep(200 * time.Millisecond)
	}
	return err
}
