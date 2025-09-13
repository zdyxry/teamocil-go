package tmux

import (
	"fmt"
)

type Pane struct {
	Index    int
	Root     string
	Commands []string
	Focus    bool
	Layout   string
	Name     string
}

func (p *Pane) IsFirst() bool {
	return p.Index == 0
}

func (p *Pane) InternalIndex(baseIndex int) string {
	return fmt.Sprintf("%s.%d", p.Name, p.Index+baseIndex)
}

func PaneBaseIndex() int {
	// TODO: Read tmux config, currently returns 0
	return 0
}

func (p *Pane) AsTmux(baseIndex int) []string {
	var cmds []string
	if !p.IsFirst() {
		cmds = append(cmds, fmt.Sprintf("tmux split-window -c %s -P -F '#{pane_id}'", p.Root))
	}
	if len(p.Commands) > 0 {
		cmds = append(cmds, fmt.Sprintf("tmux send-keys -t %s '%s'", p.InternalIndex(baseIndex), joinCommands(p.Commands)))
	}
	cmds = append(cmds, fmt.Sprintf("tmux send-keys -t %s Enter", p.InternalIndex(baseIndex)))
	if p.Layout != "" {
		cmds = append(cmds, fmt.Sprintf("tmux select-layout -t %s %s", p.Name, p.Layout))
	}
	if p.Focus {
		cmds = append(cmds, fmt.Sprintf("tmux select-pane -t %s", p.InternalIndex(baseIndex)))
	}
	return cmds
}

func joinCommands(cmds []string) string {
	return fmt.Sprintf("%s", join(cmds, "; "))
}

func join(strs []string, sep string) string {
	result := ""
	for i, s := range strs {
		if i > 0 {
			result += sep
		}
		result += s
	}
	return result
}
