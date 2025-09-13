package command

import (
	"os/exec"
	"strings"
	"time"
)

// RunTmuxCmd executes a tmux command, or only prints it if debug is true
func RunTmuxCmd(cmd string, debug bool) error {
	if debug {
		// Only print, do not execute
		println(cmd)
		return nil
	}
	c := exec.Command("sh", "-c", cmd)
	err := c.Run()
	if strings.Contains(cmd, "split-window") || strings.Contains(cmd, "new-window") || strings.Contains(cmd, "select-pane") {
		time.Sleep(200 * time.Millisecond)
	}
	return err
}
