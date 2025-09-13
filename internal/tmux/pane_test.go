package tmux

import (
	"testing"
)

func TestPane_AsTmux(t *testing.T) {
	pane := Pane{
		Index:    1,
		Root:     "/tmp",
		Commands: []string{"echo test"},
		Focus:    false,
		Layout:   "even-vertical",
		Name:     "dev",
	}
	cmds := pane.AsTmux(0)
	if len(cmds) == 0 {
		t.Error("AsTmux should generate commands")
	}
	if cmds[0] != "tmux split-window -c /tmp -P -F '#{pane_id}'" {
		t.Errorf("unexpected split-window command: %s", cmds[0])
	}
}
